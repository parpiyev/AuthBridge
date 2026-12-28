// Package failures turns errors of the modules into answers of the contract.
package failures

import (
	"errors"
	"log/slog"
	"math"
	"net/http"
	"strconv"
	"time"

	"authbridge/backend/internal/common/responses"
	"authbridge/backend/internal/entrypoints/client/api"
	"authbridge/backend/internal/entrypoints/client/requests"
	"authbridge/backend/internal/modules/accounts"
	"authbridge/backend/internal/modules/codes"
	"authbridge/backend/internal/modules/identities"
	"authbridge/backend/internal/modules/limits"
	"authbridge/backend/internal/modules/passwords"
	"authbridge/backend/internal/modules/resets"
	"authbridge/backend/internal/modules/sessions"
	"authbridge/backend/internal/modules/signups"
)

var known = []struct {
	err    error
	status int
	code   api.ErrorCode
}{
	{requests.ErrInvalid, http.StatusBadRequest, api.VALIDATIONFAILED},
	{requests.ErrCommonPassword, http.StatusBadRequest, api.PASSWORDTOOCOMMON},
	{codes.ErrInvalid, http.StatusBadRequest, api.INVALIDCODE},
	{codes.ErrExpired, http.StatusBadRequest, api.CODEEXPIRED},
	{resets.ErrInvalidToken, http.StatusBadRequest, api.INVALIDRESETTOKEN},
	{sessions.ErrInvalidCredentials, http.StatusUnauthorized, api.INVALIDCREDENTIALS},
	{sessions.ErrUnauthenticated, http.StatusUnauthorized, api.UNAUTHENTICATED},
	{sessions.ErrReauthenticationRequired, http.StatusForbidden, api.REAUTHENTICATIONREQUIRED},
	{sessions.ErrAccountChanged, http.StatusConflict, api.ACCOUNTCHANGED},
	{signups.ErrNotFound, http.StatusNotFound, api.NOTFOUND},
	{accounts.ErrNotFound, http.StatusNotFound, api.NOTFOUND},
	{identities.ErrNotFound, http.StatusNotFound, api.NOTFOUND},
	{codes.ErrTooMany, http.StatusConflict, api.TOOMANYCODES},
	{signups.ErrEmailTaken, http.StatusConflict, api.EMAILTAKEN},
	{accounts.ErrEmailTaken, http.StatusConflict, api.EMAILTAKEN},
	{accounts.ErrEmailNotVerified, http.StatusConflict, api.EMAILNOTVERIFIED},
	{accounts.ErrEmailAlreadyVerified, http.StatusConflict, api.EMAILALREADYVERIFIED},
	{identities.ErrLastMethod, http.StatusConflict, api.LASTSIGNINMETHOD},
}

// Respond answers with the code of a known error; anything else is logged and becomes INTERNAL_ERROR.
func Respond(w http.ResponseWriter, r *http.Request, err error) {
	var exceeded *limits.ExceededError
	if errors.As(err, &exceeded) {
		setRetryAfter(w, exceeded.RetryAfter)
		responses.Error(w, r, http.StatusTooManyRequests, api.TOOMANYATTEMPTS, "too many attempts")
		return
	}
	if errors.Is(err, passwords.ErrBusy) {
		setRetryAfter(w, passwords.MaxWait)
		responses.Error(w, r, http.StatusServiceUnavailable, api.SERVICEBUSY, "too many passwords are being checked")
		return
	}
	var refused *requests.FieldError
	if errors.As(err, &refused) {
		responses.JSON(w, r, http.StatusBadRequest, api.Error{
			Code: api.VALIDATIONFAILED, Message: refused.Reason, Field: &refused.Field,
		})
		return
	}
	for _, failure := range known {
		if errors.Is(err, failure.err) {
			responses.Error(w, r, failure.status, failure.code, err.Error())
			return
		}
	}
	if r.Context().Err() != nil {
		slog.InfoContext(r.Context(), "request cancelled by the client", "error", err)
	} else {
		slog.ErrorContext(r.Context(), "request failed", "error", err)
	}
	responses.Error(w, r, http.StatusInternalServerError, api.INTERNALERROR, "internal error")
}

func setRetryAfter(w http.ResponseWriter, wait time.Duration) {
	seconds := max(1, int(math.Ceil(wait.Seconds())))
	w.Header().Set("Retry-After", strconv.Itoa(seconds))
}
