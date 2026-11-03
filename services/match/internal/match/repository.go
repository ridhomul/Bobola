package match

import (
	"context"
	"errors"
	"fmt"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

// PostgresRepository reads match data from the Match database.
type PostgresRepository struct {
	pool *pgxpool.Pool
}

// NewPostgresRepository creates a repository backed by the given pool.
func NewPostgresRepository(pool *pgxpool.Pool) *PostgresRepository {
	return &PostgresRepository{pool: pool}
}

// GetReference returns the reference data for a match.
func (r *PostgresRepository) GetReference(ctx context.Context, id uuid.UUID) (Reference, error) {
	var found string

	err := r.pool.QueryRow(ctx,
		`SELECT id::text FROM matches WHERE id = $1::uuid`,
		id.String(),
	).Scan(&found)

	if errors.Is(err, pgx.ErrNoRows) {
		return Reference{}, ErrNotFound
	}
	if err != nil {
		return Reference{}, fmt.Errorf("query match reference: %w", err)
	}

	return Reference{ID: id}, nil
}
