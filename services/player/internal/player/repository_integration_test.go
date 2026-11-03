//go:build integration

package player

import (
	"context"
	"errors"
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
	input := Player{
		ID:                id,
		FullName:          "Integration Test Player",
		DateOfBirth:       time.Date(2001, 2, 3, 0, 0, 0, 0, time.UTC),
		Nationality:       "ID",
		Position:          PositionMidfielder,
		DominantFoot:      FootRight,
		CurrentClubStatus: StatusActive,
	}

	created, err := repository.Create(ctx, input)
	if err != nil {
		t.Fatalf("create player: %v", err)
	}
	t.Cleanup(func() {
		_, _ = pool.Exec(context.Background(), `DELETE FROM players WHERE id = $1::uuid`, id.String())
	})

	if created.ID != id {
		t.Errorf("id = %s, want %s", created.ID, id)
	}
	if created.CreatedAt.IsZero() || created.UpdatedAt.IsZero() {
		t.Error("timestamps are zero")
	}

	created.FullName = "Integration Test Player Updated"
	created.CurrentClubStatus = StatusLoanedOut
	updated, err := repository.Update(ctx, created)
	if err != nil {
		t.Fatalf("update player: %v", err)
	}
	if updated.FullName != "Integration Test Player Updated" {
		t.Errorf("full name = %q", updated.FullName)
	}
	if updated.CurrentClubStatus != StatusLoanedOut {
		t.Errorf("status = %q", updated.CurrentClubStatus)
	}

	list, err := repository.List(ctx, ListFilter{
		Query:    "Integration Test Player Updated",
		Archived: "all",
		Limit:    10,
		Sort:     "full_name",
	})
	if err != nil {
		t.Fatalf("list players: %v", err)
	}
	if list.Total < 1 {
		t.Errorf("total = %d, want at least 1", list.Total)
	}

	archived, err := repository.Archive(ctx, id)
	if err != nil {
		t.Fatalf("archive player: %v", err)
	}
	if archived.ArchivedAt == nil {
		t.Error("archived_at is nil")
	}

	reference, err := repository.GetReference(ctx, id)
	if err != nil {
		t.Fatalf("get reference: %v", err)
	}
	if !reference.Archived {
		t.Error("reference archived = false, want true")
	}
}

func TestPostgresRepositoryJerseyConflict(t *testing.T) {
	repository, pool := integrationRepository(t)
	ctx := context.Background()

	jersey := 76
	first := Player{
		ID:                uuid.New(),
		FullName:          "Integration Jersey One",
		DateOfBirth:       time.Date(2000, 1, 1, 0, 0, 0, 0, time.UTC),
		Nationality:       "ID",
		Position:          PositionForward,
		DominantFoot:      FootRight,
		JerseyNumber:      &jersey,
		CurrentClubStatus: StatusActive,
	}
	second := first
	second.ID = uuid.New()
	second.FullName = "Integration Jersey Two"

	if _, err := repository.Create(ctx, first); err != nil {
		t.Fatalf("create first player: %v", err)
	}
	t.Cleanup(func() {
		_, _ = pool.Exec(context.Background(), `DELETE FROM players WHERE id IN ($1::uuid, $2::uuid)`,
			first.ID.String(), second.ID.String())
	})

	_, err := repository.Create(ctx, second)
	if !errors.Is(err, ErrJerseyConflict) {
		t.Fatalf("error = %v, want ErrJerseyConflict", err)
	}
}
