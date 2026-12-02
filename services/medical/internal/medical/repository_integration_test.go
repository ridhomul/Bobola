//go:build integration

package medical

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

	playerID := uuid.New()
	id := uuid.New()
	now := time.Now().UTC()
	notes := "Synthetic integration note."

	input := MedicalRecord{
		ID:                   id,
		PlayerID:             playerID,
		InjuryType:           "Synthetic Integration Strain",
		InjuryDate:           datePtr(time.Date(2026, time.September, 1, 0, 0, 0, 0, time.UTC)),
		Diagnosis:            textPtr("Synthetic diagnosis for integration testing"),
		RehabilitationStatus: rehabStatusPtr(RehabInProgress),
		RecoveryStatus:       recoveryStatusPtr(RecoveryRecovering),
		AvailabilityStatus:   AvailabilityDoubtful,
		Source:               SourceClub,
		MedicalNotes:         &notes,
		CreatedAt:            now,
		UpdatedAt:            now,
	}

	created, err := repository.Create(ctx, input)
	if err != nil {
		t.Fatalf("create medical record: %v", err)
	}
	t.Cleanup(func() {
		_, _ = pool.Exec(context.Background(), `DELETE FROM medical_records WHERE player_id = $1::uuid`, playerID.String())
	})

	if created.ID != id {
		t.Errorf("id = %s, want %s", created.ID, id)
	}
	if created.RehabilitationStatus == nil || *created.RehabilitationStatus != RehabInProgress {
		t.Errorf("rehabilitation_status = %v, want %q", created.RehabilitationStatus, RehabInProgress)
	}

	found, err := repository.GetByID(ctx, id)
	if err != nil {
		t.Fatalf("get medical record: %v", err)
	}
	if found.MedicalNotes == nil || *found.MedicalNotes != notes {
		t.Errorf("medical_notes = %v, want %q", found.MedicalNotes, notes)
	}

	doubtful := AvailabilityDoubtful
	list, err := repository.List(ctx, ListFilter{
		PlayerID:           &playerID,
		AvailabilityStatus: &doubtful,
		Limit:              10,
		Sort:               "-injury_date",
	})
	if err != nil {
		t.Fatalf("list medical records: %v", err)
	}
	if list.Total != 1 || len(list.Records) != 1 {
		t.Fatalf("list total = %d, items = %d, want 1", list.Total, len(list.Records))
	}

	updatedNotes := "Synthetic updated integration note."
	found.RehabilitationStatus = rehabStatusPtr(RehabCompleted)
	found.RecoveryStatus = recoveryStatusPtr(RecoveryFullyRecovered)
	found.AvailabilityStatus = AvailabilityAvailable
	found.MedicalNotes = &updatedNotes

	updated, err := repository.Update(ctx, found)
	if err != nil {
		t.Fatalf("update medical record: %v", err)
	}
	if updated.RehabilitationStatus == nil || *updated.RehabilitationStatus != RehabCompleted {
		t.Errorf("rehabilitation_status = %v, want %q", updated.RehabilitationStatus, RehabCompleted)
	}
	if updated.MedicalNotes == nil || *updated.MedicalNotes != updatedNotes {
		t.Errorf("medical_notes = %v, want %q", updated.MedicalNotes, updatedNotes)
	}
}

func datePtr(t time.Time) *time.Time { return &t }

func textPtr(s string) *string { return &s }

func rehabStatusPtr(s RehabilitationStatus) *RehabilitationStatus { return &s }

func recoveryStatusPtr(s RecoveryStatus) *RecoveryStatus { return &s }
