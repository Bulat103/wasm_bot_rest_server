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
	httpRouter "github.com/Bulat103/wasm_bot_rest_server/internal/controller/http"
	"github.com/Bulat103/wasm_bot_rest_server/internal/repo/persistent"
	"github.com/Bulat103/wasm_bot_rest_server/internal/usecase"
	"github.com/Bulat103/wasm_bot_rest_server/pkg/postgres"
)

// Run creates objects via constructors.
func Run(cfg *config.Config, l *slog.Logger) {

	pg, err := postgres.New(cfg.DatabaseURL, postgres.MaxPoolSize(int(cfg.MaxPoolSize)))
	if err != nil {
		slog.Error("failed to connect to DB", "err", err)
		return
	}
	defer pg.Close()

	interrupt := make(chan os.Signal, 1)
	signal.Notify(interrupt, os.Interrupt, syscall.SIGTERM)

	botRepo := persistent.NewBotRepo(pg)
	botUC := usecase.NewBotUseCase(botRepo)

	router := httpRouter.NewRouter(botUC, l)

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
