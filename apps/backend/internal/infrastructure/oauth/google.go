package oauth

import (
	"context"
	"fmt"
	"net/http"
	"sync"

	"authbridge/backend/internal/infrastructure/config"

	"github.com/coreos/go-oidc/v3/oidc"
	"golang.org/x/oauth2"
)

const googleIssuerURL = "https://accounts.google.com"

type Google struct {
	settings    config.Google
	redirectURL string
	httpClient  *http.Client

	mu sync.Mutex
	// Discovered on first use, so that the API starts without internet.
	discovered *oidc.Provider
}

func NewGoogle(settings config.Google, redirectURL string) *Google {
	if settings.IssuerURL == "" {
		settings.IssuerURL = googleIssuerURL
	}
	return &Google{settings: settings, redirectURL: redirectURL, httpClient: newHTTPClient()}
}

func (g *Google) AuthorizationURL(ctx context.Context, attempt Attempt) (string, error) {
	provider, err := g.discover(ctx)
	if err != nil {
		return "", err
	}
	return g.oauthConfig(provider).AuthCodeURL(attempt.State,
		oidc.Nonce(attempt.Nonce), oauth2.S256ChallengeOption(attempt.CodeVerifier)), nil
}

func (g *Google) FetchProfile(ctx context.Context, code string, attempt Attempt) (Profile, error) {
	provider, err := g.discover(ctx)
	if err != nil {
		return Profile{}, err
	}
	ctx = oidc.ClientContext(ctx, g.httpClient)
	token, err := g.oauthConfig(provider).Exchange(ctx, code, oauth2.VerifierOption(attempt.CodeVerifier))
	if err != nil {
		return Profile{}, exchangeError(err)
	}
	idToken, err := verifyIDToken(ctx, provider.Verifier(&oidc.Config{ClientID: g.settings.ClientID}), token, attempt)
	if err != nil {
		return Profile{}, err
	}

	var claims struct {
		Name            string `json:"name"`
		Email           string `json:"email"`
		IsEmailVerified bool   `json:"email_verified"`
	}
	if err := idToken.Claims(&claims); err != nil {
		return Profile{}, fmt.Errorf("read id token claims: %w", err)
	}
	return Profile{
		ProviderUserID:  idToken.Subject,
		Name:            claims.Name,
		Email:           claims.Email,
		IsEmailVerified: claims.IsEmailVerified,
	}, nil
}

func (g *Google) discover(ctx context.Context) (*oidc.Provider, error) {
	g.mu.Lock()
	defer g.mu.Unlock()
	if g.discovered != nil {
		return g.discovered, nil
	}
	provider, err := oidc.NewProvider(oidc.ClientContext(ctx, g.httpClient), g.settings.IssuerURL)
	if err != nil {
		return nil, fmt.Errorf("%w: google discovery: %w", ErrUnavailable, err)
	}
	g.discovered = provider
	return provider, nil
}

func (g *Google) oauthConfig(provider *oidc.Provider) *oauth2.Config {
	endpoint := provider.Endpoint()
	endpoint.AuthStyle = oauth2.AuthStyleInParams
	return &oauth2.Config{
		ClientID:     g.settings.ClientID,
		ClientSecret: g.settings.ClientSecret,
		Endpoint:     endpoint,
		RedirectURL:  g.redirectURL,
		Scopes:       []string{oidc.ScopeOpenID, "email", "profile"},
	}
}
