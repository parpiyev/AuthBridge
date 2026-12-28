//go:build integration

package test

import (
	"cmp"
	"fmt"
	"net/http"
	"regexp"
	"strconv"
	"strings"
	"sync"
	"testing"
	"time"

	"authbridge/backend/internal/entrypoints"
	"authbridge/backend/internal/entrypoints/client/api"
	"authbridge/backend/internal/modules/passwords"
)

func TestSignIn(t *testing.T) {
	t.Parallel()
	a := newApp(t)
	email := newEmail()
	registered := a.newBrowser().signUp(email)

	b := a.newBrowser()
	me := decode[api.Me](b.signIn(" "+strings.ToUpper(email), goodPassword).want(http.StatusCreated))
	if me.Id != registered.Id {
		t.Error("signed in to another account")
	}
	firstToken := b.cookies["session"]
	b.signIn(email, goodPassword).want(http.StatusCreated)
	if b.cookies["session"] == firstToken {
		t.Error("the session token stayed the same")
	}
	stale := a.newBrowser()
	stale.cookies["session"] = firstToken
	stale.do("GET", "/me", nil).wantError(http.StatusUnauthorized, api.UNAUTHENTICATED)

	// Successful sign-ins do not count towards the limit of failures.
	for range 6 {
		b.signIn(email, goodPassword).want(http.StatusCreated)
	}

	b.do("DELETE", "/sessions/current", nil).want(http.StatusNoContent)
	if _, ok := b.cookies["session"]; ok {
		t.Error("the cookie stayed")
	}
	b.do("DELETE", "/sessions/current", nil).want(http.StatusNoContent)
	b.do("GET", "/me", nil).wantError(http.StatusUnauthorized, api.UNAUTHENTICATED)
	b.signIn("not an email", goodPassword).wantInvalid(api.ErrorFieldEmail)
	b.signIn(email, "").wantInvalid(api.ErrorFieldPassword)
}

func TestSignInFailuresLookTheSame(t *testing.T) {
	t.Parallel()
	a := newApp(t)
	withPassword, googleOnly, facebookOnly := newEmail(), newEmail(), newEmail()
	a.newBrowser().signUp(withPassword)
	a.newBrowser().oauth("google", "signin", newProfile(googleOnly, true)).wantRedirect("/account")
	a.newBrowser().oauth("facebook", "signin", newProfile(facebookOnly, false)).wantRedirect("/account")

	var firstBody string
	for _, email := range []string{withPassword, googleOnly, facebookOnly, newEmail()} {
		answer := a.newBrowser().signIn(email, "wrong password")
		answer.wantError(http.StatusUnauthorized, api.INVALIDCREDENTIALS)
		if firstBody == "" {
			firstBody = answer.Body.String()
		}
		if answer.Body.String() != firstBody {
			t.Errorf("answers differ: %s, %s", answer.Body, firstBody)
		}
	}
}

func TestSignInLimit(t *testing.T) {
	t.Parallel()
	a := newApp(t)
	email := newEmail()
	a.newBrowser().signUp(email)

	attacker := a.newBrowser()
	statuses := make([]int, 20)
	var group sync.WaitGroup
	for i := range statuses {
		request := attacker.request("POST", "/sessions", api.SessionCreate{Email: email, Password: "wrong password"})
		group.Go(func() { statuses[i] = attacker.send(request).Code })
	}
	group.Wait()
	checked := 0
	for _, status := range statuses {
		if status == http.StatusUnauthorized {
			checked++
		}
	}
	if checked != 5 {
		t.Errorf("%d passwords were checked, want 5: %v", checked, statuses)
	}
	attacker.signIn(email, goodPassword).wantError(http.StatusTooManyRequests, api.TOOMANYATTEMPTS)
	// The account itself is not blocked: its owner has another address.
	a.newBrowser().signIn(email, goodPassword).want(http.StatusCreated)
}

// X-11: the wait runs from the last failure, not from the first.
func TestSignInLimitRunsFromLastFailure(t *testing.T) {
	t.Parallel()
	a := newApp(t)
	email := newEmail()
	a.newBrowser().signUp(email)
	b := a.newBrowser()
	pass := func(minutes float64) {
		makeHitsOld(t, "signin.email_ip", time.Duration(minutes*float64(time.Minute)), email, b.ip)
	}
	for range 4 {
		b.signIn(email, "wrong password").wantError(http.StatusUnauthorized, api.INVALIDCREDENTIALS)
	}
	pass(14.5)
	b.signIn(email, "wrong password").wantError(http.StatusUnauthorized, api.INVALIDCREDENTIALS)
	for _, left := range []int{900, 60} {
		answer := b.signIn(email, goodPassword)
		answer.wantError(http.StatusTooManyRequests, api.TOOMANYATTEMPTS)
		if seconds, _ := strconv.Atoi(answer.Header().Get("Retry-After")); seconds > left || seconds < left-30 {
			t.Errorf("wait %d seconds, want %d", seconds, left)
		}
		pass(14)
	}
	b.signIn(email, "wrong password").wantError(http.StatusUnauthorized, api.INVALIDCREDENTIALS)
	b.signIn(email, goodPassword).want(http.StatusCreated)
}

