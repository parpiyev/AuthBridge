//go:build integration

// Package test drives the HTTP API against a real PostgreSQL, with fakes for email and providers.
package test

import (
	"bytes"
	"cmp"
	"context"
	"encoding/json"
	"fmt"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"net/url"
	"os"
	"regexp"
	"runtime"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"authbridge/backend/internal/common/background"
	"authbridge/backend/internal/common/logging"
	"authbridge/backend/internal/entrypoints"
	"authbridge/backend/internal/entrypoints/client/api"
	"authbridge/backend/internal/infrastructure/config"
	"authbridge/backend/internal/infrastructure/mailer"
	"authbridge/backend/internal/infrastructure/oauth"
	"authbridge/backend/internal/infrastructure/postgres"
	"authbridge/backend/internal/modules/identities"
	"authbridge/backend/internal/modules/passwords"
	"authbridge/backend/migrations"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

const (
	// The tests create and drop this database, never the one of the developer.
	testDatabase       = "authbridge_test"
	defaultDatabaseURL = "postgres://authbridge:authbridge@localhost:5434/authbridge?sslmode=disable"

	publicURL    = "http://localhost:5173"
	goodPassword = "correct horse battery"
	mailTimeout  = 10 * time.Second

	// Every phone number in the tests starts so, to find it in the logs.
	phonePrefix      = "9989012"
	telegramUsername = "private_username"
)

var (
	store *postgres.Store
	pool  *pgxpool.Pool // For looking into the database and moving time.
	logs  lockedBuffer

	// The tests hash many passwords at once, so they wait longer than people do.
	hasher = passwords.NewHasher(runtime.NumCPU(), time.Minute)
)

const unknownID = "0b0e7f0e-7a51-4b0c-9a53-3f1f0b8f6a11"

type lockedBuffer struct {
	mu     sync.Mutex
	buffer bytes.Buffer
}

func (b *lockedBuffer) Write(p []byte) (int, error) {
	b.mu.Lock()
	defer b.mu.Unlock()
	return b.buffer.Write(p)
}

func TestMain(m *testing.M) {
	slog.SetDefault(logging.New(&logs))
	exitCode, err := runTests(m)
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		exitCode = 1
	}
	os.Exit(exitCode)
}

func runTests(m *testing.M) (int, error) {
	ctx := context.Background()
	adminURL := cmp.Or(os.Getenv("DATABASE_URL"), defaultDatabaseURL)
	testURL, err := url.Parse(adminURL)
	if err != nil {
		return 0, err
	}
	testURL.Path = "/" + testDatabase

	admin, err := pgx.Connect(ctx, adminURL)
	if err != nil {
		return 0, err
	}
	defer admin.Close(ctx)
	for _, statement := range []string{
		"DROP DATABASE IF EXISTS " + testDatabase + " WITH (FORCE)",
		"CREATE DATABASE " + testDatabase,
	} {
		if _, err := admin.Exec(ctx, statement); err != nil {
			return 0, err
		}
	}
	if err := migrations.Up(ctx, testURL.String()); err != nil {
		return 0, err
	}
	if store, err = postgres.Connect(ctx, testURL.String()); err != nil {
		return 0, err
	}
	defer store.Close()
	if pool, err = pgxpool.New(ctx, testURL.String()); err != nil {
		return 0, err
	}
	defer pool.Close()

	exitCode := m.Run()
	written := logs.buffer.String()
	for _, forbidden := range []string{"@", phonePrefix, telegramUsername, goodPassword, "token=", `"level":"ERROR"`} {
		if index := strings.Index(written, forbidden); index >= 0 {
			line := written[strings.LastIndex(written[:index], "\n")+1:]
			line, _, _ = strings.Cut(line, "\n")
			return 0, fmt.Errorf("log has %q: %s", forbidden, line)
		}
	}
	return exitCode, nil
}

// app is one instance of the API with its own fakes.
type app struct {
	t        *testing.T
	handler  http.Handler
	mail     *fakeMailer
	google   *fakeProvider
	facebook *fakeProvider
	telegram *fakeProvider
}

