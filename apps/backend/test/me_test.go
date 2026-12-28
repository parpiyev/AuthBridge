//go:build integration

package test

import (
	"net/http"
	"slices"
	"strings"
	"testing"
	"time"

	"authbridge/backend/internal/entrypoints/client/api"
	"authbridge/backend/internal/modules/cleanup"
)

func confirmationPath(challenge api.EmailChallenge) string {
	return "/me/email-verifications/" + challenge.Id.String() + "/confirmation"
}

func TestMeNeedsSession(t *testing.T) {
	t.Parallel()
	b := newApp(t).newBrowser()
	for _, token := range []string{"", "wrong"} {
		if token != "" {
			b.cookies["session"] = token
		}
		for _, operation := range append(accountOperations, [2]string{"GET", "/me"}) {
			b.do(operation[0], operation[1], nil).wantError(http.StatusUnauthorized, api.UNAUTHENTICATED)
		}
	}
}

// X-01: a page that shows one account must not change another one.
func TestAccountChanged(t *testing.T) {
	t.Parallel()
	a := newApp(t)
	first, second := newEmail(), newEmail()
	b := a.newBrowser()
	shown := b.signUp(first).Id.String()
	current := b.signUp(second)
	for _, operation := range accountOperations {
		send := func(accountIDs ...string) response {
			request := b.request(operation[0], operation[1], nil)
			request.Header.Del("X-Account-Id")
			for _, id := range accountIDs {
				request.Header.Add("X-Account-Id", id)
			}
			return b.send(request)
		}
		// Even before the body is read: it is empty here.
		send(shown).wantError(http.StatusConflict, api.ACCOUNTCHANGED)
		send().wantError(http.StatusBadRequest, api.VALIDATIONFAILED)
		send("").wantError(http.StatusBadRequest, api.VALIDATIONFAILED)
		send("me").wantError(http.StatusBadRequest, api.VALIDATIONFAILED)
		send(shown, current.Id.String()).wantError(http.StatusBadRequest, api.VALIDATIONFAILED)
	}
	if me := b.me(); me.Id != current.Id || me.FullName != current.FullName {
		t.Errorf("account %+v", me)
	}
	b.do("DELETE", "/me", nil).want(http.StatusNoContent)
	a.newBrowser().signIn(first, goodPassword).want(http.StatusCreated)
}

// accountOperations change the signed-in account.
var accountOperations = [][2]string{
	{"PATCH", "/me"}, {"DELETE", "/me"}, {"PUT", "/me/password"}, {"DELETE", "/me/identities/google"},
	{"POST", "/me/email-verifications"}, {"POST", "/me/email-verifications/" + unknownID + "/codes"},
	{"POST", "/me/email-verifications/" + unknownID + "/confirmation"},
}

func TestRecentSignIn(t *testing.T) {
	t.Parallel()
	b := newApp(t).newBrowser()
	email := newEmail()
	me := b.signUp(email)
	if left := time.Until(me.RecentSignInUntil); left < 9*time.Minute || left > 10*time.Minute {
		t.Errorf("recent sign-in ends in %s", left)
	}

	makeSignInOld(t, me)
	if old := b.me(); !old.RecentSignInUntil.Before(time.Now()) {
		t.Errorf("recent sign-in until %s", old.RecentSignInUntil)
	}
	for _, operation := range []struct {
		method, path string
		body         any
	}{
		{"DELETE", "/me", nil},
		{"PUT", "/me/password", api.PasswordSet{Password: newPassword}},
		{"DELETE", "/me/identities/google", nil},
		{"POST", "/me/email-verifications", api.EmailVerificationCreate{Email: newEmail()}},
	} {
		b.do(operation.method, operation.path, operation.body).wantError(http.StatusForbidden, api.REAUTHENTICATIONREQUIRED)
	}
	// The name is not sensitive.
	b.do("PATCH", "/me", api.MeUpdate{FullName: "Other"}).want(http.StatusOK)

	b.signIn(email, goodPassword).want(http.StatusCreated)
	b.do("PUT", "/me/password", api.PasswordSet{Password: newPassword}).want(http.StatusNoContent)
}

func TestUpdateMe(t *testing.T) {
	t.Parallel()
	b := newApp(t).newBrowser()
	b.signUp(newEmail())
	if me := decode[api.Me](b.do("PATCH", "/me", api.MeUpdate{FullName: "  Oʻktam "}).want(http.StatusOK)); me.FullName != "Oʻktam" {
		t.Errorf("name %q", me.FullName)
	}
	b.do("PATCH", "/me", api.MeUpdate{FullName: " "}).wantInvalid(api.ErrorFieldFullName)
	b.do("PATCH", "/me", api.MeUpdate{FullName: "\u200b"}).wantInvalid(api.ErrorFieldFullName)
}

