package contract

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgxpool"
)

const contractColumns = `id::text, player_id::text, start_date, end_date,
	salary_amount::text, salary_currency, salary_period, contract_status,
	renewal_option_type, renewal_extension_months, renewal_notification_deadline,
	renewal_terms, created_at, updated_at`

// PostgresRepository reads and writes contracts in PostgreSQL.
type PostgresRepository struct {
	pool *pgxpool.Pool
}

// NewPostgresRepository creates a PostgresRepository backed by the given connection pool.
func NewPostgresRepository(pool *pgxpool.Pool) *PostgresRepository {
	return &PostgresRepository{pool: pool}
}

// GetByID returns a single contract by its UUID.
func (r *PostgresRepository) GetByID(ctx context.Context, id uuid.UUID) (Contract, error) {
	row := r.pool.QueryRow(ctx,
		`SELECT `+contractColumns+` FROM contracts WHERE id = $1::uuid`,
		id.String(),
	)

	item, err := scanContract(row)
	if errors.Is(err, pgx.ErrNoRows) {
		return Contract{}, ErrNotFound
	}
	if err != nil {
		return Contract{}, fmt.Errorf("query contract: %w", err)
	}
	return item, nil
}

// Create inserts a contract and returns the stored row.
func (r *PostgresRepository) Create(ctx context.Context, c Contract) (Contract, error) {
	var deadline *time.Time
	if c.RenewalNotificationDeadline != nil {
		d := dateOnly(*c.RenewalNotificationDeadline)
		deadline = &d
	}

	row := r.pool.QueryRow(ctx,
		`INSERT INTO contracts (
			id, player_id, start_date, end_date,
			salary_amount, salary_currency, salary_period, contract_status,
			renewal_option_type, renewal_extension_months, renewal_notification_deadline,
			renewal_terms, created_at, updated_at
		) VALUES (
			$1, $2, $3, $4,
			$5::numeric, $6, $7, $8,
			$9, $10, $11,
			$12, $13, $14
		) RETURNING `+contractColumns,
		c.ID.String(),
		c.PlayerID.String(),
		dateOnly(c.StartDate),
		dateOnly(c.EndDate),
		c.SalaryAmount,
		c.SalaryCurrency,
		string(c.SalaryPeriod),
		string(c.ContractStatus),
		string(c.RenewalOptionType),
		c.RenewalExtensionMonths,
		deadline,
		c.RenewalTerms,
		c.CreatedAt,
		c.UpdatedAt,
	)

	created, err := scanContract(row)
	if err != nil {
		var pgErr *pgconn.PgError
		if errors.As(err, &pgErr) && pgErr.Code == "23505" {
			return Contract{}, ErrActiveConflict
		}
		return Contract{}, fmt.Errorf("create contract: %w", err)
	}
	return created, nil
}

// Update replaces mutable contract fields and returns the updated row.
func (r *PostgresRepository) Update(ctx context.Context, c Contract) (Contract, error) {
	var deadline *time.Time
	if c.RenewalNotificationDeadline != nil {
		d := dateOnly(*c.RenewalNotificationDeadline)
		deadline = &d
	}

	row := r.pool.QueryRow(ctx,
		`UPDATE contracts SET
			start_date = $2,
			end_date = $3,
			salary_amount = $4::numeric,
			salary_currency = $5,
			salary_period = $6,
			contract_status = $7,
			renewal_option_type = $8,
			renewal_extension_months = $9,
			renewal_notification_deadline = $10,
			renewal_terms = $11,
			updated_at = now()
		WHERE id = $1::uuid
		RETURNING `+contractColumns,
		c.ID.String(),
		dateOnly(c.StartDate),
		dateOnly(c.EndDate),
		c.SalaryAmount,
		c.SalaryCurrency,
		string(c.SalaryPeriod),
		string(c.ContractStatus),
		string(c.RenewalOptionType),
		c.RenewalExtensionMonths,
		deadline,
		c.RenewalTerms,
	)

	updated, err := scanContract(row)
	if errors.Is(err, pgx.ErrNoRows) {
		return Contract{}, ErrNotFound
	}
	if err != nil {
		var pgErr *pgconn.PgError
		if errors.As(err, &pgErr) && pgErr.Code == "23505" {
			return Contract{}, ErrActiveConflict
		}
		return Contract{}, fmt.Errorf("update contract: %w", err)
	}
	return updated, nil
}

