//go:build integration

package test

import (
	"crypto"
	"crypto/ecdsa"
	"crypto/elliptic"
	"crypto/rand"
	"crypto/rsa"
	"crypto/sha256"
	"encoding/json"
	"fmt"
	"math/big"
	"net/http"
	"net/http/httptest"
	"net/url"
	"sync"
	"testing"
	"time"

	"authbridge/backend/internal/entrypoints"
	"authbridge/backend/internal/entrypoints/client/api"
	"authbridge/backend/internal/infrastructure/config"
	"authbridge/backend/internal/infrastructure/oauth"
)

// newPhone is written the way Telegram does it, without a plus.
func newPhone() string { return fmt.Sprintf("%s%05d", phonePrefix, counter.Add(1)) }

func newTelegramProfile(phone string) oauth.Profile {
	return oauth.Profile{ProviderUserID: fmt.Sprintf("telegram-%d", counter.Add(1)), Name: "Vali Aliyev", Phone: phone}
}

func wantPhone(t *testing.T, me api.Me, phone string) {
	t.Helper()
	for _, identity := range me.Identities {
		isTelegram := identity.Provider == api.Telegram
		if isTelegram != (identity.Phone != nil) || isTelegram && (*identity.Phone != "+"+phone || identity.Email != nil) {
			t.Errorf("identity %+v, want the phone +%s", identity, phone)
		}
	}
}

func TestTelegramSignIn(t *testing.T) {
	t.Parallel()
	a := newApp(t)
	b := a.newBrowser()
	profile := newTelegramProfile(newPhone())
	b.oauth("telegram", "signin", profile).wantRedirect("/account")
	me := b.me()
	if me.FullName != profile.Name || me.Email != nil || me.IsEmailVerified || me.HasPassword || len(me.Identities) != 1 {
		t.Errorf("account %+v", me)
	}
	wantPhone(t, me, profile.Phone)

	signInAgain := func(phone, stored string) {
		t.Helper()
		again := a.newBrowser()
		returning := profile
		returning.Phone = phone
		again.oauth("telegram", "signin", returning).wantRedirect("/account")
		current := again.me()
		if current.Id != me.Id {
			t.Errorf("another account: %+v", current)
		}
		wantPhone(t, current, stored)
	}
	changed := newPhone()
	signInAgain(profile.Phone, profile.Phone)
	signInAgain(changed, changed)
	signInAgain("", changed)
	signInAgain("not a number", changed)

	// The number is not a way to find an account: it may have gone to another person.
	other := a.newBrowser()
	other.oauth("telegram", "signin", newTelegramProfile(changed)).wantRedirect("/account")
	if other.me().Id == me.Id {
		t.Error("accounts matched by the phone number")
	}
	wantPhone(t, other.me(), changed)

	nameless := newTelegramProfile(newPhone())
	nameless.Name = ""
	other.oauth("telegram", "signin", nameless).wantRedirect("/account")
	if name := other.me().FullName; name != "User" {
		t.Errorf("name %q", name)
	}
}

func TestTelegramWithoutPhone(t *testing.T) {
	t.Parallel()
	a := newApp(t)
	wantNothing := func(profile oauth.Profile) {
		t.Helper()
		if count := queryValue[int](t, "SELECT count(*) FROM identities WHERE provider_user_id = $1", profile.ProviderUserID); count != 0 {
			t.Error("the identity was written")
		}
	}
	for _, phone := range []string{"", "12345", "+998 90 123"} {
		profile := newTelegramProfile(phone)
		profile.Name = "Without phone " + profile.ProviderUserID
		b := a.newBrowser()
		b.oauth("telegram", "signin", profile).wantRedirect("/login?error=PHONE_REQUIRED")
		b.do("GET", "/me", nil).wantError(http.StatusUnauthorized, api.UNAUTHENTICATED)
		wantNothing(profile)
		if count := queryValue[int](t, "SELECT count(*) FROM users WHERE full_name = $1", profile.Name); count != 0 {
			t.Error("the account was written")
		}

		b.signUp(newEmail())
		b.oauth("telegram", "link", profile).wantRedirect("/account?error=PHONE_REQUIRED")
		wantNothing(profile)
		if me := b.me(); len(me.Identities) != 0 {
			t.Errorf("account %+v", me)
		}
		// The next time the person agrees.
		profile.Phone = newPhone()
		b.oauth("telegram", "link", profile).wantRedirect("/account?linked=telegram")
		wantPhone(t, b.me(), profile.Phone)
	}
}

