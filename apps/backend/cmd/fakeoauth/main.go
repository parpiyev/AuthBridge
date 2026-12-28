// Command fakeoauth stands in for Google, Facebook and Telegram while developing without real keys. The API has
// no way around the real sign-in: it only talks to another address. Never run it on a server.
package main

import (
	"context"
	"errors"
	"flag"
	"log/slog"
	"net"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"
)

const (
	readHeaderTimeout = 5 * time.Second
	shutdownTimeout   = 3 * time.Second
)

func main() {
	port := flag.String("port", "9090", "port on 127.0.0.1")
	flag.Parse()
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()
	if err := run(ctx, *port); err != nil {
		slog.Error("fakeoauth stopped", "error", err)
		os.Exit(1)
	}
}

func run(ctx context.Context, port string) error {
	handler, err := newHandler("http://localhost:" + port)
	if err != nil {
		return err
	}
	server := &http.Server{
		Addr:              net.JoinHostPort("127.0.0.1", port),
		Handler:           handler,
		ReadHeaderTimeout: readHeaderTimeout,
	}
	serveErr := make(chan error, 1)
	go func() { serveErr <- server.ListenAndServe() }()
	slog.Info("fakeoauth started", "google", "http://localhost:"+port+"/google", "facebook", "http://localhost:"+port+"/facebook",
		"telegram", "http://localhost:"+port+"/telegram")

	select {
	case err := <-serveErr:
		return err
	case <-ctx.Done():
	}
	shutdownCtx, cancel := context.WithTimeout(context.Background(), shutdownTimeout)
	defer cancel()
	shutdownErr := server.Shutdown(shutdownCtx)
	if err := <-serveErr; !errors.Is(err, http.ErrServerClosed) {
		return err
	}
	return shutdownErr
}