func newApp(t *testing.T, change ...func(*entrypoints.Dependencies)) *app {
	t.Helper()
	runner := background.NewRunner()
	t.Cleanup(func() { runner.Close(context.Background()) })
	a := &app{t: t, mail: &fakeMailer{}, google: newFakeProvider(), facebook: newFakeProvider(), telegram: newFakeProvider()}
	deps := entrypoints.Dependencies{
		Config:     config.Config{PublicURL: publicURL, CodeHMACKey: make([]byte, 32), TrustProxy: true},
		Store:      store,
		Background: runner,
		Mailer:     a.mail,
		Providers:  map[string]identities.Provider{"google": a.google, "facebook": a.facebook, "telegram": a.telegram},
		Hasher:     hasher,
	}
	for _, apply := range change {
		apply(&deps)
	}
	handler, err := entrypoints.NewRouter(deps)
	if err != nil {
		t.Fatal(err)
	}
	a.handler = handler
	return a
}

var counter atomic.Int64

// newEmail is unique, so that tests can run in parallel in one database.
func newEmail() string { return fmt.Sprintf("person%d@example.com", counter.Add(1)) }

// browser keeps cookies and has its own address, so that it has its own rate limits.
type browser struct {
	app     *app
	ip      string
	cookies map[string]string
	headers map[string]string
}

func (a *app) newBrowser() *browser {
	number := counter.Add(1)
	return &browser{
		app: a, ip: fmt.Sprintf("10.%d.%d.%d", number>>16&255, number>>8&255, number&255),
		cookies: map[string]string{}, headers: map[string]string{},
	}
}

type response struct {
	*httptest.ResponseRecorder
	t *testing.T
}

func (b *browser) request(method, path string, body any) *http.Request {
	b.app.t.Helper()
	var content bytes.Buffer
	switch body := body.(type) {
	case nil:
	case string:
		content.WriteString(body)
	default:
		if err := json.NewEncoder(&content).Encode(body); err != nil {
			b.app.t.Fatal(err)
		}
	}
	request := httptest.NewRequest(method, "/api/v1"+path, &content)
	request.Header.Set("X-Forwarded-For", "203.0.113.1, "+b.ip)
	if method != http.MethodGet && strings.HasPrefix(path, "/me") {
		request.Header.Set("X-Account-Id", b.accountID())
	}
	for name, value := range b.headers {
		request.Header.Set(name, value)
	}
	for name, value := range b.cookies {
		request.AddCookie(&http.Cookie{Name: name, Value: value})
	}
	return request
}

// accountID is what a page that shows the signed-in account sends.
func (b *browser) accountID() string {
	b.app.t.Helper()
	return queryValue[string](b.app.t, `SELECT coalesce((SELECT user_id::text FROM sessions WHERE token_hash = sha256($1)), $2)`,
		[]byte(b.cookies["session"]), unknownID)
}

func (b *browser) do(method, path string, body any) response {
	b.app.t.Helper()
	answer := b.send(b.request(method, path, body))
	for _, cookie := range answer.Result().Cookies() {
		if cookie.MaxAge < 0 {
			delete(b.cookies, cookie.Name)
		} else {
			b.cookies[cookie.Name] = cookie.Value
		}
	}
	return answer
}

// send is safe for parallel use, unlike do: it leaves the cookies alone.
func (b *browser) send(request *http.Request) response {
	recorder := httptest.NewRecorder()
	b.app.handler.ServeHTTP(recorder, request)
	return response{recorder, b.app.t}
}

func (r response) want(status int) response {
	r.t.Helper()
	if r.Code != status {
		r.t.Fatalf("status %d, want %d; body: %s", r.Code, status, r.Body)
	}
	return r
}

func (r response) wantError(status int, code api.ErrorCode) {
	r.t.Helper()
	r.want(status)
	if got := decode[api.Error](r); got.Code != code || got.Message == "" {
		r.t.Fatalf("error %+v, want %s", got, code)
	}
	if (status == http.StatusTooManyRequests || status == http.StatusServiceUnavailable) && !regexp.MustCompile(`^[1-9][0-9]*$`).MatchString(r.Header().Get("Retry-After")) {
		r.t.Fatalf("Retry-After is %q", r.Header().Get("Retry-After"))
	}
}

