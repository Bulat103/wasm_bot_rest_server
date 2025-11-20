//go:build migrate

package app

import (
	"errors"
	"log/slog"
	"os"
	"time"

	"github.com/Bulat103/wasm_bot_rest_server/config"
	"github.com/golang-migrate/migrate/v4"

	// migrate tools
	_ "github.com/golang-migrate/migrate/v4/database/postgres"
	_ "github.com/golang-migrate/migrate/v4/source/file"
)

const (
	_defaultAttempts = 20
	_defaultTimeout  = time.Second
)

func init() {
	cfg := config.MustLoad()

	log := slog.New(slog.NewTextHandler(os.Stdout, &slog.HandlerOptions{Level: slog.LevelDebug}))
	log = log.With(slog.String("env", cfg.Env))

	log.Info("initializing server with migrations", slog.String("address", cfg.Address))
	log.Debug("logger debug mode enabled")

	var (
		attempts = _defaultAttempts
		err      error
		m        *migrate.Migrate
	)

	db_url := cfg.DatabaseURL

	for attempts > 0 {
		m, err = migrate.New("file://migrations", db_url)
		if err == nil {
			break
		}

		log.Info("Migrate: postgres is trying to connect, attempts left: %d", attempts)
		time.Sleep(_defaultTimeout)
		attempts--
	}

	if err != nil {
		log.Error("Migrate: postgres connect error: %s", err)
	}

	err = m.Up()
	defer m.Close()
	if err != nil && !errors.Is(err, migrate.ErrNoChange) {
		log.Error("Migrate: up error: %s", err)
	}

	if errors.Is(err, migrate.ErrNoChange) {
		log.Info("Migrate: no change")
		return
	}

	log.Info("Migrate: up success")
}
