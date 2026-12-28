package oauth

import (
	"context"
	"crypto/hmac"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"

	"authbridge/backend/internal/infrastructure/config"

	"github.com/coreos/go-oidc/v3/oidc"
	"golang.org/x/oauth2"
)

const (
	facebookDialogURL = "https://www.facebook.com/v27.0/dialog/oauth"
	facebookGraphURL  = "https://graph.facebook.com/v27.0"
	facebookIssuer    = "https://www.facebook.com"
	facebookJWKSPath  = "/.well-known/oauth/openid/jwks/"

	maxProfileBytes = 64 << 10
)

type Facebook struct {
	settings   config.Facebook
	oauth      *oauth2.Config
	httpClient *http.Client
	// idTokens is nil when FACEBOOK_OIDC is switched off.
	idTokens *oidc.IDTokenVerifier
}

func NewFacebook(settings config.Facebook, redirectURL string) *Facebook {
	if settings.DialogURL == "" {
		settings.DialogURL = facebookDialogURL
	}
	issuer := facebookIssuer
	if settings.GraphURL == "" {
		settings.GraphURL = facebookGraphURL
	} else {
		issuer = settings.GraphURL // The stand-in answers for everything at one address.
	}
	httpClient := newHTTPClient()
	// Facebook separates permissions with commas.
	permissions := "public_profile,email"
	var idTokens *oidc.IDTokenVerifier
	if settings.UsesOIDC {
		permissions = "openid," + permissions
		keys := oidc.NewRemoteKeySet(oidc.ClientContext(context.Background(), httpClient), issuer+facebookJWKSPath)
		idTokens = oidc.NewVerifier(issuer, keys, &oidc.Config{
			ClientID: settings.AppID, SupportedSigningAlgs: []string{oidc.RS256},
		})
	}
	return &Facebook{
		settings:   settings,
		httpClient: httpClient,
		idTokens:   idTokens,
		oauth: &oauth2.Config{
			ClientID:     settings.AppID,
			ClientSecret: settings.AppSecret,
			RedirectURL:  redirectURL,
			Scopes:       []string{permissions},
			Endpoint: oauth2.Endpoint{
				AuthURL:   settings.DialogURL,
				TokenURL:  settings.GraphURL + "/oauth/access_token",
				AuthStyle: oauth2.AuthStyleInParams,
			},
		},
	}
}

func (f *Facebook) AuthorizationURL(_ context.Context, attempt Attempt) (string, error) {
	if f.idTokens == nil {
		return f.oauth.AuthCodeURL(attempt.State), nil
	}
	return f.oauth.AuthCodeURL(attempt.State,
		oidc.Nonce(attempt.Nonce), oauth2.S256ChallengeOption(attempt.CodeVerifier)), nil
}

func (f *Facebook) FetchProfile(ctx context.Context, code string, attempt Attempt) (Profile, error) {
	ctx = oidc.ClientContext(ctx, f.httpClient)
	var options []oauth2.AuthCodeOption
	if f.idTokens != nil {
		options = append(options, oauth2.VerifierOption(attempt.CodeVerifier))
	}
	token, err := f.oauth.Exchange(ctx, code, options...)
	if err != nil {
		return Profile{}, exchangeError(err)
	}
	if f.idTokens == nil {
		return f.fetchMe(ctx, token.AccessToken)
	}

	// The nonce shows that the code was given to this browser, even if Facebook ignores the verifier.
	idToken, err := verifyIDToken(ctx, f.idTokens, token, attempt)
	if err != nil {
		return Profile{}, err
	}
	profile, err := f.fetchMe(ctx, token.AccessToken)
	if err != nil {
		return Profile{}, err
	}
	if idToken.Subject != profile.ProviderUserID {
		return Profile{}, errors.New("id token belongs to another person")
	}
	return profile, nil
}

func (f *Facebook) fetchMe(ctx context.Context, accessToken string) (Profile, error) {
	query := url.Values{
		"fields":          {"id,name,email"},
		"appsecret_proof": {f.appSecretProof(accessToken)},
	}
	request, err := http.NewRequestWithContext(ctx, http.MethodGet, f.settings.GraphURL+"/me?"+query.Encode(), nil)
	if err != nil {
		return Profile{}, fmt.Errorf("build profile request: %w", err)
	}
	request.Header.Set("Authorization", "Bearer "+accessToken)
	response, err := f.httpClient.Do(request)
	if err != nil {
		return Profile{}, fmt.Errorf("fetch profile: %w", withoutURL(err))
	}
	defer response.Body.Close()
	if response.StatusCode != http.StatusOK {
		return Profile{}, fmt.Errorf("fetch profile: status %d", response.StatusCode)
	}

	var person struct {
		ID    string `json:"id"`
		Name  string `json:"name"`
		Email string `json:"email"`
	}
	if err := json.NewDecoder(io.LimitReader(response.Body, maxProfileBytes)).Decode(&person); err != nil {
		return Profile{}, fmt.Errorf("read profile: %w", err)
	}
	if person.ID == "" {
		return Profile{}, errors.New("facebook answered without an id")
	}
	// Meta does not guarantee that the email is confirmed, so IsEmailVerified stays false.
	return Profile{ProviderUserID: person.ID, Name: person.Name, Email: person.Email}, nil
}

// appSecretProof shows Facebook that the call comes from the server that knows the app secret.
func (f *Facebook) appSecretProof(accessToken string) string {
	mac := hmac.New(sha256.New, []byte(f.settings.AppSecret))
	mac.Write([]byte(accessToken))
	return hex.EncodeToString(mac.Sum(nil))
}

// withoutURL drops the address from the error: its query carries the app secret proof.
func withoutURL(err error) error {
	var urlErr *url.Error
	if errors.As(err, &urlErr) {
		return urlErr.Err
	}
	return err
}
