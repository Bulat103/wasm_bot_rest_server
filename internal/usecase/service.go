package usecase

import (
    "context"

    "github.com/Bulat103/wasm_bot_rest_server/internal/domain"
)

// Repository defines the minimal interface that the usecase layer requires.
// This is the 'port' the adapters must implement.
type Repository interface {
    Create(ctx context.Context, it *domain.Item) error
    GetByID(ctx context.Context, id int64) (*domain.Item, error)
    List(ctx context.Context) ([]*domain.Item, error)
    Update(ctx context.Context, it *domain.Item) error
    Delete(ctx context.Context, id int64) error
}

// Service implements application use-cases and depends on the Repository port.
type Service struct {
    repo Repository
}

func NewService(r Repository) *Service {
    return &Service{repo: r}
}

func (s *Service) CreateItem(ctx context.Context, it *domain.Item) error {
    return s.repo.Create(ctx, it)
}

func (s *Service) GetItem(ctx context.Context, id int64) (*domain.Item, error) {
    return s.repo.GetByID(ctx, id)
}

func (s *Service) ListItems(ctx context.Context) ([]*domain.Item, error) {
    return s.repo.List(ctx)
}

func (s *Service) UpdateItem(ctx context.Context, it *domain.Item) error {
    return s.repo.Update(ctx, it)
}

func (s *Service) DeleteItem(ctx context.Context, id int64) error {
    return s.repo.Delete(ctx, id)
}