// List returns a page of contracts matching the filter.
func (r *PostgresRepository) List(ctx context.Context, filter ListFilter) (ListResult, error) {
	var (
		whereClauses []string
		args         []any
		argIndex     = 1
	)

	if filter.PlayerID != nil {
		whereClauses = append(whereClauses, fmt.Sprintf("player_id = $%d::uuid", argIndex))
		args = append(args, filter.PlayerID.String())
		argIndex++
	}

	if filter.ContractStatus != nil {
		whereClauses = append(whereClauses, fmt.Sprintf("contract_status = $%d", argIndex))
		args = append(args, string(*filter.ContractStatus))
		argIndex++
	}

	if filter.From != nil {
		whereClauses = append(whereClauses, fmt.Sprintf("start_date >= $%d", argIndex))
		args = append(args, dateOnly(*filter.From))
		argIndex++
	}

	if filter.To != nil {
		whereClauses = append(whereClauses, fmt.Sprintf("end_date <= $%d", argIndex))
		args = append(args, dateOnly(*filter.To))
		argIndex++
	}

	whereClause := ""
	if len(whereClauses) > 0 {
		whereClause = "WHERE " + strings.Join(whereClauses, " AND ")
	}

	countQuery := "SELECT count(*) FROM contracts " + whereClause
	var total int
	if err := r.pool.QueryRow(ctx, countQuery, args...).Scan(&total); err != nil {
		return ListResult{}, fmt.Errorf("count contracts: %w", err)
	}

	orderBy := "ORDER BY start_date DESC"
	switch filter.Sort {
	case "start_date":
		orderBy = "ORDER BY start_date ASC"
	case "-start_date":
		orderBy = "ORDER BY start_date DESC"
	case "end_date":
		orderBy = "ORDER BY end_date ASC"
	case "-end_date":
		orderBy = "ORDER BY end_date DESC"
	case "created_at":
		orderBy = "ORDER BY created_at ASC"
	case "-created_at":
		orderBy = "ORDER BY created_at DESC"
	}

	limit := filter.Limit
	if limit <= 0 {
		limit = 50
	}
	offset := filter.Offset
	if offset < 0 {
		offset = 0
	}

	query := fmt.Sprintf(
		"SELECT %s FROM contracts %s %s LIMIT $%d OFFSET $%d",
		contractColumns,
		whereClause,
		orderBy,
		argIndex,
		argIndex+1,
	)
	args = append(args, limit, offset)

	rows, err := r.pool.Query(ctx, query, args...)
	if err != nil {
		return ListResult{}, fmt.Errorf("list contracts: %w", err)
	}
	defer rows.Close()

	var items []Contract
	for rows.Next() {
		item, err := scanContract(rows)
		if err != nil {
			return ListResult{}, fmt.Errorf("scan contract row: %w", err)
		}
		items = append(items, item)
	}
	if err := rows.Err(); err != nil {
		return ListResult{}, fmt.Errorf("iterate contracts: %w", err)
	}

	return ListResult{
		Contracts: items,
		Total:     total,
	}, nil
}

type rowScanner interface {
	Scan(dest ...any) error
}

func scanContract(s rowScanner) (Contract, error) {
	var (
		idStr        string
		playerIDStr  string
		startDate    time.Time
		endDate      time.Time
		salaryAmount string
		currency     string
		period       string
		status       string
		renewalType  string
		extensionMos *int
		deadline     *time.Time
		terms        *string
		createdAt    time.Time
		updatedAt    time.Time
	)

	err := s.Scan(
		&idStr,
		&playerIDStr,
		&startDate,
		&endDate,
		&salaryAmount,
		&currency,
		&period,
		&status,
		&renewalType,
		&extensionMos,
		&deadline,
		&terms,
		&createdAt,
		&updatedAt,
	)
	if err != nil {
		return Contract{}, err
	}

	id, err := uuid.Parse(idStr)
	if err != nil {
		return Contract{}, fmt.Errorf("parse id uuid: %w", err)
	}

	playerID, err := uuid.Parse(playerIDStr)
	if err != nil {
		return Contract{}, fmt.Errorf("parse player_id uuid: %w", err)
	}

	return Contract{
		ID:                          id,
		PlayerID:                    playerID,
		StartDate:                   startDate,
		EndDate:                     endDate,
		SalaryAmount:                salaryAmount,
		SalaryCurrency:              currency,
		SalaryPeriod:                SalaryPeriod(period),
		ContractStatus:              ContractStatus(status),
		RenewalOptionType:           RenewalOptionType(renewalType),
		RenewalExtensionMonths:      extensionMos,
		RenewalNotificationDeadline: deadline,
		RenewalTerms:                terms,
		CreatedAt:                   createdAt,
		UpdatedAt:                   updatedAt,
	}, nil
}
