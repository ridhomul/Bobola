//go:build integration

package audit

import (
	"context"
	"os"
	"testing"

	"github.com/jackc/pgx/v5/pgxpool"
)

func TestPostgresRecorderAppendOnly(t *testing.T) {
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

	recorder := NewPostgresRecorder(pool)
	event := Event{
		ActorSubject: "user_audit_test",
		ActorRole:    "admin",
		Action:       "test.event",
		ResourceType: "test",
		ResourceID:   "00000000-0000-4000-8000-000000000000",
		RequestID:    "audit-integration",
		Outcome:      "success",
	}
	if err := recorder.Record(ctx, event); err != nil {
		t.Fatalf("record event: %v", err)
	}

	var count int
	if err := pool.QueryRow(ctx,
		`SELECT count(*) FROM audit_events WHERE request_id = $1`,
		event.RequestID,
	).Scan(&count); err != nil {
		t.Fatalf("count events: %v", err)
	}
	if count != 1 {
		t.Fatalf("event count = %d, want 1", count)
	}

	if _, err := pool.Exec(ctx,
		`UPDATE audit_events SET outcome = 'failure' WHERE request_id = $1`,
		event.RequestID,
	); err == nil {
		t.Fatal("UPDATE audit_events succeeded, want append-only error")
	}

	if _, err := pool.Exec(ctx,
		`DELETE FROM audit_events WHERE request_id = $1`,
		event.RequestID,
	); err == nil {
		t.Fatal("DELETE audit_events succeeded, want append-only error")
	}
}
