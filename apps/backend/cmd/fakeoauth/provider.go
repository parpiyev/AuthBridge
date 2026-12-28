package main

import (
	"crypto"
	"crypto/hmac"
	"crypto/rand"
	"crypto/rsa"
	"crypto/sha256"
	"encoding/base64"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"html/template"
	"log/slog"
	"math/big"
	"net/http"
	"net/url"
	"slices"
	"strings"
	"sync"
	"time"
)

const (
	providerGoogle   = "google"
	providerFacebook = "facebook"
	providerTelegram = "telegram"

	keyID           = "fake-key"
	keyBits         = 2048
	idTokenLifetime = time.Hour

	scopeOpenID = "openid"
)

// grant is what a person agreed to on the form.
type grant struct {
	provider, clientID, redirectURI, codeChallenge, nonce string
	hasIDToken                                            bool

	accountID, name, email, phone string
	isEmailVerified               bool
}

type accessToken struct {
	grant        grant
	clientSecret string
}

type fakeProvider struct {
	baseURL string
	key     *rsa.PrivateKey

	mu     sync.Mutex
	grants map[string]grant       // By authorization code.
	tokens map[string]accessToken // Facebook access tokens.
}

func newHandler(baseURL string) (http.Handler, error) {
	key, err := rsa.GenerateKey(rand.Reader, keyBits)
	if err != nil {
		return nil, fmt.Errorf("generate signing key: %w", err)
	}
	fake := &fakeProvider{baseURL: baseURL, key: key, grants: map[string]grant{}, tokens: map[string]accessToken{}}

	mux := http.NewServeMux()
	mux.HandleFunc("GET /google/.well-known/openid-configuration", fake.discovery(providerGoogle))
	mux.HandleFunc("GET /google/jwks", fake.jwks())
	mux.HandleFunc("GET /google/authorize", fake.showForm(providerGoogle))
	mux.HandleFunc("POST /google/authorize", fake.decide(providerGoogle))
	mux.HandleFunc("POST /google/token", fake.googleToken)
	mux.HandleFunc("GET /facebook/.well-known/oauth/openid/jwks/", fake.jwks())
	mux.HandleFunc("GET /facebook/dialog/oauth", fake.showForm(providerFacebook))
	mux.HandleFunc("POST /facebook/dialog/oauth", fake.decide(providerFacebook))
	mux.HandleFunc("POST /facebook/oauth/access_token", fake.facebookToken)
	mux.HandleFunc("GET /facebook/me", fake.facebookMe)
	mux.HandleFunc("GET /telegram/.well-known/openid-configuration", fake.discovery(providerTelegram))
	mux.HandleFunc("GET /telegram/jwks", fake.jwks(secp256k1Key))
	mux.HandleFunc("GET /telegram/authorize", fake.showForm(providerTelegram))
	mux.HandleFunc("POST /telegram/authorize", fake.decide(providerTelegram))
	mux.HandleFunc("POST /telegram/token", fake.telegramToken)
	return mux, nil
}

func (f *fakeProvider) discovery(provider string) http.HandlerFunc {
	return func(w http.ResponseWriter, _ *http.Request) {
		issuer := f.baseURL + "/" + provider
		writeJSON(w, http.StatusOK, map[string]any{
			"issuer":                                issuer,
			"authorization_endpoint":                issuer + "/authorize",
			"token_endpoint":                        issuer + "/token",
			"jwks_uri":                              issuer + "/jwks",
			"response_types_supported":              []string{"code"},
			"subject_types_supported":               []string{"public"},
			"id_token_signing_alg_values_supported": []string{"RS256"},
			"code_challenge_methods_supported":      []string{"S256"},
		})
	}
}

// secp256k1Key is published by the real Telegram next to the key it signs with. Many libraries refuse it.
var secp256k1Key = map[string]string{
	"kty": "EC", "alg": "ES256K", "use": "sig", "kid": "fake-es256k", "crv": "secp256k1",
	"x": "vsk5i5YJu8H_VPL7DWTgVGXBPrqgkyNmYvfgOrVut38", "y": "Mrg56tBhVeorHPXK1LbTX2jP7rEqOHIatM96HFzVMIU",
}

func (f *fakeProvider) jwks(otherKeys ...map[string]string) http.HandlerFunc {
	encode := base64.RawURLEncoding.EncodeToString
	keys := append([]map[string]string{{
		"kty": "RSA", "alg": "RS256", "use": "sig", "kid": keyID,
		"n": encode(f.key.N.Bytes()),
		"e": encode(big.NewInt(int64(f.key.E)).Bytes()),
	}}, otherKeys...)
	return func(w http.ResponseWriter, _ *http.Request) {
		writeJSON(w, http.StatusOK, map[string]any{"keys": keys})
	}
}

