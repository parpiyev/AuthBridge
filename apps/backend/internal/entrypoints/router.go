// Package entrypoints puts the HTTP side of the API together.
package entrypoints

import (
	"errors"
	"net/http"
	"strings"

	"authbridge/backend/internal/common/background"
	"authbridge/backend/internal/common/middleware"
	"authbridge/backend/internal/common/responses"
	"authbridge/backend/internal/entrypoints/client/api"
	"authbridge/backend/internal/entrypoints/client/cookies"
	"authbridge/backend/internal/entrypoints/client/me"
	oauthclient "authbridge/backend/internal/entrypoints/client/oauth"
	resetsclient "authbridge/backend/internal/entrypoints/client/resets"
	sessionsclient "authbridge/backend/internal/entrypoints/client/sessions"
	signupsclient "authbridge/backend/internal/entrypoints/client/signups"
	"authbridge/backend/internal/entrypoints/health"
	"authbridge/backend/internal/entrypoints/swagger"
	"authbridge/backend/internal/infrastructure/config"
	"authbridge/backend/internal/infrastructure/postgres"
	"authbridge/backend/internal/modules/accounts"
	"authbridge/backend/internal/modules/codes"
	"authbridge/backend/internal/modules/identities"
	"authbridge/backend/internal/modules/messages"
	"authbridge/backend/internal/modules/passwords"
	"authbridge/backend/internal/modules/resets"
	"authbridge/backend/internal/modules/sessions"
	"authbridge/backend/internal/modules/signups"

	"github.com/go-chi/chi/v5"
)

const (
	apiPath   = "/api/v1"
	oauthPath = apiPath + "/oauth/"

	accountIDHeader = "X-Account-Id"
)

// Dependencies come from outside, so that tests replace the mailer and the providers.
type Dependencies struct {
	Config     config.Config
	Store      *postgres.Store
	Background *background.Runner
	Mailer     messages.Mailer
	Providers  map[string]identities.Provider
	Hasher     *passwords.Hasher
}

// clientHandler has all operations of the contract; the compiler checks that none is missing.
type clientHandler struct {
	*me.Handler
	signupsHandler
	sessionsHandler
	resetsHandler
	oauthHandler
}

type (
	signupsHandler  struct{ *signupsclient.Handler }
	sessionsHandler struct{ *sessionsclient.Handler }
	resetsHandler   struct{ *resetsclient.Handler }
	oauthHandler    struct{ *oauthclient.Handler }
)

func NewRouter(deps Dependencies) (http.Handler, error) {
	sameOrigin, err := middleware.SameOrigin(deps.Config.PublicURL)
	if err != nil {
		return nil, err
	}

	codeHasher := codes.NewHasher(deps.Config.CodeHMACKey)
	sender := messages.NewSender(deps.Mailer, deps.Config.PublicURL)
	sessionService := sessions.NewService(deps.Store, deps.Hasher)
	identityService := identities.NewService(deps.Store, deps.Providers)
	accountService := accounts.NewService(deps.Store, deps.Hasher, codeHasher, sender, deps.Background)
	signupService := signups.NewService(deps.Store, deps.Hasher, codeHasher, sender, deps.Background)
	resetService := resets.NewService(deps.Store, deps.Hasher, sender, deps.Background)

	jar := cookies.Jar{IsSecure: deps.Config.IsProduction}
	meHandler := me.NewHandler(accountService, identityService, sessionService, jar)
	handler := clientHandler{
		Handler:         meHandler,
		signupsHandler:  signupsHandler{signupsclient.NewHandler(signupService, meHandler, jar)},
		sessionsHandler: sessionsHandler{sessionsclient.NewHandler(sessionService, meHandler, jar)},
		resetsHandler:   resetsHandler{resetsclient.NewHandler(resetService, meHandler, jar)},
		oauthHandler:    oauthHandler{oauthclient.NewHandler(identityService, sessionService, jar)},
	}

	router := chi.NewRouter()
	router.Use(middleware.RequestID, middleware.AccessLog, middleware.Recover, middleware.SecurityHeaders,
		middleware.ClientIP(deps.Config.TrustProxy), sameOrigin)
	router.NotFound(respondNotFound)
	router.MethodNotAllowed(respondNotFound)
	router.Get("/api/health", health.Handler(deps.Store))
	if !deps.Config.IsProduction {
		swagger.Register(router)
	}
	return api.HandlerWithOptions(handler, api.ChiServerOptions{
		BaseURL:          apiPath,
		BaseRouter:       router,
		ErrorHandlerFunc: respondInvalidParameters,
	}), nil
}

func respondNotFound(w http.ResponseWriter, r *http.Request) {
	responses.Error(w, r, http.StatusNotFound, api.NOTFOUND, "no such resource")
}

// respondInvalidParameters answers for parameters outside the body. In addresses, except those of OAuth,
// these are only ids: one that is not a UUID does not exist.
func respondInvalidParameters(w http.ResponseWriter, r *http.Request, err error) {
	if strings.HasPrefix(r.URL.Path, oauthPath) {
		oauthclient.RespondInvalidParameters(w, r)
		return
	}
	if isAboutAccountID(err) {
		responses.Error(w, r, http.StatusBadRequest, api.VALIDATIONFAILED, accountIDHeader+" must have the id of the account")
		return
	}
	respondNotFound(w, r)
}

func isAboutAccountID(err error) bool {
	var missing *api.RequiredHeaderError
	var malformed *api.InvalidParamFormatError
	var repeated *api.TooManyValuesForParamError
	return errors.As(err, &missing) && missing.ParamName == accountIDHeader ||
		errors.As(err, &malformed) && malformed.ParamName == accountIDHeader ||
		errors.As(err, &repeated) && repeated.ParamName == accountIDHeader
}
