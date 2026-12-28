// Package resets serves setting a new password by a link from an email.
package resets

import (
	"net/http"

	"authbridge/backend/internal/common/middleware"
	"authbridge/backend/internal/entrypoints/client/api"
	"authbridge/backend/internal/entrypoints/client/cookies"
	"authbridge/backend/internal/entrypoints/client/failures"
	"authbridge/backend/internal/entrypoints/client/me"
	"authbridge/backend/internal/entrypoints/client/requests"
	"authbridge/backend/internal/modules/resets"
)

type Handler struct {
	resets *resets.Service
	me     *me.Handler
	jar    cookies.Jar
}

func NewHandler(service *resets.Service, meHandler *me.Handler, jar cookies.Jar) *Handler {
	return &Handler{resets: service, me: meHandler, jar: jar}
}

func (h *Handler) CreatePasswordReset(w http.ResponseWriter, r *http.Request) {
	var body api.PasswordResetCreate
	if err := requests.Decode(w, r, &body); err != nil {
		failures.Respond(w, r, err)
		return
	}
	email, err := requests.Email(body.Email)
	if err != nil {
		failures.Respond(w, r, err)
		return
	}
	err = h.resets.Request(r.Context(), email, requests.Language(r), middleware.ClientIPFrom(r.Context()))
	if err != nil {
		failures.Respond(w, r, err)
		return
	}
	w.WriteHeader(http.StatusAccepted)
}

func (h *Handler) CompletePasswordReset(w http.ResponseWriter, r *http.Request) {
	var body api.PasswordResetComplete
	if err := requests.Decode(w, r, &body); err != nil {
		failures.Respond(w, r, err)
		return
	}
	if err := requests.ResetToken(body.Token); err != nil {
		failures.Respond(w, r, err)
		return
	}
	if err := requests.NewPassword(body.Password); err != nil {
		failures.Respond(w, r, err)
		return
	}
	opened, err := h.resets.Complete(r.Context(), body.Token, body.Password, requests.Browser(r, h.jar))
	if err != nil {
		failures.Respond(w, r, err)
		return
	}
	h.me.RespondSignedIn(w, r, http.StatusOK, opened)
}
