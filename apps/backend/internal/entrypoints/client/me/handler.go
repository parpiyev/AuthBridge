// Package me serves the account of the signed-in person.
package me

import (
	"net/http"

	"authbridge/backend/internal/common/middleware"
	"authbridge/backend/internal/common/responses"
	"authbridge/backend/internal/entrypoints/client/api"
	"authbridge/backend/internal/entrypoints/client/cookies"
	"authbridge/backend/internal/entrypoints/client/failures"
	"authbridge/backend/internal/entrypoints/client/requests"
	"authbridge/backend/internal/modules/accounts"
	"authbridge/backend/internal/modules/codes"
	"authbridge/backend/internal/modules/identities"
	"authbridge/backend/internal/modules/sessions"

	"github.com/google/uuid"
)

type Handler struct {
	accounts   *accounts.Service
	identities *identities.Service
	sessions   *sessions.Service
	jar        cookies.Jar
}

func NewHandler(accountService *accounts.Service, identityService *identities.Service,
	sessionService *sessions.Service, jar cookies.Jar) *Handler {
	return &Handler{accounts: accountService, identities: identityService, sessions: sessionService, jar: jar}
}

func (h *Handler) GetMe(w http.ResponseWriter, r *http.Request) {
	session, ok := h.authenticate(w, r)
	if !ok {
		return
	}
	h.respondAccount(w, r, http.StatusOK, session)
}

func (h *Handler) UpdateMe(w http.ResponseWriter, r *http.Request, params api.UpdateMeParams) {
	session, ok := h.authenticateAs(w, r, params.XAccountId)
	if !ok {
		return
	}
	var body api.MeUpdate
	if err := requests.Decode(w, r, &body); err != nil {
		failures.Respond(w, r, err)
		return
	}
	fullName, err := requests.FullName(body.FullName)
	if err != nil {
		failures.Respond(w, r, err)
		return
	}
	if err := h.accounts.Rename(r.Context(), session.UserID, fullName); err != nil {
		failures.Respond(w, r, err)
		return
	}
	h.respondAccount(w, r, http.StatusOK, session)
}

func (h *Handler) DeleteMe(w http.ResponseWriter, r *http.Request, params api.DeleteMeParams) {
	session, ok := h.authenticateAs(w, r, params.XAccountId)
	if !ok {
		return
	}
	if err := h.accounts.Delete(r.Context(), session, middleware.ClientIPFrom(r.Context())); err != nil {
		failures.Respond(w, r, err)
		return
	}
	h.jar.ClearSession(w)
	w.WriteHeader(http.StatusNoContent)
}

