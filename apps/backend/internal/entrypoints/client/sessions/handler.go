// Package sessions serves signing in with email and password, and signing out.
package sessions

import (
	"net/http"

	"authbridge/backend/internal/entrypoints/client/api"
	"authbridge/backend/internal/entrypoints/client/cookies"
	"authbridge/backend/internal/entrypoints/client/failures"
	"authbridge/backend/internal/entrypoints/client/me"
	"authbridge/backend/internal/entrypoints/client/requests"
	"authbridge/backend/internal/modules/sessions"
)

type Handler struct {
	sessions *sessions.Service
	me       *me.Handler
	jar      cookies.Jar
}

func NewHandler(service *sessions.Service, meHandler *me.Handler, jar cookies.Jar) *Handler {
	return &Handler{sessions: service, me: meHandler, jar: jar}
}

func (h *Handler) CreateSession(w http.ResponseWriter, r *http.Request) {
	var body api.SessionCreate
	if err := requests.Decode(w, r, &body); err != nil {
		failures.Respond(w, r, err)
		return
	}
	email, err := requests.Email(body.Email)
	if err != nil {
		failures.Respond(w, r, err)
		return
	}
	if err := requests.Password(body.Password); err != nil {
		failures.Respond(w, r, err)
		return
	}
	opened, err := h.sessions.SignIn(r.Context(), sessions.Credentials{
		Email:                email,
		Password:             body.Password,
		CompletesPendingLink: body.CompletesPendingLink != nil && *body.CompletesPendingLink,
	}, requests.Browser(r, h.jar))
	if err != nil {
		failures.Respond(w, r, err)
		return
	}
	h.me.RespondSignedIn(w, r, http.StatusCreated, opened)
}

func (h *Handler) DeleteCurrentSession(w http.ResponseWriter, r *http.Request) {
	if err := h.sessions.SignOut(r.Context(), requests.Browser(r, h.jar)); err != nil {
		failures.Respond(w, r, err)
		return
	}
	h.jar.ClearSession(w)
	w.WriteHeader(http.StatusNoContent)
}
