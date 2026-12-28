//go:build integration

package test

import (
	"net/http"
	"slices"
	"strconv"
	"strings"
	"sync"
	"testing"
	"time"

	"authbridge/backend/internal/entrypoints/client/api"
)

func verificationPath(challenge api.EmailChallenge) string {
	return "/signups/" + challenge.Id.String() + "/verification"
}

// passCodePause lets 61 seconds pass since the last code.
func passCodePause(t *testing.T, b *browser, challenge api.EmailChallenge) {
	t.Helper()
	execute(t, "UPDATE signups SET code_sent_at = code_sent_at - interval '61 seconds' WHERE id = $1", challenge.Id)
	makeHitsOld(t, "signup.code_pause", 61*time.Second, strings.ToLower(challenge.Email), b.ip)
}

func TestSignup(t *testing.T) {
	t.Parallel()
	a := newApp(t)
	b := a.newBrowser()
	b.headers["Accept-Language"] = "ru-RU,ru;q=0.9,en;q=0.8"
	email := newEmail()

	challenge := decode[api.EmailChallenge](b.do("POST", "/signups", api.SignupCreate{
		FullName: "  Ali Valiyev ", Email: " " + email + " ", Password: goodPassword,
	}).want(http.StatusCreated))
	if challenge.Email != email || !challenge.ResendAt.Before(challenge.ExpiresAt) {
		t.Errorf("challenge %+v", challenge)
	}
	message := a.mail.wait(t, email, 1)
	if !strings.Contains(message.Subject, "код подтверждения") {
		t.Errorf("subject %q is not Russian", message.Subject)
	}
	if count := queryValue[int](t, "SELECT count(*) FROM users WHERE email = $1", email); count != 0 {
		t.Error("account exists before the code")
	}

	answer := b.do("POST", verificationPath(challenge), api.CodeSubmit{Code: codeIn(t, message)}).want(http.StatusCreated)
	me := decode[api.Me](answer)
	if me.FullName != "Ali Valiyev" || *me.Email != email || !me.IsEmailVerified || !me.HasPassword || len(me.Identities) != 0 {
		t.Errorf("account %+v", me)
	}
	if !strings.Contains(answer.Body.String(), `"identities":[]`) {
		t.Error("identities must be an empty list, not null")
	}
	cookie := answer.cookie("session")
	if !cookie.HttpOnly || cookie.SameSite != http.SameSiteLaxMode || cookie.Path != "/" || cookie.MaxAge != 30*24*60*60 || cookie.Domain != "" {
		t.Errorf("cookie %v", cookie)
	}
	if again := b.me(); again.Id != me.Id || !again.RecentSignInUntil.Equal(me.RecentSignInUntil) {
		t.Errorf("GET /me gives %+v", again)
	}
	if count := queryValue[int](t, "SELECT count(*) FROM sessions WHERE token_hash = sha256($1)", []byte(cookie.Value)); count != 1 {
		t.Error("the database must have the SHA-256 of the token")
	}
	events := queryValue[[]string](t, "SELECT array_agg(type ORDER BY type) FROM auth_events WHERE user_id = $1", me.Id)
	if strings.Join(events, " ") != "session.created user.registered" {
		t.Errorf("events %v", events)
	}
	b.do("POST", verificationPath(challenge), api.CodeSubmit{Code: codeIn(t, message)}).wantError(http.StatusNotFound, api.NOTFOUND)
}

