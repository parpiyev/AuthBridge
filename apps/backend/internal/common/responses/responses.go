// Package responses writes the JSON answers of the API.
package responses

import (
	"encoding/json"
	"log/slog"
	"net/http"

	"authbridge/backend/internal/entrypoints/client/api"
)

func JSON(w http.ResponseWriter, r *http.Request, status int, body any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(status)
	if err := json.NewEncoder(w).Encode(body); err != nil {
		slog.WarnContext(r.Context(), "write response", "error", err)
	}
}

func Error(w http.ResponseWriter, r *http.Request, status int, code api.ErrorCode, message string) {
	JSON(w, r, status, api.Error{Code: code, Message: message})
}
