//go:build integration

package test

import (
	"net/http"
	"net/url"
	"sync"
	"testing"
	"time"

	"authbridge/backend/internal/entrypoints"
	"authbridge/backend/internal/entrypoints/client/api"
	"authbridge/backend/internal/infrastructure/oauth"
)

// The rows of the table in docs/tz.md 3.4.

func TestOAuthNewAccount(t *testing.T) {
	t.Parallel()
	a := newApp(t)
	for name, test := range map[string]struct {
		provider     string
		profile      oauth.Profile
		wantVerified bool
	}{
		"google, confirmed email":   {"google", newProfile(newEmail(), true), true},
		"google, unconfirmed email": {"google", newProfile(newEmail(), false), false},
		"google, no email":          {"google", newProfile("", false), false},
		"facebook, email":           {"facebook", newProfile(newEmail(), false), false},
		"facebook, no email":        {"facebook", newProfile("", false), false},
	} {
		b := a.newBrowser()
		b.oauth(test.provider, "signin", test.profile).wantRedirect("/account")
		me := b.me()
		if me.FullName != test.profile.Name || me.IsEmailVerified != test.wantVerified || me.HasPassword ||
			len(me.Identities) != 1 || string(me.Identities[0].Provider) != test.provider {
			t.Errorf("%s: account %+v", name, me)
		}
		for _, email := range []*string{me.Email, me.Identities[0].Email} {
			if (email == nil) != (test.profile.Email == "") || email != nil && *email != test.profile.Email {
				t.Errorf("%s: email %v", name, email)
			}
		}

		// The second time it is the same account.
		again := a.newBrowser()
		again.oauth(test.provider, "signin", test.profile).wantRedirect("/account")
		if again.me().Id != me.Id {
			t.Errorf("%s: another account on the second sign-in", name)
		}
	}
}

func TestOAuthUnconfirmedEmailsDoNotMatch(t *testing.T) {
	t.Parallel()
	a := newApp(t)
	email := newEmail()
	first, second := a.newBrowser(), a.newBrowser()
	first.oauth("facebook", "signin", newProfile(email, false)).wantRedirect("/account")
	second.oauth("google", "signin", newProfile(email, true)).wantRedirect("/account")
	if first.me().Id == second.me().Id {
		t.Error("accounts merged by an unconfirmed email")
	}
}

func TestPendingLinkCompletedByPassword(t *testing.T) {
	t.Parallel()
	a := newApp(t)
	email := newEmail()
	owner := a.newBrowser().signUp(email)

	b := a.newBrowser()
	profile := newProfile(email, false)
	b.oauth("facebook", "signin", profile).wantRedirect("/link")
	b.do("GET", "/me", nil).wantError(http.StatusUnauthorized, api.UNAUTHENTICATED)
	answer := b.do("GET", "/identity-links/current", nil).want(http.StatusOK)
	pending := decode[api.PendingLink](answer)
	// M1: nothing about how the existing account signs in.
	if fields := decode[map[string]any](answer); len(fields) != 2 {
		t.Errorf("pending link %v", fields)
	}
	if pending.Provider != api.Facebook || pending.Email != email {
		t.Errorf("pending link %+v", pending)
	}

	b.confirmLink(email, "wrong password").wantError(http.StatusUnauthorized, api.INVALIDCREDENTIALS)
	b.do("GET", "/identity-links/current", nil).want(http.StatusOK)
	me := decode[api.Me](b.confirmLink(email, goodPassword).want(http.StatusCreated))
	if me.Id != owner.Id || len(me.Identities) != 1 || me.Identities[0].Provider != api.Facebook {
		t.Errorf("account %+v", me)
	}
	if _, ok := b.cookies["pending_link"]; ok {
		t.Error("the pending link cookie stayed")
	}
	b.do("GET", "/identity-links/current", nil).wantError(http.StatusNotFound, api.NOTFOUND)

	later := a.newBrowser()
	later.oauth("facebook", "signin", profile).wantRedirect("/account")
	if later.me().Id != owner.Id {
		t.Error("the linked provider signs in to another account")
	}
}

