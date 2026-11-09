//go:build integration

package contract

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
	id := uuid.New()
	now := time.Now().UTC()
	extensionMonths := 12
	deadline := time.Date(2027, time.May, 31, 0, 0, 0, 0, time.UTC)
	terms := "Synthetic renewal terms for integration testing."

	input := Contract{
		ID:                          id,
		PlayerID:                    playerID,
		StartDate:                   time.Date(2025, time.July, 1, 0, 0, 0, 0, time.UTC),
		EndDate:                     time.Date(2027, time.June, 30, 0, 0, 0, 0, time.UTC),
		SalaryAmount:                "5000000.00",
		SalaryCurrency:              "IDR",
		SalaryPeriod:                SalaryPeriodMonthly,
		ContractStatus:              ContractStatusDraft,
		RenewalOptionType:           RenewalOptionClub,
		RenewalExtensionMonths:      &extensionMonths,
		RenewalNotificationDeadline: &deadline,
		RenewalTerms:                &terms,
		CreatedAt:                   now,
		UpdatedAt:                   now,
	}

	created, err := repository.Create(ctx, input)
	if err != nil {
		t.Fatalf("create contract: %v", err)
	}
	t.Cleanup(func() {
		_, _ = pool.Exec(context.Background(), `DELETE FROM contracts WHERE player_id = $1::uuid`, playerID.String())
	})

	if created.ID != id {
		t.Errorf("id = %s, want %s", created.ID, id)
	}
	if created.SalaryAmount != "5000000.00" {
		t.Errorf("salary_amount = %q, want 5000000.00", created.SalaryAmount)
	}

	found, err := repository.GetByID(ctx, id)
	if err != nil {
		t.Fatalf("get contract: %v", err)
	}
	if found.RenewalOptionType != RenewalOptionClub {
		t.Errorf("renewal_option_type = %q, want %q", found.RenewalOptionType, RenewalOptionClub)
	}

	list, err := repository.List(ctx, ListFilter{PlayerID: &playerID, Limit: 10})
	if err != nil {
		t.Fatalf("list contracts: %v", err)
	}
	if list.Total != 1 || len(list.Contracts) != 1 {
		t.Fatalf("list total = %d, items = %d, want 1", list.Total, len(list.Contracts))
	}

	found.ContractStatus = ContractStatusActive
	active, err := repository.Update(ctx, found)
	if err != nil {
		t.Fatalf("activate contract: %v", err)
	}
	if active.ContractStatus != ContractStatusActive {
		t.Errorf("contract_status = %q, want %q", active.ContractStatus, ContractStatusActive)
	}

	second := input
	second.ID = uuid.New()
	second.ContractStatus = ContractStatusActive
	if _, err := repository.Create(ctx, second); !errors.Is(err, ErrActiveConflict) {
		t.Errorf("second active contract error = %v, want %v", err, ErrActiveConflict)
	}
}
