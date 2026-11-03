//go:build integration

package match

import (
	"context"
	"os"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgxpool"
)

func integrationRepository(t *testing.T) (*PostgresRepository, *pgxpool.Pool) {
	t.Helper()

	dsn := os.Getenv("TEST_DATABASE_URL")
	if dsn == "" {
		t.Skip("TEST_DATABASE_URL is not set")
	}

	ctx := context.Background()
	pool, err := pgxpool.New(ctx, dsn)
	if err != nil {
		t.Fatalf("open test database: %v", err)
	}
	t.Cleanup(pool.Close)

	if err := pool.Ping(ctx); err != nil {
		t.Fatalf("ping test database: %v", err)
	}

	return NewPostgresRepository(pool), pool
}

func TestPostgresRepositoryLifecycle(t *testing.T) {
	repository, pool := integrationRepository(t)
	ctx := context.Background()

	id := uuid.New()
	venue := "Integration Ground"
	input := Match{
		ID:          id,
		Opponent:    "Integration Test Opponent",
		Competition: "Integration Cup",
		MatchDate:   time.Date(2026, 10, 1, 0, 0, 0, 0, time.UTC),
		Venue:       &venue,
		HomeAway:    Home,
		Status:      StatusScheduled,
	}

	created, err := repository.Create(ctx, input)
	if err != nil {
		t.Fatalf("create match: %v", err)
	}
	t.Cleanup(func() {
		_, _ = pool.Exec(context.Background(), `DELETE FROM matches WHERE id = $1::uuid`, id.String())
	})

	if created.ID != id {
		t.Errorf("id = %s, want %s", created.ID, id)
	}
	if created.CreatedAt.IsZero() || created.UpdatedAt.IsZero() {
		t.Error("timestamps are zero")
	}

	list, err := repository.List(ctx, ListFilter{
		Query: "Integration Test Opponent",
		Limit: 10,
		Sort:  "-match_date",
	})
	if err != nil {
		t.Fatalf("list matches: %v", err)
	}
	if list.Total < 1 {
		t.Errorf("total = %d, want at least 1", list.Total)
	}

	goalsFor := 2
	goalsAgainst := 1
	created.Status = StatusCompleted
	created.GoalsFor = &goalsFor
	created.GoalsAgainst = &goalsAgainst
	updated, err := repository.Update(ctx, created)
	if err != nil {
		t.Fatalf("update match: %v", err)
	}
	if updated.Status != StatusCompleted {
		t.Errorf("status = %q", updated.Status)
	}
	if updated.GoalsFor == nil || *updated.GoalsFor != goalsFor {
		t.Errorf("goals_for = %v", updated.GoalsFor)
	}

	reference, err := repository.GetReference(ctx, id)
	if err != nil {
		t.Fatalf("get reference: %v", err)
	}
	if reference.ID != id {
		t.Errorf("reference id = %s, want %s", reference.ID, id)
	}
}
