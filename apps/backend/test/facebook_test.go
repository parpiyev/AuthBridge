//go:build integration

package test

import (
	"crypto"
	"crypto/rand"
	"crypto/rsa"
	"crypto/sha256"
	"encoding/base64"
	"encoding/json"
	"math/big"
	"net/http"
	"net/http/httptest"
	"net/url"
	"sync"
	"testing"
	"time"

	"authbridge/backend/internal/entrypoints"
	"authbridge/backend/internal/infrastructure/config"
	"authbridge/backend/internal/infrastructure/oauth"
)

const facebookAppID = "app"

// facebookServer answers the real client of the API the way Facebook does, with mistakes when asked.
type facebookServer struct {
	*httptest.Server
	key             *rsa.PrivateKey
	ignoresVerifier bool
	// changeClaims spoils the ID token.
	changeClaims func(claims map[string]any)
	// signingKey is another key than the published one.
	signingKey  *rsa.PrivateKey
	hasNoTokens bool

	mu    sync.Mutex
	codes map[string]facebookGrant
}

type facebookGrant struct{ challenge, nonce, personID string }

func newFacebookServer(t *testing.T) *facebookServer {
	t.Helper()
	key, err := rsa.GenerateKey(rand.Reader, 2048)
	if err != nil {
		t.Fatal(err)
	}
	f := &facebookServer{key: key, signingKey: key, codes: map[string]facebookGrant{}}
	mux := http.NewServeMux()
	answer := func(w http.ResponseWriter, status int, body any) {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(status)
		if err := json.NewEncoder(w).Encode(body); err != nil {
			t.Error(err)
		}
	}
	mux.HandleFunc("GET /.well-known/oauth/openid/jwks/", func(w http.ResponseWriter, _ *http.Request) {
		answer(w, http.StatusOK, map[string]any{"keys": []map[string]string{{
			"kty": "RSA", "alg": "RS256", "use": "sig", "kid": "key",
			"n": encodeSegment(key.N.Bytes()), "e": encodeSegment(big.NewInt(int64(key.E)).Bytes()),
		}}})
	})
	mux.HandleFunc("POST /oauth/access_token", func(w http.ResponseWriter, r *http.Request) {
		code := r.PostFormValue("code")
		f.mu.Lock()
		grant, ok := f.codes[code]
		delete(f.codes, code)
		f.mu.Unlock()
		challenge := sha256.Sum256([]byte(r.PostFormValue("code_verifier")))
		isSameAttempt := f.ignoresVerifier || encodeSegment(challenge[:]) == grant.challenge
		if !ok || !isSameAttempt || r.PostFormValue("client_secret") != "secret" {
			answer(w, http.StatusBadRequest, map[string]any{"error": map[string]string{"message": "invalid code"}})
			return
		}
		tokens := map[string]any{"access_token": grant.personID, "token_type": "bearer", "expires_in": 3600}
		if !f.hasNoTokens {
			tokens["id_token"] = f.newIDToken(t, grant)
		}
		answer(w, http.StatusOK, tokens)
	})
	mux.HandleFunc("GET /me", func(w http.ResponseWriter, r *http.Request) {
		answer(w, http.StatusOK, map[string]string{"id": r.Header.Get("Authorization")[len("Bearer "):], "name": "Vali"})
	})
	f.Server = httptest.NewServer(mux)
	t.Cleanup(f.Close)
	return f
}

func encodeSegment(content []byte) string { return base64.RawURLEncoding.EncodeToString(content) }

func (f *facebookServer) newIDToken(t *testing.T, grant facebookGrant) string {
	claims := map[string]any{
		"iss": f.URL, "aud": facebookAppID, "sub": grant.personID, "nonce": grant.nonce,
		"iat": time.Now().Unix(), "exp": time.Now().Add(time.Hour).Unix(),
	}
	if f.changeClaims != nil {
		f.changeClaims(claims)
	}
	payload, err := json.Marshal(claims)
	if err != nil {
		t.Error(err)
	}
	signed := encodeSegment([]byte(`{"alg":"RS256","kid":"key"}`)) + "." + encodeSegment(payload)
	digest := sha256.Sum256([]byte(signed))
	signature, err := rsa.SignPKCS1v15(rand.Reader, f.signingKey, crypto.SHA256, digest[:])
	if err != nil {
		t.Error(err)
	}
	return signed + "." + encodeSegment(signature)
}

