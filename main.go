package main

import (
	"log/slog"
	"os"

	"github.com/Bulat103/wasm_bot_rest_server/config"
	"github.com/Bulat103/wasm_bot_rest_server/internal/app"
)

func main() {
	cfg := config.MustLoad()

	log := slog.New(slog.NewTextHandler(os.Stdout, &slog.HandlerOptions{Level: slog.LevelDebug}))
	log = log.With(slog.String("env", cfg.Env))

	log.Info("initializing server", slog.String("address", cfg.Address))
	log.Debug("logger debug mode enabled")

	app.Run(cfg, log)
}