var form = template.Must(template.New("form").Parse(`<!DOCTYPE html>
<html lang="en">
<head>
<meta charset="utf-8">
<meta name="viewport" content="width=device-width">
<title>Fake {{.Provider}}</title>
<style>
body { max-width: 24rem; margin: 2rem auto; padding: 0 1rem; font: 16px/1.5 system-ui, sans-serif; }
label { display: block; margin-top: 1rem; }
input:not([type=checkbox]) { box-sizing: border-box; width: 100%; padding: .5rem; font: inherit; }
button { margin: 1.5rem .5rem 0 0; padding: .6rem 1.2rem; font: inherit; }
</style>
</head>
<body>
<h1>Fake {{.Provider}}</h1>
<p>Development only. The same account ID is the same person.</p>
<form method="post">
{{range $name, $values := .Parameters}}{{range $values}}<input type="hidden" name="{{$name}}" value="{{.}}">
{{end}}{{end -}}
<label>Account ID <input name="account_id" value="1001" required></label>
<label>Name <input name="name" value="Ali Valiyev"></label>
{{if .HasPhone}}<label>Phone (may be empty) <input name="phone" value="998901234567"></label>
{{else}}<label>Email (may be empty) <input name="email" value="ali@example.com"></label>{{end}}
{{if .HasVerification}}<label><input type="checkbox" name="email_verified" value="true" checked> Email is verified</label>{{end}}
<button name="decision" value="continue">Continue</button>
<button name="decision" value="deny" formnovalidate>Deny</button>
</form>
</body>
</html>
`))

func (f *fakeProvider) showForm(provider string) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		parameters := r.URL.Query()
		if err := checkAuthorization(provider, parameters); err != nil {
			http.Error(w, err.Error(), http.StatusBadRequest)
			return
		}
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		err := form.Execute(w, map[string]any{
			"Provider": provider, "Parameters": parameters, "HasVerification": provider == providerGoogle,
			"HasPhone": provider == providerTelegram,
		})
		if err != nil {
			slog.Warn("write form", "error", err)
		}
	}
}

func checkAuthorization(provider string, parameters url.Values) error {
	redirectURI, err := url.Parse(parameters.Get("redirect_uri"))
	if err != nil || redirectURI.Hostname() != "localhost" && redirectURI.Hostname() != "127.0.0.1" {
		return fmt.Errorf("redirect_uri must be on localhost")
	}
	if parameters.Get("client_id") == "" || parameters.Get("state") == "" || parameters.Get("response_type") != "code" {
		return fmt.Errorf("client_id, state and response_type=code are required")
	}
	if hasIDToken(provider, parameters) && (parameters.Get("code_challenge") == "" ||
		parameters.Get("code_challenge_method") != "S256" || parameters.Get("nonce") == "") {
		return fmt.Errorf("code_challenge with S256 and nonce are required")
	}
	return nil
}

// hasIDToken is false only for Facebook with FACEBOOK_OIDC=false.
func hasIDToken(provider string, parameters url.Values) bool {
	return provider != providerFacebook || slices.Contains(strings.Split(parameters.Get("scope"), ","), scopeOpenID)
}

func (f *fakeProvider) decide(provider string) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if err := r.ParseForm(); err != nil {
			http.Error(w, "invalid form", http.StatusBadRequest)
			return
		}
		if err := checkAuthorization(provider, r.PostForm); err != nil {
			http.Error(w, err.Error(), http.StatusBadRequest)
			return
		}
		answer := url.Values{"state": {r.PostForm.Get("state")}}
		if r.PostForm.Get("decision") == "continue" {
			code := rand.Text()
			f.mu.Lock()
			f.grants[code] = grant{
				provider:        provider,
				clientID:        r.PostForm.Get("client_id"),
				redirectURI:     r.PostForm.Get("redirect_uri"),
				codeChallenge:   r.PostForm.Get("code_challenge"),
				nonce:           r.PostForm.Get("nonce"),
				hasIDToken:      hasIDToken(provider, r.PostForm),
				accountID:       r.PostForm.Get("account_id"),
				name:            r.PostForm.Get("name"),
				email:           r.PostForm.Get("email"),
				phone:           r.PostForm.Get("phone"),
				isEmailVerified: r.PostForm.Get("email_verified") == "true",
			}
			f.mu.Unlock()
			answer.Set("code", code)
		} else {
			answer.Set("error", "access_denied")
		}
		http.Redirect(w, r, r.PostForm.Get("redirect_uri")+"?"+answer.Encode(), http.StatusFound)
	}
}

// takeGrant accepts each code once, and only from the client and the attempt it was given to.
func (f *fakeProvider) takeGrant(r *http.Request, provider string) (grant, bool) {
	code := r.PostFormValue("code")
	clientID, clientSecret, isInHeader := r.BasicAuth()
	if !isInHeader {
		clientID, clientSecret = r.PostFormValue("client_id"), r.PostFormValue("client_secret")
	}
	f.mu.Lock()
	defer f.mu.Unlock()
	agreed, ok := f.grants[code]
	delete(f.grants, code)
	challenge := sha256.Sum256([]byte(r.PostFormValue("code_verifier")))
	isSameAttempt := !agreed.hasIDToken || base64.RawURLEncoding.EncodeToString(challenge[:]) == agreed.codeChallenge
	return agreed, ok && isSameAttempt && agreed.provider == provider &&
		agreed.clientID == clientID &&
		agreed.redirectURI == r.PostFormValue("redirect_uri") &&
		clientSecret != ""
}