func TestTelegramLink(t *testing.T) {
	t.Parallel()
	a := newApp(t)
	b := a.newBrowser()
	me := b.signUp(newEmail())
	profile := newTelegramProfile(newPhone())
	b.oauth("google", "link", newProfile(newEmail(), true)).wantRedirect("/account?linked=google")
	b.oauth("telegram", "link", profile).wantRedirect("/account?linked=telegram")
	linked := b.me()
	if linked.Id != me.Id || len(linked.Identities) != 2 {
		t.Errorf("account %+v", linked)
	}
	wantPhone(t, linked, profile.Phone)

	// Connecting the same one again: the number is taken over when there is one.
	stored := profile.Phone
	for _, phone := range []string{"", newPhone()} {
		profile.Phone = phone
		if phone != "" {
			stored = phone
		}
		b.oauth("telegram", "link", profile).wantRedirect("/account?linked=telegram")
		wantPhone(t, b.me(), stored)
	}
	b.oauth("telegram", "link", newTelegramProfile(newPhone())).wantRedirect("/account?error=OAUTH_FAILED")

	other := a.newBrowser()
	other.signUp(newEmail())
	for _, phone := range []string{"", newPhone()} {
		profile.Phone = phone
		other.oauth("telegram", "link", profile).wantRedirect("/account?error=IDENTITY_IN_USE")
	}
	wantPhone(t, b.me(), stored)

	b.do("DELETE", "/me/identities/telegram", nil).want(http.StatusNoContent)
	if count := queryValue[int](t, "SELECT count(*) FROM identities WHERE phone = $1", "+"+stored); count != 0 {
		t.Error("the phone number stayed")
	}
}

func TestTelegramReauthenticate(t *testing.T) {
	t.Parallel()
	a := newApp(t)
	b := a.newBrowser()
	profile := newTelegramProfile(newPhone())
	b.oauth("telegram", "signin", profile).wantRedirect("/account")
	me := b.me()
	b.do("DELETE", "/me/identities/telegram", nil).wantError(http.StatusConflict, api.LASTSIGNINMETHOD)
	makeSignInOld(t, me)
	b.do("DELETE", "/me", nil).wantError(http.StatusForbidden, api.REAUTHENTICATIONREQUIRED)
	for _, phone := range []string{"", newPhone()} {
		b.oauth("telegram", "reauthenticate", newTelegramProfile(phone)).wantRedirect("/login?error=IDENTITY_NOT_LINKED")
	}

	stored := profile.Phone
	profile.Phone = ""
	b.oauth("telegram", "reauthenticate", profile).wantRedirect("/account")
	wantPhone(t, b.me(), stored)
	profile.Phone = newPhone()
	b.oauth("telegram", "reauthenticate", profile).wantRedirect("/account")
	wantPhone(t, b.me(), profile.Phone)

	b.do("DELETE", "/me", nil).want(http.StatusNoContent)
	if count := queryValue[int](t, "SELECT count(*) FROM identities WHERE user_id = $1 OR phone = $2", me.Id, "+"+profile.Phone); count != 0 {
		t.Error("the identity stayed")
	}
	b.oauth("telegram", "signin", profile).wantRedirect("/account")
	if b.me().Id == me.Id {
		t.Error("the deleted account came back")
	}
}

func TestTelegramConfirmLink(t *testing.T) {
	t.Parallel()
	a := newApp(t)
	email := newEmail()
	owner := a.newBrowser()
	me := owner.signUp(email)
	telegram := newTelegramProfile(newPhone())
	owner.oauth("telegram", "link", telegram).wantRedirect("/account?linked=telegram")

	b := a.newBrowser()
	b.oauth("google", "signin", newProfile(email, true)).wantRedirect("/link")
	for _, phone := range []string{"", newPhone()} {
		b.oauth("telegram", "confirm-link", newTelegramProfile(phone)).wantRedirect("/link?error=IDENTITY_NOT_LINKED")
	}
	stored := telegram.Phone
	telegram.Phone = ""
	b.oauth("telegram", "confirm-link", telegram).wantRedirect("/account?linked=google")
	confirmed := b.me()
	if confirmed.Id != me.Id || len(confirmed.Identities) != 2 {
		t.Errorf("account %+v", confirmed)
	}
	wantPhone(t, confirmed, stored)
}

func TestTelegramUnavailable(t *testing.T) {
	t.Parallel()
	b := newApp(t, func(deps *entrypoints.Dependencies) { delete(deps.Providers, "telegram") }).newBrowser()
	b.do("GET", "/oauth/telegram/authorization", nil).wantRedirect("/login?error=PROVIDER_UNAVAILABLE")
}

const telegramBotID = "123456789"

// telegramServer answers the real client of the API the way Telegram does, with mistakes when asked.
type telegramServer struct {
	*httptest.Server
	rsaKey       *rsa.PrivateKey
	ecKey        *ecdsa.PrivateKey
	signsWithEC  bool
	hasNoToken   bool
	signingKey   *rsa.PrivateKey
	changeClaims func(claims map[string]any)

	mu    sync.Mutex
	codes map[string]telegramGrant
}

