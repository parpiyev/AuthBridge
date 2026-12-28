// Package signups serves signing up with email and password.
package signups

import (
	"net/http"

	"authbridge/backend/internal/common/middleware"
	"authbridge/backend/internal/common/responses"
	"authbridge/backend/internal/entrypoints/client/api"
	"authbridge/backend/internal/entrypoints/client/cookies"
	"authbridge/backend/internal/entrypoints/client/failures"
	"authbridge/backend/internal/entrypoints/client/me"
	"authbridge/backend/internal/entrypoints/client/requests"
	"authbridge/backend/internal/modules/signups"

	"github.com/google/uuid"
)

type Handler struct {
	signups *signups.Service
	me      *me.Handler
	jar     cookies.Jar
}

func NewHandler(service *signups.Service, meHandler *me.Handler, jar cookies.Jar) *Handler {
	return &Handler{signups: service, me: meHandler, jar: jar}
}

func (h *Handler) CreateSignup(w http.ResponseWriter, r *http.Request) {
	signup, err := readSignup(w, r)
	if err != nil {
		failures.Respond(w, r, err)
		return
	}
	challenge, err := h.signups.Create(r.Context(), signup)
	if err != nil {
		failures.Respond(w, r, err)
		return
	}
	responses.JSON(w, r, http.StatusCreated, me.NewEmailChallenge(challenge))
}

func readSignup(w http.ResponseWriter, r *http.Request) (signups.NewSignup, error) {
	var body api.SignupCreate
	if err := requests.Decode(w, r, &body); err != nil {
		return signups.NewSignup{}, err
	}
	fullName, err := requests.FullName(body.FullName)
	if err != nil {
		return signups.NewSignup{}, err
	}
	email, err := requests.Email(body.Email)
	if err != nil {
		return signups.NewSignup{}, err
	}
	if err := requests.NewPassword(body.Password); err != nil {
		return signups.NewSignup{}, err
	}
	return signups.NewSignup{
		FullName: fullName,
		Email:    email,
		Password: body.Password,
		Language: requests.Language(r),
		IP:       middleware.ClientIPFrom(r.Context()),
	}, nil
}

func (h *Handler) ResendSignupCode(w http.ResponseWriter, r *http.Request, id uuid.UUID) {
	challenge, err := h.signups.ResendCode(r.Context(), id, requests.Language(r), middleware.ClientIPFrom(r.Context()))
	if err != nil {
		failures.Respond(w, r, err)
		return
	}
	responses.JSON(w, r, http.StatusCreated, me.NewEmailChallenge(challenge))
}

func (h *Handler) VerifySignup(w http.ResponseWriter, r *http.Request, id uuid.UUID) {
	var body api.CodeSubmit
	if err := requests.Decode(w, r, &body); err != nil {
		failures.Respond(w, r, err)
		return
	}
	if err := requests.Code(body.Code); err != nil {
		failures.Respond(w, r, err)
		return
	}
	opened, err := h.signups.Verify(r.Context(), id, body.Code, requests.Browser(r, h.jar))
	if err != nil {
		failures.Respond(w, r, err)
		return
	}
	h.me.RespondSignedIn(w, r, http.StatusCreated, opened)
}
