package player

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

// PostgresRepository reads player data from the Player database.
type PostgresRepository struct {
	pool *pgxpool.Pool
}

// NewPostgresRepository creates a repository backed by the given pool.
func NewPostgresRepository(pool *pgxpool.Pool) *PostgresRepository {
	return &PostgresRepository{pool: pool}
}

// GetReference returns the reference data for a player. The query uses the
// caller's UUID and selects only archived_at, so no unrelated fields leave the
// database.
func (r *PostgresRepository) GetReference(ctx context.Context, id uuid.UUID) (Reference, error) {
	var archivedAt *time.Time

	err := r.pool.QueryRow(ctx,
		`SELECT archived_at FROM players WHERE id = $1::uuid`,
		id.String(),
	).Scan(&archivedAt)

	if errors.Is(err, pgx.ErrNoRows) {
		return Reference{}, ErrNotFound
	}
	if err != nil {
		return Reference{}, fmt.Errorf("query player reference: %w", err)
	}

	return Reference{ID: id, Archived: archivedAt != nil}, nil
}
