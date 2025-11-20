package persistent

import (
	"context"
	"fmt"

	"github.com/Bulat103/wasm_bot_rest_server/internal/entity"
	"github.com/Bulat103/wasm_bot_rest_server/pkg/postgres"
	"github.com/Masterminds/squirrel"
)

type BotRepo struct {
	db  *postgres.Postgres
	psq squirrel.StatementBuilderType
}

func NewBotRepo(db *postgres.Postgres) *BotRepo {
	return &BotRepo{
		db:  db,
		psq: squirrel.StatementBuilder.PlaceholderFormat(squirrel.Dollar),
	}
}

func (r *BotRepo) List(ctx context.Context) ([]entity.Bot, error) {
	sb := r.psq.
		Select(
			"id",
			"name",
			"description",
			"status",
			"owner_id",
			"creator_id",
			"created_at",
			"updated_at",
		).
		From("bots")
		// ToDo переписать с логгером
	query, args, err := sb.ToSql()
	if err != nil {
		return nil, fmt.Errorf("bot list to sql: %w", err)
	}

	rows, err := r.db.Pool.Query(ctx, query, args...)
	if err != nil {
		return nil, fmt.Errorf("bot list query: %w", err)
	}
	defer rows.Close()

	var bots []entity.Bot

	for rows.Next() {
		var b entity.Bot
		if err := rows.Scan(
			&b.ID,
			&b.Name,
			&b.Description,
			&b.Status,
			&b.OwnerID,
			&b.CreatorID,
			&b.CreatedAt,
			&b.UpdatedAt,
		); err != nil {
			return nil, fmt.Errorf("bot list scan: %w", err)
		}
		bots = append(bots, b)
	}

	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("bot list rows err: %w", err)
	}

	return bots, nil
}
