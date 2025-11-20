// Package app configures and runs application.
package app

import (
	"context"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/Bulat103/wasm_bot_rest_server/config"
	"github.com/Bulat103/wasm_bot_rest_server/internal/adapter/postgres"
	"github.com/go-chi/chi/v5"
)

// Run creates objects via constructors.
func Run(cfg *config.Config) { //nolint: gocyclo,cyclop,funlen,gocritic,nolintlint

	pg, err := postgres.New(cfg.DatabaseURL, postgres.MaxPoolSize(int(cfg.MaxPoolSize)))
	if err != nil {
		slog.Error("failed to connect to DB", "err", err)
		return
	}
	defer pg.Close()

	interrupt := make(chan os.Signal, 1)
	signal.Notify(interrupt, os.Interrupt, syscall.SIGTERM)

	router := chi.NewRouter()

	srv := &http.Server{
		Addr:         cfg.Address,
		Handler:      router,
		ReadTimeout:  cfg.HTTPServer.Timeout,
		WriteTimeout: cfg.HTTPServer.Timeout,
		IdleTimeout:  cfg.HTTPServer.IdleTimeout,
	}

	go func() {
		if err := srv.ListenAndServe(); err != nil {
			slog.Error("failed to start server")
		}
	}()

	slog.Info("server started")
	<-interrupt
	slog.Info("stopping server")

	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	if err := srv.Shutdown(ctx); err != nil {
		slog.Error("failed to stop server", "err", err)
		return
	}

	slog.Info("server stopped")
}
