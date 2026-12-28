// Package swagger shows the contract as a page, outside production only.
package swagger

import (
	"log/slog"
	"net/http"

	"authbridge/backend/internal/entrypoints/client/api"

	"github.com/go-chi/chi/v5"
)

// The hashes pin the exact files: the CDN cannot change them. A new version needs new hashes,
// "openssl dgst -sha384 -binary FILE | base64".
const page = `<!DOCTYPE html>
<html lang="en">
<head>
<meta charset="utf-8">
<title>AuthBridge API</title>
<link rel="stylesheet" href="https://unpkg.com/swagger-ui-dist@5.36.0/swagger-ui.css"
  integrity="sha384-z/AtSaOHGn5MJ5auAHXUypohywlIWLBZo1jeGmhdpVIbCnFhxAH92cwdV41oyINc" crossorigin="anonymous">
</head>
<body>
<div id="ui"></div>
<script src="https://unpkg.com/swagger-ui-dist@5.36.0/swagger-ui-bundle.js"
  integrity="sha384-fUpRgC19yPykTqzdrUbdAg8NTiu16NEKf9U12J+IJWCg8/1mEI8f2+PEIz60Wyd+" crossorigin="anonymous"></script>
<script src="/api-swagger/start.js"></script>
</body>
</html>
`

const startScript = `SwaggerUIBundle({ url: '/api-swagger/openapi.json', dom_id: '#ui' });
`

// Swagger UI writes style attributes, so styles cannot be stricter.
const pagePolicy = "default-src 'none'; script-src 'self' https://unpkg.com/swagger-ui-dist@5.36.0/; " +
	"style-src https://unpkg.com/swagger-ui-dist@5.36.0/ 'unsafe-inline'; img-src 'self' data:; connect-src 'self'"

func Register(router chi.Router) {
	router.Get("/api-swagger", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Security-Policy", pagePolicy)
		write(w, r, "text/html; charset=utf-8", []byte(page))
	})
	router.Get("/api-swagger/start.js", func(w http.ResponseWriter, r *http.Request) {
		write(w, r, "text/javascript; charset=utf-8", []byte(startScript))
	})
	router.Get("/api-swagger/openapi.json", func(w http.ResponseWriter, r *http.Request) {
		spec, err := api.GetSpecJSON()
		if err != nil {
			slog.ErrorContext(r.Context(), "read api contract", "error", err)
			w.WriteHeader(http.StatusInternalServerError)
			return
		}
		write(w, r, "application/json", spec)
	})
}

func write(w http.ResponseWriter, r *http.Request, contentType string, body []byte) {
	w.Header().Set("Content-Type", contentType)
	if _, err := w.Write(body); err != nil {
		slog.WarnContext(r.Context(), "write response", "error", err)
	}
}
