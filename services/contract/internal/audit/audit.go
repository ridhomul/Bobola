// Package audit records append-only security events.
package audit

import (
	"context"
	"fmt"

	"github.com/jackc/pgx/v5/pgxpool"
)

// Event is one append-only audit record. It deliberately has no free-form
// metadata so sensitive fields cannot be copied into the audit log.
type Event struct {
	ActorSubject string
	ActorRole    string
	Action       string
	ResourceType string
	ResourceID   string
	RequestID    string
	Outcome      string
}

// Recorder writes audit events.
type Recorder interface {
	Record(ctx context.Context, event Event) error
}

// PostgresRecorder writes audit events to the service's own database.
type PostgresRecorder struct {
	pool *pgxpool.Pool
}

// NewPostgresRecorder creates a recorder backed by the service pool.
func NewPostgresRecorder(pool *pgxpool.Pool) *PostgresRecorder {
	return &PostgresRecorder{pool: pool}
}

// Record inserts one append-only audit event.
func (r *PostgresRecorder) Record(ctx context.Context, event Event) error {
	_, err := r.pool.Exec(ctx, `
		INSERT INTO audit_events (
			actor_subject, actor_role, action, resource_type,
			resource_id, request_id, outcome
		) VALUES ($1, $2, $3, $4, $5, $6, $7)`,
		event.ActorSubject,
		event.ActorRole,
		event.Action,
		event.ResourceType,
		event.ResourceID,
		event.RequestID,
		event.Outcome,
	)
	if err != nil {
		return fmt.Errorf("record audit event: %w", err)
	}
	return nil
}