func TestSetPassword(t *testing.T) {
	t.Parallel()
	a := newApp(t)
	email := newEmail()
	b, other := a.newBrowser(), a.newBrowser()
	b.signUp(email)
	other.signIn(email, goodPassword).want(http.StatusCreated)
	b.askReset(email)
	token := tokenIn(t, a.mail.wait(t, email, 2))

	b.do("PUT", "/me/password", api.PasswordSet{Password: "short"}).wantInvalid(api.ErrorFieldPassword)
	b.do("PUT", "/me/password", api.PasswordSet{Password: "          "}).wantInvalid(api.ErrorFieldPassword)
	b.do("PUT", "/me/password", api.PasswordSet{Password: "qwerty123"}).wantError(http.StatusBadRequest, api.PASSWORDTOOCOMMON)
	b.do("PUT", "/me/password", api.PasswordSet{Password: newPassword}).want(http.StatusNoContent)
	b.me()
	other.do("GET", "/me", nil).wantError(http.StatusUnauthorized, api.UNAUTHENTICATED)
	other.completeReset(token, goodPassword).wantError(http.StatusBadRequest, api.INVALIDRESETTOKEN)
	other.signIn(email, goodPassword).wantError(http.StatusUnauthorized, api.INVALIDCREDENTIALS)
	other.signIn(email, newPassword).want(http.StatusCreated)

	facebook := a.newBrowser()
	facebook.oauth("facebook", "signin", newProfile(newEmail(), false)).wantRedirect("/account")
	facebook.do("PUT", "/me/password", api.PasswordSet{Password: newPassword}).wantError(http.StatusConflict, api.EMAILNOTVERIFIED)
}

func TestDeleteIdentity(t *testing.T) {
	t.Parallel()
	a := newApp(t)
	b := a.newBrowser()
	b.oauth("google", "signin", newProfile(newEmail(), true)).wantRedirect("/account")
	b.do("DELETE", "/me/identities/facebook", nil).wantError(http.StatusNotFound, api.NOTFOUND)
	b.do("DELETE", "/me/identities/github", nil).wantError(http.StatusNotFound, api.NOTFOUND)
	b.do("DELETE", "/me/identities/google", nil).wantError(http.StatusConflict, api.LASTSIGNINMETHOD)
	if me := b.me(); len(me.Identities) != 1 {
		t.Errorf("identity removed: %+v", me)
	}

	// Another provider is enough, and so is a password.
	b.oauth("facebook", "link", newProfile("", false)).wantRedirect("/account?linked=facebook")
	b.do("DELETE", "/me/identities/google", nil).want(http.StatusNoContent)
	b.do("DELETE", "/me/identities/facebook", nil).wantError(http.StatusConflict, api.LASTSIGNINMETHOD)
	b.do("PUT", "/me/password", api.PasswordSet{Password: newPassword}).want(http.StatusNoContent)
	b.do("DELETE", "/me/identities/facebook", nil).want(http.StatusNoContent)
	if me := b.me(); len(me.Identities) != 0 || !me.HasPassword {
		t.Errorf("account %+v", me)
	}
}

func (b *browser) startEmailVerification(email string) api.EmailChallenge {
	b.app.t.Helper()
	return decode[api.EmailChallenge](b.do("POST", "/me/email-verifications", api.EmailVerificationCreate{Email: email}).
		want(http.StatusCreated))
}

// passVerificationPause lets 61 seconds pass since the last code.
func passVerificationPause(t *testing.T, b *browser, challenge api.EmailChallenge) {
	t.Helper()
	execute(t, "UPDATE email_verifications SET code_sent_at = code_sent_at - interval '61 seconds' WHERE id = $1", challenge.Id)
	makeHitsOld(t, "email_verification.code_pause", 61*time.Second, b.accountID())
}

