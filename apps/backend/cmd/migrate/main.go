// Command migrate applies the database migrations to DATABASE_URL.
package main

import (
	"context"
	"log/slog"
	"os"

	"authbridge/backend/migrations"
)

func main() {
	if err := migrations.Up(context.Background(), os.Getenv("DATABASE_URL")); err != nil {
		slog.Error("migrate", "error", err)
		os.Exit(1)
	}
	slog.Info("migrations applied")
}