func TestSignupValidation(t *testing.T) {
	t.Parallel()
	b := newApp(t).newBrowser()
	for name, body := range map[string]string{
		"no body":         ``,
		"not json":        `{`,
		"unknown field":   `{"fullName":"A","email":"a@example.com","password":"long enough 1","role":"admin"}`,
		"two objects":     `{"fullName":"A","email":"a@example.com","password":"long enough 1"} {}`,
		"empty name":      `{"fullName":"  ","email":"a@example.com","password":"long enough 1"}`,
		"long name":       `{"fullName":"` + strings.Repeat("a", 101) + `","email":"a@example.com","password":"long enough 1"}`,
		"control in name": `{"fullName":"a\u0000b","email":"a@example.com","password":"long enough 1"}`,
		"invisible name":  `{"fullName":"\u200b\u200d","email":"a@example.com","password":"long enough 1"}`,
		"blank password":  `{"fullName":"A","email":"a@example.com","password":"        "}`,
		"no email":        `{"fullName":"A","password":"long enough 1"}`,
		"bad email":       `{"fullName":"A","email":"a@b","password":"long enough 1"}`,
		"header in email": `{"fullName":"A","email":"a@example.com\r\nBcc: b@example.com","password":"long enough 1"}`,
		"short password":  `{"fullName":"A","email":"a@example.com","password":"парол12"}`,
		"long password":   `{"fullName":"A","email":"a@example.com","password":"` + strings.Repeat("p", 129) + `"}`,
		"huge body":       `{"fullName":"` + strings.Repeat("a", 20_000) + `"}`,
	} {
		answer := b.do("POST", "/signups", body)
		if answer.Code != http.StatusBadRequest || decode[api.Error](answer).Code != api.VALIDATIONFAILED {
			t.Errorf("%s: status %d, %s", name, answer.Code, answer.Body)
			continue
		}
		// X-06: the refused field is named.
		var want api.ErrorField
		for _, field := range []api.ErrorField{api.ErrorFieldEmail, api.ErrorFieldPassword} {
			if strings.HasSuffix(name, string(field)) {
				want = field
			}
		}
		if strings.HasSuffix(name, "name") {
			want = api.ErrorFieldFullName
		}
		var got api.ErrorField
		if refused := decode[api.Error](answer); refused.Field != nil {
			got = *refused.Field
		}
		if got != want {
			t.Errorf("%s: field %q, want %q", name, got, want)
		}
	}
	b.do("POST", "/signups", api.SignupCreate{FullName: "A", Email: newEmail(), Password: "PassWord123"}).
		wantError(http.StatusBadRequest, api.PASSWORDTOOCOMMON)
	b.do("POST", "/signups/"+unknownID+"/verification", api.CodeSubmit{Code: "12345"}).wantInvalid(api.ErrorFieldCode)
	// Joiners inside a name are part of some alphabets.
	b.do("POST", "/signups", api.SignupCreate{FullName: "می\u200cخواهم", Email: newEmail(), Password: goodPassword}).want(http.StatusCreated)
	// Eight characters, but more bytes.
	b.do("POST", "/signups", api.SignupCreate{FullName: "A", Email: newEmail(), Password: "ўзбекча1"}).want(http.StatusCreated)
}

// A stranger must not be able to tell whether an email has an account.
func TestSignupDoesNotRevealAccounts(t *testing.T) {
	t.Parallel()
	a := newApp(t)
	taken, free := newEmail(), newEmail()
	a.newBrowser().signUp(taken)

	// observe returns everything a stranger sees, without what differs in every request.
	observe := func(email string) []string {
		b := a.newBrowser()
		var seen []string
		note := func(answer response) {
			body := answer.Body.String()
			if answer.Code == http.StatusCreated {
				if challenge := decode[api.EmailChallenge](answer); challenge.Email != email {
					t.Errorf("challenge %+v", challenge)
				}
				body = "challenge"
			}
			var headers []string
			for name := range answer.Header() {
				headers = append(headers, name)
			}
			slices.Sort(headers)
			seen = append(seen, http.StatusText(answer.Code)+body+strings.Join(headers, " "))
		}
		created := b.do("POST", "/signups", api.SignupCreate{FullName: "A", Email: email, Password: goodPassword})
		note(created)
		challenge := decode[api.EmailChallenge](created)
		codesPath := "/signups/" + challenge.Id.String() + "/codes"
		note(b.do("POST", codesPath, nil))
		for range 6 {
			note(b.do("POST", verificationPath(challenge), `{"code":"999999"}`))
		}
		passCodePause(t, b, challenge)
		note(b.do("POST", codesPath, nil))
		return seen
	}
	if forTaken, forFree := observe(taken), observe(free); !slices.Equal(forTaken, forFree) {
		t.Errorf("answers differ:\n%q\n%q", forTaken, forFree)
	}

	// The first email to this address carried the code of its own sign-up.
	for number := 2; number <= 3; number++ {
		message := a.mail.wait(t, taken, number)
		if codePattern.MatchString(message.Text) || !strings.Contains(message.Text, publicURL+"/login") ||
			!strings.Contains(message.Text, publicURL+"/forgot-password") {
			t.Errorf("email to the owner: %s", message.Text)
		}
	}
}