func TestPendingLinkCompletedByOAuth(t *testing.T) {
	t.Parallel()
	a := newApp(t)
	email := newEmail()
	google := newProfile(email, true)
	a.newBrowser().oauth("google", "signin", google).wantRedirect("/account")

	b := a.newBrowser()
	b.oauth("facebook", "signin", newProfile(email, false)).wantRedirect("/link")
	b.oauth("google", "confirm-link", google).wantRedirect("/account?linked=facebook")
	if me := b.me(); len(me.Identities) != 2 {
		t.Errorf("account %+v", me)
	}
	if _, ok := b.cookies["pending_link"]; ok {
		t.Error("the pending link cookie stayed")
	}
	// With nothing pending there is nothing to confirm.
	b.do("GET", "/oauth/google/authorization?intent=confirm-link", nil).wantRedirect("/login?error=LINK_EXPIRED")
	b.oauth("google", "signin", google).wantRedirect("/account")
}

// H2: a pending link planted in somebody's browser must not be completed by their ordinary sign-in.
func TestPendingLinkForgottenByOtherSignIns(t *testing.T) {
	t.Parallel()
	a := newApp(t)
	email := newEmail()
	google := newProfile(email, true)
	owner := a.newBrowser()
	owner.signUp(email)
	owner.oauth("google", "link", google).wantRedirect("/account?linked=google")

	attacker := newProfile(email, false)
	for name, signIn := range map[string]func(b *browser) response{
		"password": func(b *browser) response { return b.signIn(email, goodPassword).want(http.StatusCreated) },
		"google":   func(b *browser) response { return b.oauth("google", "signin", google).wantRedirect("/account") },
		"google started earlier": func(b *browser) response {
			token := b.cookies["pending_link"]
			state := b.startOAuth("google", "signin")
			// A link that came while the person was at Google. The start has removed the row of the first one.
			b.oauth("facebook", "signin", attacker).wantRedirect("/link")
			if b.cookies["pending_link"] == token {
				t.Error("the pending link did not change")
			}
			return b.finishOAuth("google", state, a.google.agree(google)).wantRedirect("/account")
		},
		"link": func(b *browser) response {
			b.cookies["session"] = owner.cookies["session"]
			return b.oauth("google", "link", google).wantRedirect("/account?linked=google")
		},
		"reauthenticate": func(b *browser) response {
			b.cookies["session"] = owner.cookies["session"]
			answer := b.oauth("google", "reauthenticate", google).wantRedirect("/account")
			owner.cookies["session"] = b.cookies["session"]
			return answer
		},
		"another person signs up": func(b *browser) response { b.signUp(newEmail()); return response{} },
		"reset": func(b *browser) response {
			number := len(a.mail.to(email)) + 1
			b.askReset(email)
			answer := b.completeReset(tokenIn(t, a.mail.wait(t, email, number)), goodPassword).want(http.StatusOK)
			owner.cookies["session"] = b.cookies["session"]
			return answer
		},
	} {
		b := a.newBrowser()
		b.oauth("facebook", "signin", attacker).wantRedirect("/link")
		token := b.cookies["pending_link"]
		signIn(b)
		if _, ok := b.cookies["pending_link"]; ok {
			t.Errorf("%s: the cookie stayed", name)
		}
		b.cookies["pending_link"] = token
		b.do("GET", "/identity-links/current", nil).wantError(http.StatusNotFound, api.NOTFOUND)
	}
	if count := queryValue[int](t, "SELECT count(*) FROM identities WHERE provider_user_id = $1", attacker.ProviderUserID); count != 0 {
		t.Error("the attacker's Facebook was linked")
	}
	if count := queryValue[int](t, "SELECT count(*) FROM pending_links WHERE provider_user_id = $1", attacker.ProviderUserID); count != 0 {
		t.Errorf("%d pending links left", count)
	}
}