// L4: the owner of a /48 cannot pass the limits by changing the /64.
func TestLimitsOfIPv6(t *testing.T) {
	t.Parallel()
	a := newApp(t)
	number := counter.Add(1)
	fromNetwork := func(network int) *browser {
		b := a.newBrowser()
		b.ip = fmt.Sprintf("2001:db8:%x:%x::%x", number, network, counter.Add(1))
		return b
	}
	email := newEmail()
	for network := range 5 {
		for range 5 {
			fromNetwork(network).signIn(email, "wrong password").wantError(http.StatusUnauthorized, api.INVALIDCREDENTIALS)
		}
		fromNetwork(network).signIn(email, "wrong password").wantError(http.StatusTooManyRequests, api.TOOMANYATTEMPTS)
	}
	fromNetwork(5).signIn(email, "wrong password").wantError(http.StatusTooManyRequests, api.TOOMANYATTEMPTS)
	fromNetwork(5).signIn(newEmail(), "wrong password").wantError(http.StatusUnauthorized, api.INVALIDCREDENTIALS)
}

// L3: nobody waits long for a turn to hash, and the refusal says nothing about the email.
func TestBusy(t *testing.T) {
	t.Parallel()
	a := newApp(t)
	busy := newApp(t, func(deps *entrypoints.Dependencies) { deps.Hasher = passwords.NewHasher(0, time.Millisecond) })
	email, googleOnly := newEmail(), newEmail()
	owner := a.newBrowser()
	owner.signUp(email)
	a.newBrowser().oauth("google", "signin", newProfile(googleOnly, true)).wantRedirect("/account")
	owner.askReset(email)
	token := tokenIn(t, a.mail.wait(t, email, 2))

	b := busy.newBrowser()
	var firstBody string
	for _, tried := range []string{email, googleOnly, newEmail()} {
		// More than the limit: a password that was not checked does not count.
		for range 6 {
			answer := b.signIn(tried, goodPassword)
			answer.wantError(http.StatusServiceUnavailable, api.SERVICEBUSY)
			firstBody = cmp.Or(firstBody, answer.Body.String())
			if answer.Body.String() != firstBody || answer.Header().Get("Retry-After") != "5" {
				t.Errorf("answers differ: %s, %s", answer.Body, firstBody)
			}
		}
	}
	// The pause between codes does not start either.
	for range 2 {
		b.do("POST", "/signups", api.SignupCreate{FullName: "A", Email: newEmail(), Password: goodPassword}).
			wantError(http.StatusServiceUnavailable, api.SERVICEBUSY)
	}
	b.completeReset(token, newPassword).wantError(http.StatusServiceUnavailable, api.SERVICEBUSY)
	b.cookies = owner.cookies
	b.do("PUT", "/me/password", api.PasswordSet{Password: newPassword}).wantError(http.StatusServiceUnavailable, api.SERVICEBUSY)
	a.newBrowser().completeReset(token, newPassword).want(http.StatusOK)
}

func TestSignInLimitByIP(t *testing.T) {
	t.Parallel()
	b := newApp(t).newBrowser()
	for range 50 {
		b.signIn(newEmail(), "wrong password").wantError(http.StatusUnauthorized, api.INVALIDCREDENTIALS)
	}
	b.signIn(newEmail(), "wrong password").wantError(http.StatusTooManyRequests, api.TOOMANYATTEMPTS)
}

func TestExpiredSession(t *testing.T) {
	t.Parallel()
	b := newApp(t).newBrowser()
	me := b.signUp(newEmail())
	execute(t, "UPDATE sessions SET expires_at = now() - interval '1 second' WHERE user_id = $1", me.Id)
	b.do("GET", "/me", nil).wantError(http.StatusUnauthorized, api.UNAUTHENTICATED)
}