func TestSignupAttempts(t *testing.T) {
	t.Parallel()
	a := newApp(t)
	b := a.newBrowser()
	email := newEmail()
	challenge := b.startSignup(email)
	code := a.mail.code(t, email)
	b.do("POST", verificationPath(challenge), `{"code":"12345"}`).wantError(http.StatusBadRequest, api.VALIDATIONFAILED)
	for range 4 {
		b.do("POST", verificationPath(challenge), api.CodeSubmit{Code: otherCode(code)}).wantError(http.StatusBadRequest, api.INVALIDCODE)
	}
	b.do("POST", verificationPath(challenge), api.CodeSubmit{Code: otherCode(code)}).wantError(http.StatusBadRequest, api.CODEEXPIRED)
	b.do("POST", verificationPath(challenge), api.CodeSubmit{Code: code}).wantError(http.StatusBadRequest, api.CODEEXPIRED)
}

func TestSignupParallelAttempts(t *testing.T) {
	t.Parallel()
	a := newApp(t)
	b := a.newBrowser()
	email := newEmail()
	challenge := b.startSignup(email)
	code := a.mail.code(t, email)

	bodies := make([]string, 40)
	var group sync.WaitGroup
	for i := range bodies {
		request := b.request("POST", verificationPath(challenge), api.CodeSubmit{Code: otherCode(code)})
		group.Go(func() { bodies[i] = b.send(request).Body.String() })
	}
	group.Wait()
	compared := 0
	for _, body := range bodies {
		if strings.Contains(body, "INVALID_CODE") {
			compared++
		}
	}
	if compared != 4 { // The fifth comparison already answers CODE_EXPIRED.
		t.Errorf("%d guesses answered INVALID_CODE, want 4", compared)
	}
	if attempts := queryValue[int](t, "SELECT attempts FROM signups WHERE id = $1", challenge.Id); attempts != 5 {
		t.Errorf("%d attempts counted, want 5", attempts)
	}
	b.do("POST", verificationPath(challenge), api.CodeSubmit{Code: code}).wantError(http.StatusBadRequest, api.CODEEXPIRED)
}

func TestSignupParallelRightCode(t *testing.T) {
	t.Parallel()
	a := newApp(t)
	b := a.newBrowser()
	email := newEmail()
	challenge := b.startSignup(email)
	code := a.mail.code(t, email)
	statuses := make([]int, 4)
	var group sync.WaitGroup
	for i := range statuses {
		request := b.request("POST", verificationPath(challenge), api.CodeSubmit{Code: code})
		group.Go(func() { statuses[i] = b.send(request).Code })
	}
	group.Wait()
	slices.Sort(statuses)
	if !slices.Equal(statuses, []int{201, 404, 404, 404}) {
		t.Errorf("statuses %v", statuses)
	}
}

func TestSignupResend(t *testing.T) {
	t.Parallel()
	a := newApp(t)
	b := a.newBrowser()
	email := newEmail()
	challenge := b.startSignup(email)
	codesPath := "/signups/" + challenge.Id.String() + "/codes"
	oldCode := a.mail.code(t, email)
	b.do("POST", codesPath, nil).wantError(http.StatusTooManyRequests, api.TOOMANYATTEMPTS)

	resend := func() response {
		passCodePause(t, b, challenge)
		return b.do("POST", codesPath, nil)
	}
	// A new code replaces the old one and forgives both used up attempts and an expired code.
	execute(t, "UPDATE signups SET attempts = 5, expires_at = now() - interval '1 second' WHERE id = $1", challenge.Id)
	b.do("POST", verificationPath(challenge), api.CodeSubmit{Code: oldCode}).wantError(http.StatusBadRequest, api.CODEEXPIRED)
	renewed := decode[api.EmailChallenge](resend().want(http.StatusCreated))
	if renewed.Id != challenge.Id || !renewed.ExpiresAt.After(challenge.ExpiresAt) {
		t.Errorf("renewed challenge %+v", renewed)
	}
	newCode := codeIn(t, a.mail.wait(t, email, 2))
	if oldCode != newCode {
		b.do("POST", verificationPath(challenge), api.CodeSubmit{Code: oldCode}).wantError(http.StatusBadRequest, api.INVALIDCODE)
	}
	for number := 2; number <= 5; number++ {
		resend().want(http.StatusCreated)
		newCode = codeIn(t, a.mail.wait(t, email, number+1))
	}
	resend().wantError(http.StatusConflict, api.TOOMANYCODES)
	// A new start has codes again.
	b.startSignup(email)
	a.mail.wait(t, email, 7)
	b.do("POST", verificationPath(challenge), api.CodeSubmit{Code: newCode}).want(http.StatusCreated)
}

