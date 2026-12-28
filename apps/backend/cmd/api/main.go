// Command api serves the AuthBridge HTTP API.
package main

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"runtime"
	"sync"
	"syscall"
	"time"

	"authbridge/backend/internal/common/background"
	"authbridge/backend/internal/common/logging"
	"authbridge/backend/internal/entrypoints"
	"authbridge/backend/internal/infrastructure/config"
	"authbridge/backend/internal/infrastructure/mailer"
	"authbridge/backend/internal/infrastructure/oauth"
	"authbridge/backend/internal/infrastructure/postgres"
	"authbridge/backend/internal/modules/cleanup"
	"authbridge/backend/internal/modules/identities"
	"authbridge/backend/internal/modules/passwords"
)

const (
	startTimeout      = 10 * time.Second
	readHeaderTimeout = 5 * time.Second
	readTimeout       = 15 * time.Second
	// Returning from a provider makes several calls to it.
	writeTimeout    = 60 * time.Second
	idleTimeout     = 2 * time.Minute
	maxHeaderBytes  = 32 << 10
	shutdownTimeout = 20 * time.Second

	callbackPath = "/api/v1/oauth/%s/callback"
)

func main() {
	slog.SetDefault(logging.New(os.Stdout))
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()
	if err := run(ctx); err != nil {
		slog.Error("api stopped", "error", err)
		os.Exit(1)
	}
}

func run(ctx context.Context) error {
	cfg, err := config.Load(os.Getenv)
	if err != nil {
		return fmt.Errorf("read configuration: %w", err)
	}

	startCtx, cancelStart := context.WithTimeout(ctx, startTimeout)
	defer cancelStart()
	store, err := postgres.Connect(startCtx, cfg.DatabaseURL)
	if err != nil {
		return err
	}
	defer store.Close()

	runner := background.NewRunner()
	router, err := entrypoints.NewRouter(entrypoints.Dependencies{
		Config:     cfg,
		Store:      store,
		Background: runner,
		Mailer:     mailer.New(cfg.SMTP, cfg.MailFrom, cfg.IsProduction),
		Providers:  newProviders(cfg),
		Hasher:     passwords.NewHasher(runtime.NumCPU(), passwords.MaxWait),
	})
	if err != nil {
		return err
	}
	server := &http.Server{
		Addr:              cfg.HTTPAddr,
		Handler:           router,
		ReadHeaderTimeout: readHeaderTimeout,
		ReadTimeout:       readTimeout,
		WriteTimeout:      writeTimeout,
		IdleTimeout:       idleTimeout,
		MaxHeaderBytes:    maxHeaderBytes,
	}

	// Everything below stops when a signal comes or when the server fails.
	ctx, cancel := context.WithCancel(ctx)
	defer cancel()
	var serveErr error
	var lifecycle sync.WaitGroup
	lifecycle.Go(func() { cleanup.Run(ctx, store) })
	lifecycle.Go(func() {
		defer cancel()
		slog.Info("api started", "addr", cfg.HTTPAddr)
		if err := server.ListenAndServe(); !errors.Is(err, http.ErrServerClosed) {
			serveErr = fmt.Errorf("serve http: %w", err)
		}
	})
	<-ctx.Done()

	slog.Info("api stopping")
	shutdownCtx, cancelShutdown := context.WithTimeout(context.Background(), shutdownTimeout)
	defer cancelShutdown()
	shutdownErr := server.Shutdown(shutdownCtx)
	runner.Close(shutdownCtx)
	lifecycle.Wait()
	if shutdownErr != nil {
		shutdownErr = fmt.Errorf("shut down http server: %w", shutdownErr)
	}
	return errors.Join(serveErr, shutdownErr)
}

// newProviders leaves out the providers without keys.
func newProviders(cfg config.Config) map[string]identities.Provider {
	providers := make(map[string]identities.Provider)
	if cfg.Google.ClientID != "" {
		providers["google"] = oauth.NewGoogle(cfg.Google, cfg.PublicURL+fmt.Sprintf(callbackPath, "google"))
	}
	if cfg.Facebook.AppID != "" {
		providers["facebook"] = oauth.NewFacebook(cfg.Facebook, cfg.PublicURL+fmt.Sprintf(callbackPath, "facebook"))
	}
	if cfg.Telegram.ClientID != "" {
		providers["telegram"] = oauth.NewTelegram(cfg.Telegram, cfg.PublicURL+fmt.Sprintf(callbackPath, "telegram"))
	}
	return providers
}