func (r response) wantInvalid(field api.ErrorField) {
	r.t.Helper()
	r.wantError(http.StatusBadRequest, api.VALIDATIONFAILED)
	if got := decode[api.Error](r); got.Field == nil || *got.Field != field {
		r.t.Fatalf("error %s, want the field %s", r.Body, field)
	}
}

func (r response) wantRedirect(location string) response {
	r.t.Helper()
	r.want(http.StatusSeeOther)
	if got := r.Header().Get("Location"); got != location {
		r.t.Fatalf("redirect to %q, want %q", got, location)
	}
	return r
}

func (r response) cookie(name string) *http.Cookie {
	r.t.Helper()
	for _, cookie := range r.Result().Cookies() {
		if cookie.Name == name {
			return cookie
		}
	}
	r.t.Fatalf("no cookie %q in the answer", name)
	return nil
}

func decode[T any](r response) T {
	r.t.Helper()
	var value T
	if err := json.Unmarshal(r.Body.Bytes(), &value); err != nil {
		r.t.Fatalf("body %q: %v", r.Body, err)
	}
	return value
}

// Steps many tests need.

func (b *browser) startSignup(email string) api.EmailChallenge {
	b.app.t.Helper()
	return decode[api.EmailChallenge](b.do("POST", "/signups", api.SignupCreate{
		FullName: "Ali Valiyev", Email: email, Password: goodPassword,
	}).want(http.StatusCreated))
}

func (b *browser) signUp(email string) api.Me {
	b.app.t.Helper()
	challenge := b.startSignup(email)
	code := b.app.mail.code(b.app.t, email)
	return decode[api.Me](b.do("POST", "/signups/"+challenge.Id.String()+"/verification", api.CodeSubmit{Code: code}).
		want(http.StatusCreated))
}

func (b *browser) signIn(email, password string) response {
	b.app.t.Helper()
	return b.do("POST", "/sessions", api.SessionCreate{Email: email, Password: password})
}

// confirmLink signs in on the page /link.
func (b *browser) confirmLink(email, password string) response {
	b.app.t.Helper()
	isLinking := true
	return b.do("POST", "/sessions", api.SessionCreate{Email: email, Password: password, CompletesPendingLink: &isLinking})
}

func (b *browser) me() api.Me {
	b.app.t.Helper()
	return decode[api.Me](b.do("GET", "/me", nil).want(http.StatusOK))
}

// startOAuth returns the state the provider has to send back.
func (b *browser) startOAuth(provider, intent string) string {
	b.app.t.Helper()
	path := "/oauth/" + provider + "/authorization?intent=" + intent
	if intent == "link" || intent == "reauthenticate" {
		path += "&account=" + b.accountID()
	}
	answer := b.do("GET", path, nil).want(http.StatusSeeOther)
	location, err := url.Parse(answer.Header().Get("Location"))
	if err != nil || location.Host != "provider.test" {
		b.app.t.Fatalf("redirect to %q", answer.Header().Get("Location"))
	}
	return location.Query().Get("state")
}

func (b *browser) finishOAuth(provider, state, code string) response {
	b.app.t.Helper()
	return b.do("GET", "/oauth/"+provider+"/callback?"+url.Values{"state": {state}, "code": {code}}.Encode(), nil)
}

func (a *app) provider(name string) *fakeProvider {
	switch name {
	case "facebook":
		return a.facebook
	case "telegram":
		return a.telegram
	default:
		return a.google
	}
}

func (b *browser) oauth(provider, intent string, profile oauth.Profile) response {
	b.app.t.Helper()
	state := b.startOAuth(provider, intent)
	return b.finishOAuth(provider, state, b.app.provider(provider).agree(profile))
}

func newProfile(email string, isEmailVerified bool) oauth.Profile {
	return oauth.Profile{
		ProviderUserID: fmt.Sprintf("account-%d", counter.Add(1)), Name: "Vali Aliyev",
		Email: email, IsEmailVerified: isEmailVerified,
	}
}

func execute(t *testing.T, statement string, args ...any) {
	t.Helper()
	tag, err := pool.Exec(t.Context(), statement, args...)
	if err != nil {
		t.Fatal(err)
	}
	if tag.RowsAffected() == 0 {
		t.Fatalf("no rows changed by %s", statement)
	}
}