func TestConfirmLink(t *testing.T) {
	t.Parallel()
	a := newApp(t)
	email := newEmail()
	google := newProfile(email, true)
	owner := a.newBrowser()
	owner.oauth("google", "signin", google).wantRedirect("/account")
	stranger := newProfile(newEmail(), true)
	a.newBrowser().oauth("google", "signin", stranger).wantRedirect("/account")

	b := a.newBrowser()
	b.oauth("facebook", "signin", newProfile(email, false)).wantRedirect("/link")
	// Neither a new account nor another one is opened, and the person may try again.
	for _, profile := range []oauth.Profile{newProfile(newEmail(), true), newProfile(email, true), stranger} {
		b.oauth("google", "confirm-link", profile).wantRedirect("/link?error=IDENTITY_NOT_LINKED")
		b.do("GET", "/me", nil).wantError(http.StatusUnauthorized, api.UNAUTHENTICATED)
	}
	state := b.startOAuth("google", "confirm-link")
	b.do("GET", "/oauth/google/callback?error=access_denied&state="+state, nil).wantRedirect("/link?error=OAUTH_DENIED")
	b.finishOAuth("google", b.startOAuth("google", "confirm-link"), "wrong").wantRedirect("/link?error=OAUTH_FAILED")
	b.headers["Sec-Fetch-Site"] = "cross-site"
	b.do("GET", "/oauth/google/authorization?intent=confirm-link", nil).wantRedirect("/link")
	delete(b.headers, "Sec-Fetch-Site")

	// X-04: the link got too old at Google. The person is signed in and is told about it.
	state = b.startOAuth("google", "confirm-link")
	execute(t, "UPDATE pending_links SET expires_at = now() - interval '1 second' WHERE token_hash = sha256($1)", []byte(b.cookies["pending_link"]))
	b.do("GET", "/oauth/google/authorization?intent=confirm-link", nil).wantRedirect("/login?error=LINK_EXPIRED")
	b.finishOAuth("google", state, a.google.agree(google)).wantRedirect("/account?error=LINK_EXPIRED")
	if me := b.me(); me.Id != owner.me().Id || len(me.Identities) != 1 {
		t.Errorf("account %+v", me)
	}
	if _, ok := b.cookies["pending_link"]; ok {
		t.Error("the pending link cookie stayed")
	}

	// The account already has another Google: it cannot have two.
	second := a.newBrowser()
	second.oauth("google", "signin", newProfile(email, true)).wantRedirect("/link")
	second.oauth("google", "confirm-link", google).wantRedirect("/account?error=OAUTH_FAILED")
	second.me()

	// The waiting account was linked somewhere else meanwhile.
	facebook := newProfile(email, false)
	third := a.newBrowser()
	third.oauth("facebook", "signin", facebook).wantRedirect("/link")
	other := a.newBrowser()
	other.signUp(newEmail())
	other.oauth("facebook", "link", facebook).wantRedirect("/account?linked=facebook")
	third.oauth("google", "confirm-link", google).wantRedirect("/account?error=IDENTITY_IN_USE")
}

// X-02: signing in again never opens another account.
func TestReauthenticate(t *testing.T) {
	t.Parallel()
	a := newApp(t)
	b := a.newBrowser()
	me := b.signUp(newEmail())
	google := newProfile(newEmail(), true)
	b.oauth("google", "link", google).wantRedirect("/account?linked=google")
	stranger := newProfile(newEmail(), true)
	a.newBrowser().oauth("google", "signin", stranger).wantRedirect("/account")
	makeSignInOld(t, me)
	unlinked := newProfile(newEmail(), true)
	for _, profile := range []oauth.Profile{unlinked, stranger} {
		b.oauth("google", "reauthenticate", profile).wantRedirect("/login?error=IDENTITY_NOT_LINKED")
	}
	if current := b.me(); current.Id != me.Id || current.RecentSignInUntil.After(time.Now()) {
		t.Errorf("account %+v", current)
	}
	if count := queryValue[int](t, "SELECT count(*) FROM users WHERE email = $1", unlinked.Email); count != 0 {
		t.Error("a new account was opened")
	}
	state := b.startOAuth("google", "reauthenticate")
	b.do("GET", "/oauth/google/callback?error=access_denied&state="+state, nil).wantRedirect("/login?error=OAUTH_DENIED")
	b.finishOAuth("google", b.startOAuth("google", "reauthenticate"), "wrong").wantRedirect("/login?error=OAUTH_FAILED")

	b.oauth("google", "reauthenticate", google).wantRedirect("/account")
	if current := b.me(); current.Id != me.Id || !current.RecentSignInUntil.After(time.Now()) {
		t.Errorf("account %+v", current)
	}

	// Another tab signed in to another account, or out, while the page of the provider was open.
	state = b.startOAuth("google", "reauthenticate")
	b.signUp(newEmail())
	b.finishOAuth("google", state, a.google.agree(google)).wantRedirect("/login?error=OAUTH_FAILED")
	if b.me().Id == me.Id {
		t.Error("the account changed back")
	}
	b.do("GET", "/oauth/google/authorization?intent=reauthenticate&account="+me.Id.String(), nil).wantRedirect("/account?error=ACCOUNT_CHANGED")
	b.do("GET", "/oauth/google/authorization?intent=reauthenticate", nil).wantRedirect("/account?error=ACCOUNT_CHANGED")
	b.do("GET", "/oauth/google/authorization?intent=reauthenticate&account=x", nil).wantRedirect("/login?error=OAUTH_FAILED")
	state = b.startOAuth("google", "reauthenticate")
	b.do("DELETE", "/sessions/current", nil).want(http.StatusNoContent)
	b.finishOAuth("google", state, a.google.agree(google)).wantRedirect("/login?error=OAUTH_FAILED")
	b.do("GET", "/oauth/google/authorization?intent=reauthenticate&account="+me.Id.String(), nil).wantRedirect("/login?error=UNAUTHENTICATED")
}