func TestSignupNotFound(t *testing.T) {
	t.Parallel()
	b := newApp(t).newBrowser()
	for _, id := range []string{unknownID, "not-a-uuid"} {
		b.do("POST", "/signups/"+id+"/codes", nil).wantError(http.StatusNotFound, api.NOTFOUND)
		b.do("POST", "/signups/"+id+"/verification", api.CodeSubmit{Code: "123456"}).wantError(http.StatusNotFound, api.NOTFOUND)
	}
	b.do("GET", "/nothing", nil).wantError(http.StatusNotFound, api.NOTFOUND)
}

func TestSignupEmailTaken(t *testing.T) {
	t.Parallel()
	a := newApp(t)
	first, second := a.newBrowser(), a.newBrowser()
	email := newEmail()
	waiting := first.startSignup(email)
	code := a.mail.code(t, email)
	second.signUp(strings.ToUpper(email))
	first.do("POST", verificationPath(waiting), api.CodeSubmit{Code: code}).wantError(http.StatusConflict, api.EMAILTAKEN)
}

func TestSignupLimits(t *testing.T) {
	t.Parallel()
	a := newApp(t)
	b := a.newBrowser()
	for range 20 {
		b.startSignup(newEmail())
	}
	body := api.SignupCreate{FullName: "A", Email: newEmail(), Password: goodPassword}
	b.do("POST", "/signups", body).wantError(http.StatusTooManyRequests, api.TOOMANYATTEMPTS)

	email := newEmail()
	for range 10 {
		a.newBrowser().startSignup(email)
	}
	body.Email = strings.ToUpper(email)
	a.newBrowser().do("POST", "/signups", body).wantError(http.StatusTooManyRequests, api.TOOMANYATTEMPTS)

	other := a.newBrowser()
	challenge := other.startSignup(newEmail())
	for range 60 {
		other.do("POST", verificationPath(challenge), api.CodeSubmit{Code: "123456"})
	}
	other.do("POST", verificationPath(challenge), api.CodeSubmit{Code: "123456"}).wantError(http.StatusTooManyRequests, api.TOOMANYATTEMPTS)
}

// X-10: sending the form again does not pass the pause between codes.
func TestSignupCodePause(t *testing.T) {
	t.Parallel()
	a := newApp(t)
	taken, free := newEmail(), newEmail()
	a.newBrowser().signUp(taken)
	for _, email := range []string{taken, free} {
		b := a.newBrowser()
		challenge := b.startSignup(email)
		body := api.SignupCreate{FullName: "A", Email: strings.ToUpper(email), Password: goodPassword}
		answer := b.do("POST", "/signups", body)
		answer.wantError(http.StatusTooManyRequests, api.TOOMANYATTEMPTS)
		if seconds, _ := strconv.Atoi(answer.Header().Get("Retry-After")); seconds < 30 || seconds > 60 {
			t.Errorf("wait %d seconds", seconds)
		}
		passCodePause(t, b, challenge)
		b.do("POST", "/signups/"+challenge.Id.String()+"/codes", nil).want(http.StatusCreated)
		b.do("POST", "/signups", body).wantError(http.StatusTooManyRequests, api.TOOMANYATTEMPTS)
		passCodePause(t, b, challenge)
		b.do("POST", "/signups", body).want(http.StatusCreated)
		// Somebody else is not held back by it.
		a.newBrowser().startSignup(email)
	}
}