func queryValue[T any](t *testing.T, query string, args ...any) T {
	t.Helper()
	var value T
	if err := pool.QueryRow(t.Context(), query, args...).Scan(&value); err != nil {
		t.Fatal(err)
	}
	return value
}

// makeHitsOld moves the counted attempts of one key into the past.
func makeHitsOld(t *testing.T, action string, by time.Duration, keyParts ...string) {
	t.Helper()
	execute(t, "UPDATE rate_limit_hits SET created_at = created_at - $1::interval WHERE action = $2 AND key_hash = sha256($3)",
		by, action, []byte(strings.Join(keyParts, "\n")))
}

func makeSignInOld(t *testing.T, me api.Me) {
	t.Helper()
	execute(t, "UPDATE sessions SET authenticated_at = now() - interval '11 minutes' WHERE user_id = $1", me.Id)
}

// fakeMailer keeps the emails in order.
type fakeMailer struct {
	mu   sync.Mutex
	sent []mailer.Message
}

func (f *fakeMailer) Send(_ context.Context, message mailer.Message) error {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.sent = append(f.sent, message)
	return nil
}

func (f *fakeMailer) to(email string) []mailer.Message {
	f.mu.Lock()
	defer f.mu.Unlock()
	var found []mailer.Message
	for _, message := range f.sent {
		if message.To == email {
			found = append(found, message)
		}
	}
	return found
}

// wait returns the email with this number, counted from 1.
func (f *fakeMailer) wait(t *testing.T, email string, number int) mailer.Message {
	t.Helper()
	for deadline := time.Now().Add(mailTimeout); time.Now().Before(deadline); time.Sleep(5 * time.Millisecond) {
		if found := f.to(email); len(found) >= number {
			return found[number-1]
		}
	}
	t.Fatalf("email %d to %s did not come", number, email)
	return mailer.Message{}
}

var (
	codePattern  = regexp.MustCompile(`(?m)^[0-9]{6}$`)
	tokenPattern = regexp.MustCompile(`http://localhost:5173/reset-password#token=(\S+)`)
)

func (f *fakeMailer) code(t *testing.T, email string) string {
	t.Helper()
	return codeIn(t, f.wait(t, email, 1))
}

func codeIn(t *testing.T, message mailer.Message) string {
	t.Helper()
	code := codePattern.FindString(message.Text)
	if code == "" || !strings.Contains(message.HTML, code) {
		t.Fatalf("no code in the email: %s", message.Text)
	}
	return code
}

func tokenIn(t *testing.T, message mailer.Message) string {
	t.Helper()
	found := tokenPattern.FindStringSubmatch(message.Text)
	if found == nil {
		t.Fatalf("no reset link in the email: %s", message.Text)
	}
	return found[1]
}

// otherCode is a wrong code.
func otherCode(code string) string {
	if code == "000000" {
		return "000001"
	}
	return "000000"
}

// fakeProvider answers with the profile that belongs to the code, if the attempt is one it started.
type fakeProvider struct {
	mu       sync.Mutex
	attempts map[string]oauth.Attempt
	profiles map[string]oauth.Profile
}

func newFakeProvider() *fakeProvider {
	return &fakeProvider{attempts: map[string]oauth.Attempt{}, profiles: map[string]oauth.Profile{}}
}

func (f *fakeProvider) agree(profile oauth.Profile) string {
	f.mu.Lock()
	defer f.mu.Unlock()
	code := fmt.Sprintf("code-%d", counter.Add(1))
	f.profiles[code] = profile
	return code
}

func (f *fakeProvider) AuthorizationURL(_ context.Context, attempt oauth.Attempt) (string, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.attempts[attempt.State] = attempt
	return "https://provider.test/authorize?state=" + url.QueryEscape(attempt.State), nil
}

func (f *fakeProvider) FetchProfile(_ context.Context, code string, attempt oauth.Attempt) (oauth.Profile, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	profile, ok := f.profiles[code]
	if !ok || f.attempts[attempt.State] != attempt {
		return oauth.Profile{}, fmt.Errorf("unknown code or attempt")
	}
	return profile, nil
}