// newApp talks to the server with the real client.
func (f *facebookServer) newApp(t *testing.T, usesOIDC bool) *app {
	t.Helper()
	return newApp(t, func(deps *entrypoints.Dependencies) {
		deps.Providers["facebook"] = oauth.NewFacebook(config.Facebook{
			AppID: facebookAppID, AppSecret: "secret", UsesOIDC: usesOIDC,
			DialogURL: "https://provider.test/dialog", GraphURL: f.URL,
		}, publicURL+"/api/v1/oauth/facebook/callback")
	})
}

// agree is what happens on the page of Facebook: it returns the code and the state for the callback.
func (f *facebookServer) agree(t *testing.T, b *browser, personID string) (code, state string) {
	t.Helper()
	location, err := url.Parse(b.do("GET", "/oauth/facebook/authorization", nil).want(http.StatusSeeOther).Header().Get("Location"))
	if err != nil {
		t.Fatal(err)
	}
	query := location.Query()
	code = rand.Text()
	f.mu.Lock()
	defer f.mu.Unlock()
	f.codes[code] = facebookGrant{challenge: query.Get("code_challenge"), nonce: query.Get("nonce"), personID: personID}
	return code, query.Get("state")
}

// H1: a stolen code of somebody else must not open their account in another browser.
func TestFacebookStolenCode(t *testing.T) {
	t.Parallel()
	for name, test := range map[string]struct {
		ignoresVerifier, usesOIDC bool
		want                      string
	}{
		"facebook checks the verifier":  {false, true, "/login?error=OAUTH_FAILED"},
		"facebook ignores the verifier": {true, true, "/login?error=OAUTH_FAILED"},
		// Shows that the attack below is the real one, and what FACEBOOK_OIDC=false costs.
		"switched off": {true, false, "/account"},
	} {
		f := newFacebookServer(t)
		f.ignoresVerifier = test.ignoresVerifier
		a := f.newApp(t, test.usesOIDC)
		personID := rand.Text()
		victim := a.newBrowser()
		code, state := f.agree(t, victim, personID)
		victim.finishOAuth("facebook", state, code).wantRedirect("/account")

		stolenCode, _ := f.agree(t, victim, personID)
		attacker := a.newBrowser()
		_, attackerState := f.agree(t, attacker, rand.Text())
		answer := attacker.finishOAuth("facebook", attackerState, stolenCode)
		if got := answer.Header().Get("Location"); got != test.want {
			t.Errorf("%s: redirect to %s", name, got)
		}
		if _, isSignedIn := attacker.cookies["session"]; isSignedIn == test.usesOIDC {
			t.Errorf("%s: signed in: %v", name, isSignedIn)
		}
	}
}

func TestFacebookIDToken(t *testing.T) {
	t.Parallel()
	otherKey, err := rsa.GenerateKey(rand.Reader, 2048)
	if err != nil {
		t.Fatal(err)
	}
	change := func(name string, value any) func(*facebookServer) {
		return func(f *facebookServer) { f.changeClaims = func(claims map[string]any) { claims[name] = value } }
	}
	for name, spoil := range map[string]func(*facebookServer){
		"missing":        func(f *facebookServer) { f.hasNoTokens = true },
		"another key":    func(f *facebookServer) { f.signingKey = otherKey },
		"another app":    change("aud", "other"),
		"another issuer": change("iss", "https://www.facebook.com"),
		"expired":        change("exp", time.Now().Add(-time.Hour).Unix()),
		"no nonce":       change("nonce", ""),
		"another person": change("sub", "other"),
	} {
		f := newFacebookServer(t)
		spoil(f)
		b := f.newApp(t, true).newBrowser()
		code, state := f.agree(t, b, rand.Text())
		if got := b.finishOAuth("facebook", state, code).Header().Get("Location"); got != "/login?error=OAUTH_FAILED" {
			t.Errorf("%s: redirect to %s", name, got)
		}
	}
}