func TestPendingLinkNotCompleted(t *testing.T) {
	t.Parallel()
	a := newApp(t)
	email, otherEmail := newEmail(), newEmail()
	owner := a.newBrowser()
	owner.signUp(email)
	a.newBrowser().signUp(otherEmail)

	start := func() *browser {
		b := a.newBrowser()
		b.oauth("google", "signin", newProfile(email, true)).wantRedirect("/link")
		return b
	}
	wantUnlinked := func(name string) {
		t.Helper()
		if me := owner.me(); len(me.Identities) != 0 {
			t.Errorf("%s: linked %+v", name, me.Identities)
		}
	}

	cancelled := start()
	token := cancelled.cookies["pending_link"]
	cancelled.do("DELETE", "/identity-links/current", nil).want(http.StatusNoContent)
	cancelled.do("GET", "/identity-links/current", nil).wantError(http.StatusNotFound, api.NOTFOUND)
	cancelled.do("DELETE", "/identity-links/current", nil).want(http.StatusNoContent)
	cancelled.cookies["pending_link"] = token
	cancelled.confirmLink(email, goodPassword).want(http.StatusCreated)
	wantUnlinked("cancelled")

	stranger := start()
	token = stranger.cookies["pending_link"]
	if me := decode[api.Me](stranger.confirmLink(otherEmail, goodPassword).want(http.StatusCreated)); len(me.Identities) != 0 {
		t.Errorf("linked to another account: %+v", me)
	}
	if _, ok := stranger.cookies["pending_link"]; ok {
		t.Error("the pending link cookie stayed")
	}
	stranger.cookies["pending_link"] = token
	stranger.confirmLink(email, goodPassword).want(http.StatusCreated)
	wantUnlinked("another account")

	expired := start()
	execute(t, "UPDATE pending_links SET expires_at = now() - interval '1 second' WHERE token_hash = sha256($1)", []byte(expired.cookies["pending_link"]))
	expired.do("GET", "/identity-links/current", nil).wantError(http.StatusNotFound, api.NOTFOUND)
	if me := decode[api.Me](expired.confirmLink(email, goodPassword).want(http.StatusCreated)); len(me.Identities) != 0 {
		t.Errorf("linked by an expired link: %+v", me)
	}
	wantUnlinked("expired")

	// The link lives in the browser that started it.
	start()
	a.newBrowser().confirmLink(email, goodPassword).want(http.StatusCreated)
	wantUnlinked("another browser")
}