func (h *Handler) SetPassword(w http.ResponseWriter, r *http.Request, params api.SetPasswordParams) {
	session, ok := h.authenticateAs(w, r, params.XAccountId)
	if !ok {
		return
	}
	var body api.PasswordSet
	if err := requests.Decode(w, r, &body); err != nil {
		failures.Respond(w, r, err)
		return
	}
	if err := requests.NewPassword(body.Password); err != nil {
		failures.Respond(w, r, err)
		return
	}
	err := h.accounts.SetPassword(r.Context(), session, body.Password, middleware.ClientIPFrom(r.Context()))
	if err != nil {
		failures.Respond(w, r, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

func (h *Handler) DeleteIdentity(w http.ResponseWriter, r *http.Request, provider api.Provider, params api.DeleteIdentityParams) {
	session, ok := h.authenticateAs(w, r, params.XAccountId)
	if !ok {
		return
	}
	if err := h.identities.Unlink(r.Context(), session, string(provider), requests.Browser(r, h.jar)); err != nil {
		failures.Respond(w, r, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

func (h *Handler) CreateEmailVerification(w http.ResponseWriter, r *http.Request, params api.CreateEmailVerificationParams) {
	session, ok := h.authenticateAs(w, r, params.XAccountId)
	if !ok {
		return
	}
	var body api.EmailVerificationCreate
	if err := requests.Decode(w, r, &body); err != nil {
		failures.Respond(w, r, err)
		return
	}
	email, err := requests.Email(body.Email)
	if err != nil {
		failures.Respond(w, r, err)
		return
	}
	challenge, err := h.accounts.StartEmailVerification(r.Context(), session, email,
		requests.Language(r), middleware.ClientIPFrom(r.Context()))
	if err != nil {
		failures.Respond(w, r, err)
		return
	}
	responses.JSON(w, r, http.StatusCreated, NewEmailChallenge(challenge))
}

func (h *Handler) ResendEmailVerificationCode(w http.ResponseWriter, r *http.Request, id uuid.UUID, params api.ResendEmailVerificationCodeParams) {
	session, ok := h.authenticateAs(w, r, params.XAccountId)
	if !ok {
		return
	}
	challenge, err := h.accounts.ResendEmailVerificationCode(r.Context(), session, id,
		requests.Language(r), middleware.ClientIPFrom(r.Context()))
	if err != nil {
		failures.Respond(w, r, err)
		return
	}
	responses.JSON(w, r, http.StatusCreated, NewEmailChallenge(challenge))
}

func (h *Handler) ConfirmEmailVerification(w http.ResponseWriter, r *http.Request, id uuid.UUID, params api.ConfirmEmailVerificationParams) {
	session, ok := h.authenticateAs(w, r, params.XAccountId)
	if !ok {
		return
	}
	var body api.CodeSubmit
	if err := requests.Decode(w, r, &body); err != nil {
		failures.Respond(w, r, err)
		return
	}
	if err := requests.Code(body.Code); err != nil {
		failures.Respond(w, r, err)
		return
	}
	err := h.accounts.ConfirmEmail(r.Context(), session, id, body.Code, middleware.ClientIPFrom(r.Context()))
	if err != nil {
		failures.Respond(w, r, err)
		return
	}
	h.respondAccount(w, r, http.StatusOK, session)
}

// RespondSignedIn finishes every sign-in that is not a redirect.
func (h *Handler) RespondSignedIn(w http.ResponseWriter, r *http.Request, status int, opened sessions.Opened) {
	h.jar.SetSession(w, opened.Token)
	h.jar.ForgetPendingLink(w, r)
	h.respondAccount(w, r, status, opened.Session)
}

func (h *Handler) authenticate(w http.ResponseWriter, r *http.Request) (sessions.Session, bool) {
	session, err := h.sessions.Authenticate(r.Context(), h.jar.Session(r))
	if err != nil {
		failures.Respond(w, r, err)
		return sessions.Session{}, false
	}
	return session, true
}

// authenticateAs comes before everything else in the operations that change the account.
func (h *Handler) authenticateAs(w http.ResponseWriter, r *http.Request, accountID uuid.UUID) (sessions.Session, bool) {
	session, err := h.sessions.AuthenticateAs(r.Context(), h.jar.Session(r), accountID)
	if err != nil {
		failures.Respond(w, r, err)
		return sessions.Session{}, false
	}
	return session, true
}

func (h *Handler) respondAccount(w http.ResponseWriter, r *http.Request, status int, session sessions.Session) {
	account, err := h.accounts.Get(r.Context(), session.UserID)
	if err != nil {
		failures.Respond(w, r, err)
		return
	}
	linked := make([]api.Identity, 0, len(account.Identities))
	for _, identity := range account.Identities {
		linked = append(linked, api.Identity{
			Provider: api.Provider(identity.Provider), Email: identity.Email, Phone: identity.Phone,
			ConnectedAt: identity.ConnectedAt,
		})
	}
	responses.JSON(w, r, status, api.Me{
		Id:                account.ID,
		FullName:          account.FullName,
		Email:             account.Email,
		IsEmailVerified:   account.IsEmailVerified,
		HasPassword:       account.HasPassword,
		Identities:        linked,
		RecentSignInUntil: session.RecentUntil(),
	})
}

func NewEmailChallenge(challenge codes.Challenge) api.EmailChallenge {
	return api.EmailChallenge{
		Id: challenge.ID, Email: challenge.Email, ExpiresAt: challenge.ExpiresAt, ResendAt: challenge.ResendAt(),
	}
}