func TestForbiddenOrigin(t *testing.T) {
	t.Parallel()
	b := newApp(t).newBrowser()
	b.signUp(newEmail())
	for _, headers := range []map[string]string{
		{"Sec-Fetch-Site": "cross-site", "Origin": "https://evil.example"},
		{"Sec-Fetch-Site": "same-site"},
		{"Origin": "https://evil.example"},
	} {
		b.headers = headers
		for _, operation := range [][2]string{
			{"POST", "/signups"}, {"POST", "/signups/" + unknownID + "/codes"}, {"POST", "/signups/" + unknownID + "/verification"},
			{"POST", "/sessions"}, {"DELETE", "/sessions/current"},
			{"POST", "/password-resets"}, {"PUT", "/password-resets/current"},
			{"DELETE", "/identity-links/current"},
			{"PATCH", "/me"}, {"DELETE", "/me"}, {"PUT", "/me/password"}, {"DELETE", "/me/identities/google"},
			{"POST", "/me/email-verifications"}, {"POST", "/me/email-verifications/" + unknownID + "/codes"},
			{"POST", "/me/email-verifications/" + unknownID + "/confirmation"},
		} {
			b.do(operation[0], operation[1], nil).wantError(http.StatusForbidden, api.FORBIDDENORIGIN)
		}
		b.do("GET", "/me", nil).want(http.StatusOK)
	}
	b.headers = map[string]string{"Origin": publicURL}
	b.do("DELETE", "/sessions/current", nil).want(http.StatusNoContent)
}

func TestSecureCookies(t *testing.T) {
	t.Parallel()
	for _, isProduction := range []bool{false, true} {
		a := newApp(t, func(deps *entrypoints.Dependencies) { deps.Config.IsProduction = isProduction })
		b := a.newBrowser()
		email := newEmail()
		b.signUp(email)
		prefix := ""
		if isProduction {
			prefix = "__Host-"
		}
		linking := a.newBrowser()
		cookies := []*http.Cookie{
			b.signIn(email, goodPassword).cookie(prefix + "session"),
			b.do("GET", "/oauth/facebook/authorization", nil).cookie(prefix + "oauth_state"),
			linking.oauth("google", "signin", newProfile(email, true)).wantRedirect("/link").cookie(prefix + "pending_link"),
		}
		// Each cookie is read by the same name.
		b.me()
		linking.do("GET", "/identity-links/current", nil).want(http.StatusOK)
		if isProduction {
			planted := a.newBrowser()
			planted.cookies["session"] = b.cookies["__Host-session"]
			planted.do("GET", "/me", nil).wantError(http.StatusUnauthorized, api.UNAUTHENTICATED)
		}
		for _, cookie := range cookies {
			if cookie.Path != "/" || cookie.Domain != "" || cookie.Secure != isProduction || !cookie.HttpOnly || cookie.SameSite != http.SameSiteLaxMode {
				t.Errorf("production %v: cookie %v", isProduction, cookie)
			}
		}
		if cookies[1].MaxAge != 600 || cookies[2].MaxAge != 600 {
			t.Errorf("cookies %v", cookies)
		}
	}
}

func TestPages(t *testing.T) {
	t.Parallel()
	for _, isProduction := range []bool{false, true} {
		b := newApp(t, func(deps *entrypoints.Dependencies) { deps.Config.IsProduction = isProduction }).newBrowser()
		swaggerStatus := http.StatusOK
		if isProduction {
			swaggerStatus = http.StatusNotFound
		}
		for path, status := range map[string]int{
			"/api/health": http.StatusOK, "/api-swagger": swaggerStatus, "/api-swagger/openapi.json": swaggerStatus,
			"/api-swagger/start.js": swaggerStatus,
		} {
			request := b.request("GET", "", nil)
			request.URL.Path = path
			answer := b.send(request).want(status)
			if answer.Header().Get("X-Content-Type-Options") != "nosniff" || answer.Header().Get("Cache-Control") != "no-store" {
				t.Errorf("%s: headers %v", path, answer.Header())
			}
			if path == "/api-swagger" && !isProduction {
				checkSwaggerPage(t, answer)
			}
		}
	}
}

// L2: files from the CDN are pinned by their hashes and scripts run only from files.
func checkSwaggerPage(t *testing.T, answer response) {
	t.Helper()
	page := answer.Body.String()
	files := strings.Count(page, "https://unpkg.com/swagger-ui-dist@")
	pinned := regexp.MustCompile(`"https://unpkg\.com/swagger-ui-dist@\d+\.\d+\.\d+/[^"]+"\s+integrity="sha384-[A-Za-z0-9+/]{64}"`)
	if files != 2 || len(pinned.FindAllString(page, -1)) != files || strings.Contains(page, "<script>") {
		t.Errorf("page %s", page)
	}
	for directive := range strings.SplitSeq(answer.Header().Get("Content-Security-Policy"), ";") {
		if strings.Contains(directive, "script-src") && strings.Contains(directive, "unsafe") {
			t.Errorf("policy %s", directive)
		}
	}
}
