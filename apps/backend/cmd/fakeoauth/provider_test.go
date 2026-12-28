package main

import (
	"context"
	"errors"
	"io"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"testing"

	"authbridge/backend/internal/infrastructure/config"
	"authbridge/backend/internal/infrastructure/oauth"
)

const redirectURL = "http://localhost:5173/callback"

// The tests drive the real clients of the API against the stand-in, so both sides are checked.

type client interface {
	AuthorizationURL(ctx context.Context, attempt oauth.Attempt) (string, error)
	FetchProfile(ctx context.Context, code string, attempt oauth.Attempt) (oauth.Profile, error)
}

func startFake(t *testing.T) (google, facebook, facebookWithoutOIDC, telegram client) {
	t.Helper()
	server := httptest.NewUnstartedServer(nil)
	baseURL := "http://" + server.Listener.Addr().String()
	handler, err := newHandler(baseURL)
	if err != nil {
		t.Fatal(err)
	}
	server.Config.Handler = handler
	server.Start()
	t.Cleanup(server.Close)
	return oauth.NewGoogle(config.Google{ClientID: "id", ClientSecret: "secret", IssuerURL: baseURL + "/google"}, redirectURL),
		oauth.NewFacebook(newFacebookSettings(baseURL, true), redirectURL),
		oauth.NewFacebook(newFacebookSettings(baseURL, false), redirectURL),
		oauth.NewTelegram(config.Telegram{ClientID: "id", ClientSecret: "secret", IssuerURL: baseURL + "/telegram"}, redirectURL)
}

func newFacebookSettings(baseURL string, usesOIDC bool) config.Facebook {
	return config.Facebook{
		AppID: "id", AppSecret: "secret", UsesOIDC: usesOIDC,
		DialogURL: baseURL + "/facebook/dialog/oauth", GraphURL: baseURL + "/facebook",
	}
}

// authorize fills in the form and returns the query the browser brings back.
func authorize(t *testing.T, provider client, attempt oauth.Attempt, answers url.Values) url.Values {
	t.Helper()
	address, err := provider.AuthorizationURL(t.Context(), attempt)
	if err != nil {
		t.Fatal(err)
	}
	page, err := http.Get(address)
	if err != nil {
		t.Fatal(err)
	}
	defer page.Body.Close()
	html, _ := io.ReadAll(page.Body)
	if page.StatusCode != http.StatusOK || !strings.Contains(string(html), attempt.State) {
		t.Fatalf("form: status %d, %s", page.StatusCode, html)
	}

	parsed, _ := url.Parse(address)
	submitted := parsed.Query()
	for name, values := range answers {
		submitted[name] = values
	}
	browser := http.Client{CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }}
	response, err := browser.PostForm(address, submitted)
	if err != nil {
		t.Fatal(err)
	}
	defer response.Body.Close()
	location, err := response.Location()
	if err != nil {
		t.Fatal(err)
	}
	if !strings.HasPrefix(location.String(), redirectURL) || location.Query().Get("state") != attempt.State {
		t.Fatalf("redirect to %s", location)
	}
	return location.Query()
}

var agreed = url.Values{
	"decision": {"continue"}, "account_id": {"42"}, "name": {"Ali"}, "email": {"ali@example.com"}, "email_verified": {"true"},
}

func TestGoogle(t *testing.T) {
	google, _, _, _ := startFake(t)
	attempt := oauth.Attempt{State: "state", CodeVerifier: strings.Repeat("v", 43), Nonce: "nonce"}

	code := authorize(t, google, attempt, agreed).Get("code")
	profile, err := google.FetchProfile(t.Context(), code, attempt)
	want := oauth.Profile{ProviderUserID: "42", Name: "Ali", Email: "ali@example.com", IsEmailVerified: true}
	if err != nil || profile != want {
		t.Fatalf("got %+v, %v", profile, err)
	}
	if _, err := google.FetchProfile(t.Context(), code, attempt); err == nil {
		t.Error("code worked twice")
	}

	refusesOtherAttempts(t, google, attempt)
	if denied := authorize(t, google, attempt, url.Values{"decision": {"deny"}}); denied.Get("error") != "access_denied" {
		t.Errorf("deny returned %v", denied)
	}
}

