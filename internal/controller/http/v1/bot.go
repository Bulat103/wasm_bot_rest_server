package v1

import (
	"encoding/json"
	"net/http"

	"log/slog"

	"github.com/Bulat103/wasm_bot_rest_server/internal/usecase"
	"github.com/go-chi/chi/v5"
)

type BotRoutes struct {
	uc *usecase.BotUseCase
	l  *slog.Logger
}

func NewBotRoutes(r chi.Router, uc *usecase.BotUseCase, l *slog.Logger) {
	br := &BotRoutes{
		uc: uc,
		l:  l,
	}

	r.Route("/bots", func(r chi.Router) {
		r.Get("/", br.list)
	})
}

func (h *BotRoutes) list(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	bots, err := h.uc.ListBots(ctx)
	if err != nil {
		h.l.Error("list bots", "err", err)
		http.Error(w, http.StatusText(http.StatusInternalServerError), http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	if err := json.NewEncoder(w).Encode(bots); err != nil {
		h.l.Error("encode bots", "err", err)
	}
}