type telegramGrant struct {
	challenge, nonce string
	profile          oauth.Profile
}

func newTelegramServer(t *testing.T) *telegramServer {
	t.Helper()
	rsaKey, err := rsa.GenerateKey(rand.Reader, 2048)
	if err != nil {
		t.Fatal(err)
	}
	ecKey, err := ecdsa.GenerateKey(elliptic.P256(), rand.Reader)
	if err != nil {
		t.Fatal(err)
	}
	point, err := ecKey.PublicKey.Bytes() // 0x04, X and Y of 32 bytes each.
	if err != nil {
		t.Fatal(err)
	}
	s := &telegramServer{rsaKey: rsaKey, signingKey: rsaKey, ecKey: ecKey, codes: map[string]telegramGrant{}}
	answer := func(w http.ResponseWriter, status int, body any) {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(status)
		if err := json.NewEncoder(w).Encode(body); err != nil {
			t.Error(err)
		}
	}
	mux := http.NewServeMux()
	mux.HandleFunc("GET /.well-known/openid-configuration", func(w http.ResponseWriter, _ *http.Request) {
		answer(w, http.StatusOK, map[string]any{
			"issuer": s.URL, "authorization_endpoint": "https://provider.test/auth", "token_endpoint": s.URL + "/token",
			"jwks_uri":                              s.URL + "/.well-known/jwks.json",
			"id_token_signing_alg_values_supported": []string{"RS256", "ES256", "EdDSA", "ES256K"},
		})
	})
	mux.HandleFunc("GET /.well-known/jwks.json", func(w http.ResponseWriter, _ *http.Request) {
		answer(w, http.StatusOK, map[string]any{"keys": []map[string]any{
			{
				"kty": "RSA", "alg": "RS256", "kid": "rsa", "key_ops": []string{"verify"},
				"n": encodeSegment(rsaKey.N.Bytes()), "e": encodeSegment(big.NewInt(int64(rsaKey.E)).Bytes()),
			},
			{"kty": "EC", "alg": "ES256", "kid": "ec", "crv": "P-256", "x": encodeSegment(point[1:33]), "y": encodeSegment(point[33:])},
			// The real key set has a curve that go-oidc does not know.
			{"kty": "EC", "alg": "ES256K", "kid": "k", "crv": "secp256k1", "x": encodeSegment(point[1:33]), "y": encodeSegment(point[33:])},
		}})
	})
	mux.HandleFunc("POST /token", func(w http.ResponseWriter, r *http.Request) {
		code := r.PostFormValue("code")
		s.mu.Lock()
		grant, ok := s.codes[code]
		delete(s.codes, code)
		s.mu.Unlock()
		challenge := sha256.Sum256([]byte(r.PostFormValue("code_verifier")))
		id, secret, _ := r.BasicAuth()
		if !ok || encodeSegment(challenge[:]) != grant.challenge || id != telegramBotID || secret != "secret" ||
			r.PostFormValue("client_id") != telegramBotID {
			answer(w, http.StatusBadRequest, map[string]string{"error": "invalid_grant"})
			return
		}
		tokens := map[string]any{"access_token": "access", "token_type": "Bearer", "expires_in": 3600}
		if !s.hasNoToken {
			tokens["id_token"] = s.newIDToken(t, grant)
		}
		answer(w, http.StatusOK, tokens)
	})
	s.Server = httptest.NewServer(mux)
	t.Cleanup(s.Close)
	return s
}

func (s *telegramServer) newIDToken(t *testing.T, grant telegramGrant) string {
	claims := map[string]any{
		"iss": s.URL, "aud": telegramBotID, "sub": grant.profile.ProviderUserID, "id": 987654321,
		"iat": time.Now().Unix(), "exp": time.Now().Add(time.Hour).Unix(),
		"name": grant.profile.Name, "preferred_username": telegramUsername, "picture": "https://cdn.test/" + telegramUsername,
		"phone_number": grant.profile.Phone, "phone_number_verified": true, "nonce": grant.nonce,
	}
	if s.changeClaims != nil {
		s.changeClaims(claims)
	}
	payload, err := json.Marshal(claims)
	if err != nil {
		t.Error(err)
	}
	header := `{"alg":"RS256","kid":"rsa"}`
	if s.signsWithEC {
		header = `{"alg":"ES256","kid":"ec"}`
	}
	signed := encodeSegment([]byte(header)) + "." + encodeSegment(payload)
	digest := sha256.Sum256([]byte(signed))
	if s.signsWithEC {
		first, second, err := ecdsa.Sign(rand.Reader, s.ecKey, digest[:])
		if err != nil {
			t.Error(err)
		}
		signature := make([]byte, 64)
		first.FillBytes(signature[:32])
		second.FillBytes(signature[32:])
		return signed + "." + encodeSegment(signature)
	}
	signature, err := rsa.SignPKCS1v15(rand.Reader, s.signingKey, crypto.SHA256, digest[:])
	if err != nil {
		t.Error(err)
	}
	return signed + "." + encodeSegment(signature)
}

