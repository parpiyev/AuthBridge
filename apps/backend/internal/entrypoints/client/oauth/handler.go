// Package oauth serves signing in with Google, Facebook and Telegram. Its pages are opened by the browser
// itself, so every answer of theirs is a redirect.
package oauth

import (
	"errors"
	"log/slog"
	"net/http"

	"authbridge/backend/internal/common/responses"
	"authbridge/backend/internal/entrypoints/client/api"
	"authbridge/backend/internal/entrypoints/client/cookies"
	"authbridge/backend/internal/entrypoints/client/failures"
	"authbridge/backend/internal/entrypoints/client/requests"
	"authbridge/backend/internal/modules/identities"
	"authbridge/backend/internal/modules/links"
	"authbridge/backend/internal/modules/sessions"

	"github.com/google/uuid"
)

// The only pages of the app a redirect leads to.
const (
	accountPage = "/account"
	loginPage   = "/login"
	linkPage    = "/link"
)

type Handler struct {
	identities *identities.Service
	sessions   *sessions.Service
	jar        cookies.Jar
}

func NewHandler(identityService *identities.Service, sessionService *sessions.Service, jar cookies.Jar) *Handler {
	return &Handler{identities: identityService, sessions: sessionService, jar: jar}
}

func (h *Handler) StartOauth(w http.ResponseWriter, r *http.Request, provider api.Provider, params api.StartOauthParams) {
	intent := identities.IntentSignIn
	if params.Intent != nil {
		intent = identities.Intent(*params.Intent)
	}
	userID, ok := h.prepare(w, r, intent, params.Account)
	if !ok {
		return
	}
	providerURL, state, err := h.identities.Start(r.Context(), string(provider), intent, userID)
	if err != nil {
		level := slog.LevelError
		if errors.Is(err, identities.ErrUnavailable) {
			level = slog.LevelWarn
		}
		slog.Log(r.Context(), level, "start oauth", "provider", provider, "error", err)
		redirectWithError(w, r, pageOf(intent), api.PROVIDERUNAVAILABLE)
		return
	}
	h.jar.AddOAuthState(w, r, state)
	redirect(w, r, providerURL)
}

// pageOf is the page a person starts from.
func pageOf(intent identities.Intent) string {
	switch intent {
	case identities.IntentLink:
		return accountPage
	case identities.IntentConfirmLink:
		return linkPage
	default:
		return loginPage
	}
}

// prepare finds the account the intent is bound to; when there is none it has already answered.
func (h *Handler) prepare(w http.ResponseWriter, r *http.Request, intent identities.Intent, accountID *uuid.UUID) (*uuid.UUID, bool) {
	var userID *uuid.UUID
	var err error
	switch intent {
	case identities.IntentSignIn:
		if err = h.identities.CancelPendingLink(r.Context(), h.jar.PendingLink(r)); err == nil {
			h.jar.ForgetPendingLink(w, r)
		}
	case identities.IntentConfirmLink:
		if isFromOtherSite(r) {
			// Only the page itself may confirm: it shows the person what will be linked.
			redirect(w, r, linkPage)
			return nil, false
		}
		var pending identities.PendingLink
		pending, err = h.identities.GetPendingLink(r.Context(), h.jar.PendingLink(r))
		userID = &pending.UserID
	default:
		var session sessions.Session
		session, err = h.authenticate(r, intent, accountID)
		userID = &session.UserID
	}
	switch {
	case err == nil:
		return userID, true
	case errors.Is(err, identities.ErrNotFound):
		redirectWithError(w, r, loginPage, api.LINKEXPIRED)
	case errors.Is(err, sessions.ErrUnauthenticated):
		redirectWithError(w, r, loginPage, api.UNAUTHENTICATED)
	case errors.Is(err, sessions.ErrAccountChanged):
		redirectWithError(w, r, accountPage, api.ACCOUNTCHANGED)
	case errors.Is(err, sessions.ErrReauthenticationRequired):
		redirectWithError(w, r, loginPage, api.REAUTHENTICATIONREQUIRED)
	default:
		slog.ErrorContext(r.Context(), "start oauth", "intent", intent, "error", err)
		redirectWithError(w, r, pageOf(intent), api.PROVIDERUNAVAILABLE)
	}
	return nil, false
}

