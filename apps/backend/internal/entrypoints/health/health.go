// Package health tells whether the API can work.
package health

import (
	"log/slog"
	"net/http"

	"authbridge/backend/internal/common/responses"
	"authbridge/backend/internal/infrastructure/postgres"
)

func Handler(store *postgres.Store) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if err := store.Ping(r.Context()); err != nil {
			slog.ErrorContext(r.Context(), "health check", "error", err)
			responses.JSON(w, r, http.StatusServiceUnavailable, map[string]string{"status": "unavailable"})
			return
		}
		responses.JSON(w, r, http.StatusOK, map[string]string{"status": "ok"})
	}
}
