package oauth

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"slices"
	"sync"

	"authbridge/backend/internal/infrastructure/config"

	"github.com/coreos/go-oidc/v3/oidc"
	"golang.org/x/oauth2"
)

const (
	telegramIssuerURL = "https://oauth.telegram.org"
	maxKeySetBytes    = 1 << 20
)

// telegramAlgorithms are the ones that work with names and phone numbers; the bot chooses one of them.
var telegramAlgorithms = []string{oidc.RS256, oidc.ES256}

type Telegram struct {
	settings    config.Telegram
	redirectURL string
	httpClient  *http.Client

	mu sync.Mutex
	// Discovered on first use, so that the API starts without internet.
	discovered *telegramServer
}

type telegramServer struct {
	endpoint oauth2.Endpoint
	idTokens *oidc.IDTokenVerifier
}

func NewTelegram(settings config.Telegram, redirectURL string) *Telegram {
	if settings.IssuerURL == "" {
		settings.IssuerURL = telegramIssuerURL
	}
	return &Telegram{settings: settings, redirectURL: redirectURL, httpClient: newHTTPClient()}
}

func (t *Telegram) AuthorizationURL(ctx context.Context, attempt Attempt) (string, error) {
	server, err := t.discover(ctx)
	if err != nil {
		return "", err
	}
	return t.oauthConfig(server).AuthCodeURL(attempt.State,
		oidc.Nonce(attempt.Nonce), oauth2.S256ChallengeOption(attempt.CodeVerifier)), nil
}

func (t *Telegram) FetchProfile(ctx context.Context, code string, attempt Attempt) (Profile, error) {
	server, err := t.discover(ctx)
	if err != nil {
		return Profile{}, err
	}
	ctx = oidc.ClientContext(ctx, t.httpClient)
	// Telegram documents client_id in the body besides the Authorization header.
	token, err := t.oauthConfig(server).Exchange(ctx, code,
		oauth2.VerifierOption(attempt.CodeVerifier), oauth2.SetAuthURLParam("client_id", t.settings.ClientID))
	if err != nil {
		return Profile{}, exchangeError(err)
	}
	idToken, err := parseIDToken(ctx, server.idTokens, token)
	if err != nil {
		return Profile{}, err
	}
	// Telegram does not promise the nonce here. PKCE binds the code to the browser without it.
	if idToken.Nonce != "" && !hasNonceOf(idToken, attempt) {
		return Profile{}, errAnotherNonce
	}

	// The token also has a username and a picture, which are left there.
	var claims struct {
		Name            string `json:"name"`
		Phone           string `json:"phone_number"`
		IsPhoneVerified *bool  `json:"phone_number_verified"`
	}
	if err := idToken.Claims(&claims); err != nil {
		// The text of the decoder may repeat a value.
		return Profile{}, errors.New("id token claims have unexpected types")
	}
	if claims.IsPhoneVerified != nil && !*claims.IsPhoneVerified {
		claims.Phone = ""
	}
	return Profile{ProviderUserID: idToken.Subject, Name: claims.Name, Phone: claims.Phone}, nil
}

func (t *Telegram) discover(ctx context.Context) (*telegramServer, error) {
	t.mu.Lock()
	defer t.mu.Unlock()
	if t.discovered != nil {
		return t.discovered, nil
	}
	provider, err := oidc.NewProvider(oidc.ClientContext(ctx, t.httpClient), t.settings.IssuerURL)
	if err != nil {
		return nil, fmt.Errorf("%w: telegram discovery: %w", ErrUnavailable, err)
	}
	var document struct {
		KeySetURL string `json:"jwks_uri"`
	}
	if err := provider.Claims(&document); err != nil {
		return nil, fmt.Errorf("%w: telegram discovery: %w", ErrUnavailable, err)
	}
	keysClient := &http.Client{Timeout: requestTimeout, Transport: telegramKeys{http.DefaultTransport}}
	keys := oidc.NewRemoteKeySet(oidc.ClientContext(context.Background(), keysClient), document.KeySetURL)
	t.discovered = &telegramServer{
		endpoint: provider.Endpoint(),
		idTokens: oidc.NewVerifier(t.settings.IssuerURL, keys, &oidc.Config{
			ClientID: t.settings.ClientID, SupportedSigningAlgs: telegramAlgorithms,
		}),
	}
	return t.discovered, nil
}

func (t *Telegram) oauthConfig(server *telegramServer) *oauth2.Config {
	endpoint := server.endpoint
	endpoint.AuthStyle = oauth2.AuthStyleInHeader
	return &oauth2.Config{
		ClientID:     t.settings.ClientID,
		ClientSecret: t.settings.ClientSecret,
		Endpoint:     endpoint,
		RedirectURL:  t.redirectURL,
		Scopes:       []string{oidc.ScopeOpenID, "profile", "phone"},
	}
}

// telegramKeys leaves only the keys we use in the key set. Telegram also publishes a secp256k1 key, and
// go-oidc refuses the whole set because of it.
type telegramKeys struct{ transport http.RoundTripper }

func (k telegramKeys) RoundTrip(request *http.Request) (*http.Response, error) {
	response, err := k.transport.RoundTrip(request)
	if err != nil || response.StatusCode != http.StatusOK {
		return response, err
	}
	defer response.Body.Close()
	var set struct {
		Keys []json.RawMessage `json:"keys"`
	}
	if err := json.NewDecoder(io.LimitReader(response.Body, maxKeySetBytes)).Decode(&set); err != nil {
		return nil, fmt.Errorf("read key set: %w", err)
	}
	set.Keys = slices.DeleteFunc(set.Keys, func(key json.RawMessage) bool {
		var header struct {
			Algorithm string `json:"alg"`
		}
		return json.Unmarshal(key, &header) != nil || !slices.Contains(telegramAlgorithms, header.Algorithm)
	})
	body, err := json.Marshal(set)
	if err != nil {
		return nil, fmt.Errorf("write key set: %w", err)
	}
	response.Body = io.NopCloser(bytes.NewReader(body))
	response.ContentLength = int64(len(body))
	response.Header.Del("Content-Length")
	return response, nil
}