func (f *fakeProvider) googleToken(w http.ResponseWriter, r *http.Request) {
	agreed, ok := f.takeGrant(r, providerGoogle)
	if !ok {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "invalid_grant"})
		return
	}
	claims := f.newClaims(agreed)
	if agreed.email != "" {
		claims["email"] = agreed.email
		claims["email_verified"] = agreed.isEmailVerified
	}
	f.writeIDToken(w, claims)
}

func (f *fakeProvider) telegramToken(w http.ResponseWriter, r *http.Request) {
	agreed, ok := f.takeGrant(r, providerTelegram)
	if !ok {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "invalid_grant"})
		return
	}
	claims := f.newClaims(agreed)
	claims["preferred_username"] = "fake_username"
	if agreed.phone != "" {
		claims["phone_number"] = agreed.phone
		claims["phone_number_verified"] = true
	}
	f.writeIDToken(w, claims)
}

func (f *fakeProvider) writeIDToken(w http.ResponseWriter, claims map[string]any) {
	idToken, err := f.sign(claims)
	if err != nil {
		slog.Error("sign id token", "error", err)
		http.Error(w, "cannot sign id token", http.StatusInternalServerError)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{
		"access_token": rand.Text(), "token_type": "Bearer", "expires_in": int(idTokenLifetime.Seconds()), "id_token": idToken,
	})
}

func (f *fakeProvider) newClaims(agreed grant) map[string]any {
	now := time.Now()
	return map[string]any{
		"iss":   f.baseURL + "/" + agreed.provider,
		"aud":   agreed.clientID,
		"sub":   agreed.accountID,
		"iat":   now.Unix(),
		"exp":   now.Add(idTokenLifetime).Unix(),
		"nonce": agreed.nonce,
		"name":  agreed.name,
	}
}

func (f *fakeProvider) sign(claims map[string]any) (string, error) {
	header, err := json.Marshal(map[string]string{"alg": "RS256", "typ": "JWT", "kid": keyID})
	if err != nil {
		return "", err
	}
	payload, err := json.Marshal(claims)
	if err != nil {
		return "", err
	}
	encode := base64.RawURLEncoding.EncodeToString
	signed := encode(header) + "." + encode(payload)
	digest := sha256.Sum256([]byte(signed))
	signature, err := rsa.SignPKCS1v15(rand.Reader, f.key, crypto.SHA256, digest[:])
	if err != nil {
		return "", err
	}
	return signed + "." + encode(signature), nil
}

func (f *fakeProvider) facebookToken(w http.ResponseWriter, r *http.Request) {
	agreed, ok := f.takeGrant(r, providerFacebook)
	if !ok {
		writeFacebookError(w, "This authorization code has been used or is invalid.")
		return
	}
	token := rand.Text()
	f.mu.Lock()
	f.tokens[token] = accessToken{grant: agreed, clientSecret: r.PostFormValue("client_secret")}
	f.mu.Unlock()
	answer := map[string]any{"access_token": token, "token_type": "bearer", "expires_in": int(idTokenLifetime.Seconds())}
	if agreed.hasIDToken {
		idToken, err := f.sign(f.newClaims(agreed))
		if err != nil {
			slog.Error("sign id token", "error", err)
			http.Error(w, "cannot sign id token", http.StatusInternalServerError)
			return
		}
		answer["id_token"] = idToken
	}
	writeJSON(w, http.StatusOK, answer)
}

func (f *fakeProvider) facebookMe(w http.ResponseWriter, r *http.Request) {
	token, _ := strings.CutPrefix(r.Header.Get("Authorization"), "Bearer ")
	f.mu.Lock()
	access, ok := f.tokens[token]
	f.mu.Unlock()
	proof := hmac.New(sha256.New, []byte(access.clientSecret))
	proof.Write([]byte(token))
	if !ok || r.URL.Query().Get("appsecret_proof") != hex.EncodeToString(proof.Sum(nil)) {
		writeFacebookError(w, "Invalid OAuth access token or appsecret_proof.")
		return
	}
	person := map[string]string{"id": access.grant.accountID, "name": access.grant.name}
	if access.grant.email != "" {
		person["email"] = access.grant.email
	}
	writeJSON(w, http.StatusOK, person)
}

func writeFacebookError(w http.ResponseWriter, message string) {
	writeJSON(w, http.StatusBadRequest, map[string]any{
		"error": map[string]any{"message": message, "type": "OAuthException", "code": 100},
	})
}

func writeJSON(w http.ResponseWriter, status int, body any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	if err := json.NewEncoder(w).Encode(body); err != nil {
		slog.Warn("write response", "error", err)
	}
}