func TestOAuthDeniedAndFailed(t *testing.T) {
	t.Parallel()
	a := newApp(t)
	b := a.newBrowser()
	callback := func(parameters url.Values) response {
		return b.do("GET", "/oauth/google/callback?"+parameters.Encode(), nil)
	}
	callback(url.Values{"state": {b.startOAuth("google", "signin")}, "error": {"access_denied"}}).wantRedirect("/login?error=OAUTH_DENIED")
	callback(url.Values{"state": {b.startOAuth("google", "signin")}, "error": {"server_error"}}).wantRedirect("/login?error=OAUTH_FAILED")
	callback(url.Values{"state": {b.startOAuth("google", "signin")}}).wantRedirect("/login?error=OAUTH_FAILED")
	callback(url.Values{"state": {b.startOAuth("google", "signin")}, "code": {"wrong"}}).wantRedirect("/login?error=OAUTH_FAILED")
	callback(url.Values{}).wantRedirect("/login?error=OAUTH_FAILED")
	callback(url.Values{"state": {"a", "b"}, "code": {"c"}}).wantRedirect("/login?error=OAUTH_FAILED")
	b.do("GET", "/oauth/github/callback", nil).wantRedirect("/login?error=OAUTH_FAILED")

	b.signUp(newEmail())
	callback(url.Values{"state": {b.startOAuth("google", "link")}, "error": {"access_denied"}}).wantRedirect("/account?error=OAUTH_DENIED")
	callback(url.Values{"state": {b.startOAuth("google", "link")}, "code": {"wrong"}}).wantRedirect("/account?error=OAUTH_FAILED")
}

func TestOAuthState(t *testing.T) {
	t.Parallel()
	a := newApp(t)
	b := a.newBrowser()
	profile := newProfile(newEmail(), true)

	// Only the browser that started may finish.
	state := b.startOAuth("google", "signin")
	a.newBrowser().finishOAuth("google", state, a.google.agree(profile)).wantRedirect("/login?error=OAUTH_FAILED")
	// The state of one provider does not fit another.
	b.finishOAuth("facebook", state, a.facebook.agree(profile)).wantRedirect("/login?error=OAUTH_FAILED")

	state = b.startOAuth("google", "signin")
	b.finishOAuth("google", state, a.google.agree(profile)).wantRedirect("/account")
	if _, ok := b.cookies["oauth_state"]; ok {
		t.Error("the state cookie stayed")
	}
	b.cookies["oauth_state"] = state
	b.finishOAuth("google", state, a.google.agree(profile)).wantRedirect("/login?error=OAUTH_FAILED")

	state = b.startOAuth("google", "signin")
	execute(t, "UPDATE oauth_states SET expires_at = now() - interval '1 second' WHERE state_hash = sha256($1)", []byte(state))
	b.finishOAuth("google", state, a.google.agree(profile)).wantRedirect("/login?error=OAUTH_FAILED")
}

// X-05: signing in from two tabs at once.
func TestOAuthParallelAttempts(t *testing.T) {
	t.Parallel()
	a := newApp(t)
	b := a.newBrowser()
	google, facebook := newProfile(newEmail(), true), newProfile("", false)
	googleState, facebookState := b.startOAuth("google", "signin"), b.startOAuth("facebook", "signin")
	b.finishOAuth("google", googleState, a.google.agree(google)).wantRedirect("/account")
	b.finishOAuth("google", "unknown", a.google.agree(google)).wantRedirect("/login?error=OAUTH_FAILED")
	b.finishOAuth("facebook", facebookState, a.facebook.agree(facebook)).wantRedirect("/account")
	if _, ok := b.cookies["oauth_state"]; ok {
		t.Error("the state cookie stayed")
	}

	// The browser remembers the last five attempts.
	states := make([]string, 6)
	for i := range states {
		states[i] = b.startOAuth("google", "signin")
	}
	b.finishOAuth("google", states[0], a.google.agree(google)).wantRedirect("/login?error=OAUTH_FAILED")
	for _, i := range []int{3, 1, 5, 2, 4} {
		b.finishOAuth("google", states[i], a.google.agree(google)).wantRedirect("/account")
	}
}