func TestEmailVerification(t *testing.T) {
	t.Parallel()
	a := newApp(t)
	b := a.newBrowser()
	b.oauth("facebook", "signin", newProfile("", false)).wantRedirect("/account")
	email := newEmail()
	b.do("POST", "/me/email-verifications", `{"email":"x"}`).wantError(http.StatusBadRequest, api.VALIDATIONFAILED)
	challenge := b.startEmailVerification(email)
	code := a.mail.code(t, email)
	codesPath := "/me/email-verifications/" + challenge.Id.String() + "/codes"

	stranger := a.newBrowser()
	stranger.oauth("facebook", "signin", newProfile("", false)).wantRedirect("/account")
	stranger.do("POST", confirmationPath(challenge), api.CodeSubmit{Code: code}).wantError(http.StatusNotFound, api.NOTFOUND)
	stranger.do("POST", codesPath, nil).wantError(http.StatusNotFound, api.NOTFOUND)

	b.do("POST", confirmationPath(challenge), `{"code":"x"}`).wantError(http.StatusBadRequest, api.VALIDATIONFAILED)
	b.do("POST", codesPath, nil).wantError(http.StatusTooManyRequests, api.TOOMANYATTEMPTS)
	for range 4 {
		b.do("POST", confirmationPath(challenge), api.CodeSubmit{Code: otherCode(code)}).wantError(http.StatusBadRequest, api.INVALIDCODE)
	}
	for _, tried := range []string{otherCode(code), code} {
		b.do("POST", confirmationPath(challenge), api.CodeSubmit{Code: tried}).wantError(http.StatusBadRequest, api.CODEEXPIRED)
	}

	passVerificationPause(t, b, challenge)
	b.do("POST", codesPath, nil).want(http.StatusCreated)
	code = codeIn(t, a.mail.wait(t, email, 2))
	me := decode[api.Me](b.do("POST", confirmationPath(challenge), api.CodeSubmit{Code: code}).want(http.StatusOK))
	if me.Email == nil || *me.Email != email || !me.IsEmailVerified {
		t.Errorf("account %+v", me)
	}
	b.do("POST", confirmationPath(challenge), api.CodeSubmit{Code: code}).wantError(http.StatusNotFound, api.NOTFOUND)
	b.do("POST", "/me/email-verifications", api.EmailVerificationCreate{Email: newEmail()}).
		wantError(http.StatusConflict, api.EMAILALREADYVERIFIED)
	b.do("PUT", "/me/password", api.PasswordSet{Password: newPassword}).want(http.StatusNoContent)
}

func TestEmailVerificationOfTakenEmail(t *testing.T) {
	t.Parallel()
	a := newApp(t)
	taken, contested := newEmail(), newEmail()
	a.newBrowser().signUp(taken)
	b := a.newBrowser()
	b.oauth("facebook", "signin", newProfile("", false)).wantRedirect("/account")

	challenge := b.startEmailVerification(taken)
	message := a.mail.wait(t, taken, 2)
	if codePattern.MatchString(message.Text) || !strings.Contains(message.Text, publicURL+"/login") {
		t.Errorf("email to the owner: %s", message.Text)
	}
	b.do("POST", confirmationPath(challenge), api.CodeSubmit{Code: "123456"}).wantError(http.StatusBadRequest, api.INVALIDCODE)

	// Another account confirms the email while the code is on its way.
	passVerificationPause(t, b, challenge)
	challenge = b.startEmailVerification(contested)
	code := a.mail.code(t, contested)
	a.newBrowser().oauth("google", "signin", newProfile(contested, true)).wantRedirect("/account")
	b.do("POST", confirmationPath(challenge), api.CodeSubmit{Code: code}).wantError(http.StatusConflict, api.EMAILTAKEN)
}

// X-09, X-10: the same rules as for signing up.
func TestEmailVerificationCodes(t *testing.T) {
	t.Parallel()
	a := newApp(t)
	b := a.newBrowser()
	b.oauth("facebook", "signin", newProfile("", false)).wantRedirect("/account")
	challenge := b.startEmailVerification(newEmail())
	b.do("POST", "/me/email-verifications", api.EmailVerificationCreate{Email: newEmail()}).
		wantError(http.StatusTooManyRequests, api.TOOMANYATTEMPTS)
	codesPath := "/me/email-verifications/" + challenge.Id.String() + "/codes"
	for range 5 {
		passVerificationPause(t, b, challenge)
		b.do("POST", codesPath, nil).want(http.StatusCreated)
	}
	b.do("POST", "/me/email-verifications", api.EmailVerificationCreate{Email: newEmail()}).
		wantError(http.StatusTooManyRequests, api.TOOMANYATTEMPTS)
	passVerificationPause(t, b, challenge)
	b.do("POST", codesPath, nil).wantError(http.StatusConflict, api.TOOMANYCODES)
	b.startEmailVerification(newEmail())
}

func TestEmailVerificationLimit(t *testing.T) {
	t.Parallel()
	b := newApp(t).newBrowser()
	b.oauth("facebook", "signin", newProfile("", false)).wantRedirect("/account")
	for range 10 {
		passVerificationPause(t, b, b.startEmailVerification(newEmail()))
	}
	b.do("POST", "/me/email-verifications", api.EmailVerificationCreate{Email: newEmail()}).
		wantError(http.StatusTooManyRequests, api.TOOMANYATTEMPTS)
}

