//go:build integration

package test

import (
	"net/http"
	"testing"

	"authbridge/backend/internal/entrypoints/client/api"
)

const newPassword = "another good password"

func (b *browser) askReset(email string) {
	b.app.t.Helper()
	answer := b.do("POST", "/password-resets", api.PasswordResetCreate{Email: email}).want(http.StatusAccepted)
	if answer.Body.Len() != 0 {
		b.app.t.Errorf("body %q", answer.Body)
	}
}

func (b *browser) completeReset(token, password string) response {
	b.app.t.Helper()
	return b.do("PUT", "/password-resets/current", api.PasswordResetComplete{Token: token, Password: password})
}

func TestPasswordReset(t *testing.T) {
	t.Parallel()
	a := newApp(t)
	email := newEmail()
	signedIn := a.newBrowser()
	me := signedIn.signUp(email)

	b := a.newBrowser()
	b.askReset(email)
	olderToken := tokenIn(t, a.mail.wait(t, email, 2))
	b.askReset(email)
	token := tokenIn(t, a.mail.wait(t, email, 3))

	b.completeReset(olderToken, newPassword).wantError(http.StatusBadRequest, api.INVALIDRESETTOKEN)
	b.completeReset(token, "short").wantError(http.StatusBadRequest, api.VALIDATIONFAILED)
	b.completeReset("", newPassword).wantError(http.StatusBadRequest, api.VALIDATIONFAILED)
	b.completeReset(token, "password123").wantError(http.StatusBadRequest, api.PASSWORDTOOCOMMON)

	if got := decode[api.Me](b.completeReset(token, newPassword).want(http.StatusOK)); got.Id != me.Id {
		t.Errorf("account %+v", got)
	}
	b.me()
	b.completeReset(token, newPassword).wantError(http.StatusBadRequest, api.INVALIDRESETTOKEN)
	signedIn.do("GET", "/me", nil).wantError(http.StatusUnauthorized, api.UNAUTHENTICATED)
	b.signIn(email, goodPassword).wantError(http.StatusUnauthorized, api.INVALIDCREDENTIALS)
	b.signIn(email, newPassword).want(http.StatusCreated)
}

func TestPasswordResetExpired(t *testing.T) {
	t.Parallel()
	a := newApp(t)
	email := newEmail()
	b := a.newBrowser()
	me := b.signUp(email)
	b.askReset(email)
	token := tokenIn(t, a.mail.wait(t, email, 2))
	execute(t, "UPDATE password_resets SET expires_at = now() - interval '1 second' WHERE user_id = $1", me.Id)
	b.completeReset(token, newPassword).wantError(http.StatusBadRequest, api.INVALIDRESETTOKEN)
}

func TestPasswordResetOnlyForConfirmedEmail(t *testing.T) {
	t.Parallel()
	a := newApp(t)
	unknown, unconfirmed, confirmed := newEmail(), newEmail(), newEmail()
	a.newBrowser().oauth("facebook", "signin", newProfile(unconfirmed, false)).wantRedirect("/account")
	a.newBrowser().oauth("google", "signin", newProfile(confirmed, true)).wantRedirect("/account")

	b := a.newBrowser()
	for _, email := range []string{unknown, unconfirmed, confirmed} {
		b.askReset(email)
	}
	// A Google account gets its first password this way.
	token := tokenIn(t, a.mail.wait(t, confirmed, 1))
	if me := decode[api.Me](b.completeReset(token, newPassword).want(http.StatusOK)); !me.HasPassword || len(me.Identities) != 1 {
		t.Errorf("account %+v", me)
	}
	if len(a.mail.to(unknown))+len(a.mail.to(unconfirmed)) != 0 {
		t.Error("email sent without a confirmed account")
	}
	b.do("POST", "/password-resets", `{"email":"x"}`).wantError(http.StatusBadRequest, api.VALIDATIONFAILED)
}

func TestPasswordResetLimits(t *testing.T) {
	t.Parallel()
	a := newApp(t)
	email := newEmail()
	for range 5 {
		a.newBrowser().askReset(email)
	}
	b := a.newBrowser()
	b.do("POST", "/password-resets", api.PasswordResetCreate{Email: email}).wantError(http.StatusTooManyRequests, api.TOOMANYATTEMPTS)
	for range 30 {
		b.completeReset("wrong", newPassword).wantError(http.StatusBadRequest, api.INVALIDRESETTOKEN)
	}
	b.completeReset("wrong", newPassword).wantError(http.StatusTooManyRequests, api.TOOMANYATTEMPTS)
}