func TestOAuthUnavailable(t *testing.T) {
	t.Parallel()
	a := newApp(t, func(deps *entrypoints.Dependencies) { delete(deps.Providers, "facebook") })
	b := a.newBrowser()
	for _, provider := range []string{"facebook", "github"} {
		b.do("GET", "/oauth/"+provider+"/authorization", nil).wantRedirect("/login?error=PROVIDER_UNAVAILABLE")
		b.do("GET", "/oauth/"+provider+"/authorization?intent=link", nil).wantRedirect("/login?error=UNAUTHENTICATED")
	}
	b.signUp(newEmail())
	b.do("GET", "/oauth/facebook/authorization?intent=signin", nil).wantRedirect("/login?error=PROVIDER_UNAVAILABLE")
	account := "&account=" + b.accountID()
	b.do("GET", "/oauth/facebook/authorization?intent=link"+account, nil).wantRedirect("/account?error=PROVIDER_UNAVAILABLE")
	b.do("GET", "/oauth/facebook/authorization?intent=reauthenticate"+account, nil).wantRedirect("/login?error=PROVIDER_UNAVAILABLE")
	email := newEmail()
	a.newBrowser().signUp(email)
	b.oauth("google", "signin", newProfile(email, true)).wantRedirect("/link")
	b.do("GET", "/oauth/facebook/authorization?intent=confirm-link", nil).wantRedirect("/link?error=PROVIDER_UNAVAILABLE")
}

func TestOAuthLink(t *testing.T) {
	t.Parallel()
	a := newApp(t)
	b := a.newBrowser()
	me := b.signUp(newEmail())
	profile := newProfile(newEmail(), true)

	b.oauth("google", "link", profile).wantRedirect("/account?linked=google")
	if linked := b.me(); linked.Id != me.Id || len(linked.Identities) != 1 || *linked.Email != *me.Email {
		t.Errorf("account %+v", linked)
	}
	b.oauth("google", "link", profile).wantRedirect("/account?linked=google")
	// One account has at most one Google.
	b.oauth("google", "link", newProfile(newEmail(), true)).wantRedirect("/account?error=OAUTH_FAILED")

	other := a.newBrowser()
	other.signUp(newEmail())
	other.oauth("google", "link", profile).wantRedirect("/account?error=IDENTITY_IN_USE")

	// Another account signed in while the provider's page was open.
	state := other.startOAuth("facebook", "link")
	other.signUp(newEmail())
	other.finishOAuth("facebook", state, a.facebook.agree(newProfile("", false))).wantRedirect("/account?error=OAUTH_FAILED")

	const path = "/oauth/facebook/authorization?intent=link"
	b.do("GET", path, nil).wantRedirect("/account?error=ACCOUNT_CHANGED")
	b.do("GET", path+"&account="+other.accountID(), nil).wantRedirect("/account?error=ACCOUNT_CHANGED")
	b.headers["Sec-Fetch-Site"] = "cross-site"
	b.do("GET", path+"&account="+me.Id.String(), nil).wantRedirect("/login?error=REAUTHENTICATION_REQUIRED")
	delete(b.headers, "Sec-Fetch-Site")
	makeSignInOld(t, me)
	b.do("GET", path+"&account="+me.Id.String(), nil).wantRedirect("/login?error=REAUTHENTICATION_REQUIRED")
}

// Parallel requests meet on the unique indexes.
func TestOAuthParallelRegistration(t *testing.T) {
	t.Parallel()
	a := newApp(t)
	email := newEmail()
	same := newProfile(email, true)
	const count = 8
	requests := make([]*http.Request, count)
	browsers := make([]*browser, count)
	for i := range requests {
		browsers[i] = a.newBrowser()
		state := browsers[i].startOAuth("google", "signin")
		requests[i] = browsers[i].request("GET", "/oauth/google/callback?"+url.Values{
			"state": {state}, "code": {a.google.agree(same)},
		}.Encode(), nil)
	}
	locations := make([]string, count)
	var group sync.WaitGroup
	for i, request := range requests {
		group.Go(func() { locations[i] = browsers[i].send(request).Header().Get("Location") })
	}
	group.Wait()
	for _, location := range locations {
		if location != "/account" {
			t.Errorf("redirects %v", locations)
			break
		}
	}
	if users := queryValue[int](t, "SELECT count(*) FROM users WHERE email = $1", email); users != 1 {
		t.Errorf("%d accounts", users)
	}
}
