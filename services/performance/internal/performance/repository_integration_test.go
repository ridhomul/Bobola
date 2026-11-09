//go:build integration

package performance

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

	playerID := uuid.New()
	matchID := uuid.New()
	id := uuid.New()
	now := time.Now().UTC()

	input := Performance{
		ID:              id,
		PlayerID:        playerID,
		MatchID:         matchID,
		MatchDate:       time.Date(2026, time.August, 10, 0, 0, 0, 0, time.UTC),
		MinutesPlayed:   90,
		Goals:           2,
		Assists:         1,
		PassesCompleted: 40,
		PassesAttempted: 50,
		KeyPasses:       3,
		Tackles:         4,
		Interceptions:   2,
		Clearances:      1,
		Shots:           5,
		ShotsOnTarget:   3,
		YellowCards:     0,
		RedCards:        0,
		CreatedAt:       now,
		UpdatedAt:       now,
	}

	created, err := repository.Create(ctx, input)
	if err != nil {
		t.Fatalf("create performance: %v", err)
	}
	t.Cleanup(func() {
		_, _ = pool.Exec(context.Background(), `DELETE FROM performances WHERE player_id = $1::uuid`, playerID.String())
	})

	if created.ID != id {
		t.Errorf("id = %s, want %s", created.ID, id)
	}
	if created.PassAccuracyPercentage() != 80 {
		t.Errorf("pass accuracy = %v, want 80", created.PassAccuracyPercentage())
	}

	found, err := repository.GetByID(ctx, id)
	if err != nil {
		t.Fatalf("get performance: %v", err)
	}
	if found.MatchDate.Format("2006-01-02") != "2026-08-10" {
		t.Errorf("match_date = %s, want 2026-08-10", found.MatchDate.Format("2006-01-02"))
	}

	list, err := repository.List(ctx, ListFilter{
		PlayerID: &playerID,
		MatchID:  &matchID,
		Limit:    10,
		Sort:     "-match_date",
	})
	if err != nil {
		t.Fatalf("list performances: %v", err)
	}
	if list.Total != 1 || len(list.Performances) != 1 {
		t.Fatalf("list total = %d, items = %d, want 1", list.Total, len(list.Performances))
	}

	summary, err := repository.Summary(ctx, SummaryFilter{PlayerID: playerID})
	if err != nil {
		t.Fatalf("summarize performances: %v", err)
	}
	if summary.MatchesPlayed != 1 || summary.TotalGoals != 2 || summary.TotalAssists != 1 {
		t.Errorf("unexpected summary: %+v", summary)
	}

	duplicate := input
	duplicate.ID = uuid.New()
	if _, err := repository.Create(ctx, duplicate); !errors.Is(err, ErrDuplicateMatch) {
		t.Errorf("duplicate create error = %v, want %v", err, ErrDuplicateMatch)
	}
}