// refusesOtherAttempts replays a code of one browser in another: either check alone has to stop it.
func refusesOtherAttempts(t *testing.T, provider client, attempt oauth.Attempt) {
	t.Helper()
	for name, other := range map[string]oauth.Attempt{
		"verifier": {State: "state", CodeVerifier: strings.Repeat("x", 43), Nonce: attempt.Nonce},
		"nonce":    {State: "state", CodeVerifier: attempt.CodeVerifier, Nonce: "other"},
		"no nonce": {State: "state", CodeVerifier: attempt.CodeVerifier},
	} {
		code := authorize(t, provider, attempt, agreed).Get("code")
		if _, err := provider.FetchProfile(t.Context(), code, other); err == nil {
			t.Errorf("accepted with another %s", name)
		}
	}
}

func TestGoogleUnavailable(t *testing.T) {
	server := httptest.NewServer(http.NotFoundHandler())
	server.Close()
	google := oauth.NewGoogle(config.Google{ClientID: "id", ClientSecret: "secret", IssuerURL: server.URL}, redirectURL)
	if _, err := google.AuthorizationURL(t.Context(), oauth.Attempt{}); !errors.Is(err, oauth.ErrUnavailable) {
		t.Errorf("got %v", err)
	}
}

func TestFacebook(t *testing.T) {
	_, facebook, withoutOIDC, _ := startFake(t)
	attempt := oauth.Attempt{State: "state", CodeVerifier: strings.Repeat("v", 43), Nonce: "nonce"}
	checkFacebook(t, facebook, attempt)
	refusesOtherAttempts(t, facebook, attempt)
	checkFacebook(t, withoutOIDC, attempt)

	address, err := withoutOIDC.AuthorizationURL(t.Context(), attempt)
	if err != nil || strings.Contains(address, "openid") || strings.Contains(address, "code_challenge") || strings.Contains(address, "nonce") {
		t.Errorf("switched off, but asks for %s, %v", address, err)
	}
}

func checkFacebook(t *testing.T, facebook client, attempt oauth.Attempt) {
	t.Helper()

	code := authorize(t, facebook, attempt, agreed).Get("code")
	profile, err := facebook.FetchProfile(t.Context(), code, attempt)
	want := oauth.Profile{ProviderUserID: "42", Name: "Ali", Email: "ali@example.com"}
	if err != nil || profile != want {
		t.Fatalf("got %+v, %v", profile, err)
	}

	withoutEmail := url.Values{"decision": {"continue"}, "account_id": {"43"}, "name": {"Vali"}, "email": {""}}
	code = authorize(t, facebook, attempt, withoutEmail).Get("code")
	if profile, err := facebook.FetchProfile(t.Context(), code, attempt); err != nil || profile.Email != "" {
		t.Errorf("got %+v, %v", profile, err)
	}
	if _, err := facebook.FetchProfile(t.Context(), "wrong", attempt); err == nil {
		t.Error("accepted a wrong code")
	}
}

func TestTelegram(t *testing.T) {
	_, _, _, telegram := startFake(t)
	attempt := oauth.Attempt{State: "state", CodeVerifier: strings.Repeat("v", 43), Nonce: "nonce"}
	for _, phone := range []string{"998901234567", ""} {
		code := authorize(t, telegram, attempt, url.Values{
			"decision": {"continue"}, "account_id": {"42"}, "name": {"Ali"}, "phone": {phone},
		}).Get("code")
		profile, err := telegram.FetchProfile(t.Context(), code, attempt)
		if want := (oauth.Profile{ProviderUserID: "42", Name: "Ali", Phone: phone}); err != nil || profile != want {
			t.Fatalf("got %+v, %v", profile, err)
		}
	}
	refusesOtherAttempts(t, telegram, attempt)
}