func TestDeleteMe(t *testing.T) {
	t.Parallel()
	a := newApp(t)
	email := newEmail()
	b := a.newBrowser()
	abandoned := a.newBrowser().startSignup(email)
	google := newProfile(newEmail(), true)
	me := func() api.Me {
		challenge := b.startSignup(email)
		code := codeIn(t, a.mail.wait(t, email, 2))
		return decode[api.Me](b.do("POST", verificationPath(challenge), api.CodeSubmit{Code: code}).want(http.StatusCreated))
	}()
	b.oauth("google", "link", google).wantRedirect("/account?linked=google")
	b.askReset(email)
	a.mail.wait(t, email, 3)
	other := a.newBrowser()
	other.signIn(email, goodPassword).want(http.StatusCreated)
	waiting := a.newBrowser()
	waiting.oauth("facebook", "signin", newProfile(email, false)).wantRedirect("/link")
	b.startOAuth("facebook", "link")

	b.do("DELETE", "/me", nil).want(http.StatusNoContent)
	if _, ok := b.cookies["session"]; ok {
		t.Error("the session cookie stayed")
	}
	isAnonymous := queryValue[bool](t, `SELECT is_deleted AND full_name IS NULL AND email IS NULL
		AND email_verified_at IS NULL AND password_hash IS NULL FROM users WHERE id = $1`, me.Id)
	if !isAnonymous {
		t.Error("personal data stayed")
	}
	left := queryValue[int](t, `SELECT (SELECT count(*) FROM identities WHERE user_id = $1)
		+ (SELECT count(*) FROM sessions WHERE user_id = $1)
		+ (SELECT count(*) FROM password_resets WHERE user_id = $1)
		+ (SELECT count(*) FROM email_verifications WHERE user_id = $1)
		+ (SELECT count(*) FROM pending_links WHERE user_id = $1)
		+ (SELECT count(*) FROM oauth_states WHERE user_id = $1)
		+ (SELECT count(*) FROM signups WHERE id = $2)`, me.Id, abandoned.Id)
	if left != 0 {
		t.Errorf("%d rows stayed", left)
	}
	other.do("GET", "/me", nil).wantError(http.StatusUnauthorized, api.UNAUTHENTICATED)
	waiting.do("GET", "/identity-links/current", nil).wantError(http.StatusNotFound, api.NOTFOUND)
	other.signIn(email, goodPassword).wantError(http.StatusUnauthorized, api.INVALIDCREDENTIALS)

	// The same person gets a new account.
	b.oauth("google", "signin", google).wantRedirect("/account")
	if b.me().Id == me.Id {
		t.Error("the deleted account came back")
	}
}

func TestCleanup(t *testing.T) {
	// Not parallel: it removes the rows other tests have made expire on purpose.
	a := newApp(t)
	email := newEmail()
	b := a.newBrowser()
	me := b.signUp(email)
	challenge := b.startSignup(newEmail())
	b.askReset(email)
	a.mail.wait(t, email, 2)
	b.startOAuth("facebook", "link")
	a.newBrowser().oauth("facebook", "signin", newProfile(email, false)).wantRedirect("/link")
	for _, statement := range []string{
		"UPDATE sessions SET expires_at = now() - interval '1 second' WHERE user_id = $1",
		"UPDATE password_resets SET expires_at = now() - interval '1 second' WHERE user_id = $1",
		"UPDATE pending_links SET expires_at = now() - interval '1 second' WHERE user_id = $1",
		"UPDATE oauth_states SET expires_at = now() - interval '1 second' WHERE user_id = $1",
		"UPDATE auth_events SET created_at = now() - interval '91 days' WHERE user_id = $1",
	} {
		execute(t, statement, me.Id)
	}
	execute(t, "UPDATE signups SET expires_at = now() - interval '61 minutes' WHERE id = $1", challenge.Id)
	const oldHit = "INSERT INTO rate_limit_hits (action, key_hash, created_at) VALUES ('cleanup.test', 'x', now() - interval '25 hours')"
	execute(t, oldHit)

	cleanup.Clean(t.Context(), store)
	counts := queryValue[[]int](t, `SELECT ARRAY[
		(SELECT count(*) FROM sessions WHERE user_id = $1),
		(SELECT count(*) FROM password_resets WHERE user_id = $1),
		(SELECT count(*) FROM pending_links WHERE user_id = $1),
		(SELECT count(*) FROM oauth_states WHERE user_id = $1),
		(SELECT count(*) FROM auth_events WHERE user_id = $1),
		(SELECT count(*) FROM signups WHERE id = $2),
		(SELECT count(*) FROM rate_limit_hits WHERE action = 'cleanup.test')]`, me.Id, challenge.Id)
	if !slices.Equal(counts, make([]int, len(counts))) {
		t.Errorf("rows left: %v", counts)
	}
	if users := queryValue[int](t, "SELECT count(*) FROM users WHERE id = $1", me.Id); users != 1 {
		t.Error("the account was removed")
	}
}
