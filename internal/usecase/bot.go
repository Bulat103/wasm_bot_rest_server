package usecase

import (
	"context"

	"github.com/Bulat103/wasm_bot_rest_server/internal/entity"
)

type BotRepository interface {
	List(ctx context.Context) ([]entity.Bot, error)
}

type BotUseCase struct {
	repo BotRepository
}

func NewBotUseCase(r BotRepository) *BotUseCase {
	return &BotUseCase{repo: r}
}

func (uc *BotUseCase) ListBots(ctx context.Context) ([]entity.Bot, error) {
	return uc.repo.List(ctx)
}