// newApp talks to the server with the real client.
func (s *telegramServer) newApp(t *testing.T) *app {
	t.Helper()
	return newApp(t, func(deps *entrypoints.Dependencies) {
		deps.Providers["telegram"] = oauth.NewTelegram(config.Telegram{
			ClientID: telegramBotID, ClientSecret: "secret", IssuerURL: s.URL,
		}, publicURL+"/api/v1/oauth/telegram/callback")
	})
}

// agree is what happens on the page of Telegram: it returns the code and the state for the callback.
func (s *telegramServer) agree(t *testing.T, b *browser, profile oauth.Profile) (code, state string) {
	t.Helper()
	location, err := url.Parse(b.do("GET", "/oauth/telegram/authorization", nil).want(http.StatusSeeOther).Header().Get("Location"))
	if err != nil {
		t.Fatal(err)
	}
	query := location.Query()
	if query.Get("scope") != "openid profile phone" || query.Get("code_challenge_method") != "S256" || query.Get("nonce") == "" {
		t.Errorf("authorization request %v", query)
	}
	code = rand.Text()
	s.mu.Lock()
	defer s.mu.Unlock()
	s.codes[code] = telegramGrant{challenge: query.Get("code_challenge"), nonce: query.Get("nonce"), profile: profile}
	return code, query.Get("state")
}

func TestTelegramStolenCode(t *testing.T) {
	t.Parallel()
	s := newTelegramServer(t)
	s.changeClaims = func(claims map[string]any) { delete(claims, "nonce") }
	a := s.newApp(t)
	profile := newTelegramProfile(newPhone())
	victim := a.newBrowser()
	code, state := s.agree(t, victim, profile)
	victim.finishOAuth("telegram", state, code).wantRedirect("/account")

	stolenCode, _ := s.agree(t, victim, profile)
	attacker := a.newBrowser()
	_, attackerState := s.agree(t, attacker, newTelegramProfile(newPhone()))
	attacker.finishOAuth("telegram", attackerState, stolenCode).wantRedirect("/login?error=OAUTH_FAILED")
	attacker.do("GET", "/me", nil).wantError(http.StatusUnauthorized, api.UNAUTHENTICATED)
}

func TestTelegramIDToken(t *testing.T) {
	t.Parallel()
	otherKey, err := rsa.GenerateKey(rand.Reader, 2048)
	if err != nil {
		t.Fatal(err)
	}
	change := func(name string, value any) func(*telegramServer) {
		return func(s *telegramServer) { s.changeClaims = func(claims map[string]any) { claims[name] = value } }
	}
	remove := func(name string) func(*telegramServer) {
		return func(s *telegramServer) { s.changeClaims = func(claims map[string]any) { delete(claims, name) } }
	}
	const failed = "/login?error=OAUTH_FAILED"
	for name, test := range map[string]struct {
		change func(*telegramServer)
		want   string
	}{
		"RS256":                {func(*telegramServer) {}, "/account"},
		"ES256":                {func(s *telegramServer) { s.signsWithEC = true }, "/account"},
		"without a nonce":      {remove("nonce"), "/account"},
		"phone maybe verified": {remove("phone_number_verified"), "/account"},
		"no token":             {func(s *telegramServer) { s.hasNoToken = true }, failed},
		"another key":          {func(s *telegramServer) { s.signingKey = otherKey }, failed},
		"another issuer":       {change("iss", "https://oauth.telegram.org"), failed},
		"another bot":          {change("aud", "987654321"), failed},
		"expired":              {change("exp", time.Now().Add(-time.Hour).Unix()), failed},
		"another nonce":        {change("nonce", "other"), failed},
		"unexpected phone":     {change("phone_number", 998), failed},
		"no phone":             {remove("phone_number"), "/login?error=PHONE_REQUIRED"},
		"phone not verified":   {change("phone_number_verified", false), "/login?error=PHONE_REQUIRED"},
	} {
		s := newTelegramServer(t)
		test.change(s)
		b := s.newApp(t).newBrowser()
		profile := newTelegramProfile(newPhone())
		code, state := s.agree(t, b, profile)
		if got := b.finishOAuth("telegram", state, code).Header().Get("Location"); got != test.want {
			t.Errorf("%s: redirect to %s", name, got)
		}
		if test.want == "/account" {
			me := b.me()
			wantPhone(t, me, profile.Phone)
			if me.FullName != profile.Name || len(me.Identities) != 1 {
				t.Errorf("%s: account %+v", name, me)
			}
		}
	}
}