func (h *Handler) authenticate(r *http.Request, intent identities.Intent, accountID *uuid.UUID) (sessions.Session, error) {
	// Without the parameter no account fits.
	var expectedID uuid.UUID
	if accountID != nil {
		expectedID = *accountID
	}
	session, err := h.sessions.AuthenticateAs(r.Context(), h.jar.Session(r), expectedID)
	if err != nil || intent == identities.IntentReauthenticate {
		return session, err
	}
	// A link from another site could connect a stranger's Google account to the person signed in here.
	if isFromOtherSite(r) {
		return sessions.Session{}, sessions.ErrReauthenticationRequired
	}
	return session, session.RequireRecent()
}

func isFromOtherSite(r *http.Request) bool {
	origin := r.Header.Get("Sec-Fetch-Site")
	return origin == "cross-site" || origin == "same-site"
}

func (h *Handler) FinishOauth(w http.ResponseWriter, r *http.Request, provider api.Provider, params api.FinishOauthParams) {
	state := valueOf(params.State)
	outcome, err := h.identities.Finish(r.Context(), identities.Return{
		Provider:      string(provider),
		Code:          valueOf(params.Code),
		State:         state,
		Error:         valueOf(params.Error),
		BrowserStates: h.jar.OAuthStates(r),
		Browser:       requests.Browser(r, h.jar),
	})
	h.jar.RemoveOAuthState(w, r, state)

	if err != nil {
		code, isKnown := codeOf(err)
		if !isKnown {
			slog.ErrorContext(r.Context(), "finish oauth", "provider", provider, "intent", outcome.Intent, "error", err)
		} else if code == api.OAUTHFAILED {
			slog.WarnContext(r.Context(), "oauth failed", "provider", provider, "intent", outcome.Intent, "error", err)
		}
		redirectWithError(w, r, pageOf(outcome.Intent), code)
		return
	}
	if outcome.PendingLinkToken != "" {
		h.jar.SetPendingLink(w, outcome.PendingLinkToken)
		redirect(w, r, linkPage)
		return
	}

	if outcome.Session != nil {
		h.jar.SetSession(w, outcome.Session.Token)
	}
	h.jar.ForgetPendingLink(w, r)
	switch {
	case outcome.LinkErr != nil:
		code, _ := codeOf(outcome.LinkErr)
		redirectWithError(w, r, accountPage, code)
	case outcome.LinkedProvider != "":
		redirect(w, r, accountPage+"?linked="+outcome.LinkedProvider)
	default:
		redirect(w, r, accountPage)
	}
}

func codeOf(err error) (code api.ErrorCode, isKnown bool) {
	switch {
	case errors.Is(err, identities.ErrDenied):
		return api.OAUTHDENIED, true
	case errors.Is(err, identities.ErrNotLinked):
		return api.IDENTITYNOTLINKED, true
	case errors.Is(err, links.ErrIdentityInUse):
		return api.IDENTITYINUSE, true
	case errors.Is(err, links.ErrPhoneRequired):
		return api.PHONEREQUIRED, true
	case errors.Is(err, links.ErrExpired):
		return api.LINKEXPIRED, true
	default:
		return api.OAUTHFAILED, errors.Is(err, identities.ErrFailed) || errors.Is(err, links.ErrProviderFilled)
	}
}

func (h *Handler) GetPendingLink(w http.ResponseWriter, r *http.Request) {
	link, err := h.identities.GetPendingLink(r.Context(), h.jar.PendingLink(r))
	if err != nil {
		failures.Respond(w, r, err)
		return
	}
	responses.JSON(w, r, http.StatusOK, api.PendingLink{Provider: api.Provider(link.Provider), Email: link.Email})
}

func (h *Handler) CancelPendingLink(w http.ResponseWriter, r *http.Request) {
	if err := h.identities.CancelPendingLink(r.Context(), h.jar.PendingLink(r)); err != nil {
		failures.Respond(w, r, err)
		return
	}
	h.jar.ForgetPendingLink(w, r)
	w.WriteHeader(http.StatusNoContent)
}

// RespondInvalidParameters answers a request whose parameters could not even be read.
func RespondInvalidParameters(w http.ResponseWriter, r *http.Request) {
	redirectWithError(w, r, loginPage, api.OAUTHFAILED)
}

func redirect(w http.ResponseWriter, r *http.Request, address string) {
	http.Redirect(w, r, address, http.StatusSeeOther)
}

func redirectWithError(w http.ResponseWriter, r *http.Request, page string, code api.ErrorCode) {
	redirect(w, r, page+"?error="+string(code))
}

func valueOf(parameter *string) string {
	if parameter == nil {
		return ""
	}
	return *parameter
}
