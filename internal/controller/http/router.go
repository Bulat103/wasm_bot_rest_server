package http

import (
	"log/slog"

	v1 "github.com/Bulat103/wasm_bot_rest_server/internal/controller/http/v1"
	"github.com/Bulat103/wasm_bot_rest_server/internal/usecase"
	"github.com/go-chi/chi/middleware"
	"github.com/go-chi/chi/v5"
	"github.com/go-chi/cors"
)

func NewRouter(botUC *usecase.BotUseCase,
	l *slog.Logger) *chi.Mux {

	r := chi.NewRouter()

	r.Use(cors.Handler(cors.Options{
		AllowedOrigins:   []string{"*"},
		AllowedMethods:   []string{"GET", "POST", "PUT", "DELETE", "OPTIONS"},
		AllowedHeaders:   []string{"Accept", "Authorization", "Content-Type", "X-CSRF-Token"},
		ExposedHeaders:   []string{"Link"},
		AllowCredentials: true,
		MaxAge:           300,
	}))

	r.Use(middleware.RequestID)
	r.Use(middleware.Logger)
	r.Use(middleware.Recoverer)
	r.Use(middleware.URLFormat)

	apiV1 := chi.NewRouter()
	v1.NewBotRoutes(apiV1, botUC, l)

	r.Mount("/v1", apiV1)
	defer l.Info("роутер стартанул")

	return r
}
