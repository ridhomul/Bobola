package medical

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

const medicalColumns = `id::text, player_id::text, injury_type, injury_date,
	diagnosis, rehabilitation_status, recovery_status, availability_status,
	medical_notes, source, created_at, updated_at`

// PostgresRepository reads and writes medical records in PostgreSQL.
type PostgresRepository struct {
	pool *pgxpool.Pool
}

// NewPostgresRepository creates a PostgresRepository backed by the given connection pool.
func NewPostgresRepository(pool *pgxpool.Pool) *PostgresRepository {
	return &PostgresRepository{pool: pool}
}

// GetByID returns a single medical record by its UUID.
func (r *PostgresRepository) GetByID(ctx context.Context, id uuid.UUID) (MedicalRecord, error) {
	row := r.pool.QueryRow(ctx,
		`SELECT `+medicalColumns+` FROM medical_records WHERE id = $1::uuid`,
		id.String(),
	)

	item, err := scanMedicalRecord(row)
	if errors.Is(err, pgx.ErrNoRows) {
		return MedicalRecord{}, ErrNotFound
	}
	if err != nil {
		return MedicalRecord{}, fmt.Errorf("query medical record: %w", err)
	}
	return item, nil
}

// Create inserts a medical record and returns the stored row.
func (r *PostgresRepository) Create(ctx context.Context, m MedicalRecord) (MedicalRecord, error) {
	row := r.pool.QueryRow(ctx,
		`INSERT INTO medical_records (
			id, player_id, injury_type, injury_date,
			diagnosis, rehabilitation_status, recovery_status, availability_status,
			medical_notes, source, created_at, updated_at
		) VALUES (
			$1, $2, $3, $4,
			$5, $6, $7, $8,
			$9, $10, $11, $12
		) RETURNING `+medicalColumns,
		m.ID.String(),
		m.PlayerID.String(),
		m.InjuryType,
		nullableDate(m.InjuryDate),
		nullableString(m.Diagnosis),
		nullableStatus(m.RehabilitationStatus),
		nullableStatus(m.RecoveryStatus),
		string(m.AvailabilityStatus),
		m.MedicalNotes,
		string(m.Source),
		m.CreatedAt,
		m.UpdatedAt,
	)

	created, err := scanMedicalRecord(row)
	if err != nil {
		return MedicalRecord{}, fmt.Errorf("create medical record: %w", err)
	}
	return created, nil
}

// Update replaces mutable medical record fields and returns the updated row.
func (r *PostgresRepository) Update(ctx context.Context, m MedicalRecord) (MedicalRecord, error) {
	row := r.pool.QueryRow(ctx,
		`UPDATE medical_records SET
			injury_type = $2,
			injury_date = $3,
			diagnosis = $4,
			rehabilitation_status = $5,
			recovery_status = $6,
			availability_status = $7,
			medical_notes = $8,
			updated_at = now()
		WHERE id = $1::uuid
		RETURNING `+medicalColumns,
		m.ID.String(),
		m.InjuryType,
		nullableDate(m.InjuryDate),
		nullableString(m.Diagnosis),
		nullableStatus(m.RehabilitationStatus),
		nullableStatus(m.RecoveryStatus),
		string(m.AvailabilityStatus),
		m.MedicalNotes,
	)

	updated, err := scanMedicalRecord(row)
	if errors.Is(err, pgx.ErrNoRows) {
		return MedicalRecord{}, ErrNotFound
	}
	if err != nil {
		return MedicalRecord{}, fmt.Errorf("update medical record: %w", err)
	}
	return updated, nil
}

// List returns a page of medical records and the total count matching filters.
func (r *PostgresRepository) List(ctx context.Context, filter ListFilter) (ListResult, error) {
	clauses := []string{"1=1"}
	args := []any{}
	nextParam := func() string {
		args = append(args, nil)
		return fmt.Sprintf("$%d", len(args))
	}
	setParam := func(val any) string {
		p := nextParam()
		args[len(args)-1] = val
		return p
	}

	if filter.PlayerID != nil {
		clauses = append(clauses, fmt.Sprintf("player_id = %s::uuid", setParam(filter.PlayerID.String())))
	}
	if filter.AvailabilityStatus != nil {
		clauses = append(clauses, fmt.Sprintf("availability_status = %s", setParam(string(*filter.AvailabilityStatus))))
	}
	if filter.RehabilitationStatus != nil {
		clauses = append(clauses, fmt.Sprintf("rehabilitation_status = %s", setParam(string(*filter.RehabilitationStatus))))
	}
	if filter.RecoveryStatus != nil {
		clauses = append(clauses, fmt.Sprintf("recovery_status = %s", setParam(string(*filter.RecoveryStatus))))
	}
	if filter.From != nil {
		clauses = append(clauses, fmt.Sprintf("injury_date >= %s", setParam(dateOnly(*filter.From))))
	}
	if filter.To != nil {
		clauses = append(clauses, fmt.Sprintf("injury_date <= %s", setParam(dateOnly(*filter.To))))
	}

	where := strings.Join(clauses, " AND ")

	countQuery := fmt.Sprintf("SELECT COUNT(*) FROM medical_records WHERE %s", where)
	var total int
	if err := r.pool.QueryRow(ctx, countQuery, args...).Scan(&total); err != nil {
		return ListResult{}, fmt.Errorf("count medical records: %w", err)
	}

	orderClause := buildOrderClause(filter.Sort)

	limitParam := setParam(filter.Limit)
	offsetParam := setParam(filter.Offset)

	query := fmt.Sprintf(`SELECT %s FROM medical_records WHERE %s %s LIMIT %s OFFSET %s`,
		medicalColumns, where, orderClause, limitParam, offsetParam)

	rows, err := r.pool.Query(ctx, query, args...)
	if err != nil {
		return ListResult{}, fmt.Errorf("query medical records: %w", err)
	}
	defer rows.Close()

	var items []MedicalRecord
	for rows.Next() {
		item, err := scanMedicalRecord(rows)
		if err != nil {
			return ListResult{}, fmt.Errorf("scan medical record: %w", err)
		}
		items = append(items, item)
	}

	if err := rows.Err(); err != nil {
		return ListResult{}, fmt.Errorf("iterate medical records: %w", err)
	}

	return ListResult{
		Records: items,
		Total:   total,
	}, nil
}

func scanMedicalRecord(scanner pgx.Row) (MedicalRecord, error) {
	var (
		idRaw       string
		playerIDRaw string
		injuryDate  *time.Time
		diagnosis   *string
		rehabRaw    *string
		recoveryRaw *string
		availRaw    string
		sourceRaw   string
		m           MedicalRecord
	)

	err := scanner.Scan(
		&idRaw,
		&playerIDRaw,
		&m.InjuryType,
		&injuryDate,
		&diagnosis,
		&rehabRaw,
		&recoveryRaw,
		&availRaw,
		&m.MedicalNotes,
		&sourceRaw,
		&m.CreatedAt,
		&m.UpdatedAt,
	)
	if err != nil {
		return MedicalRecord{}, err
	}

	id, err := uuid.Parse(idRaw)
	if err != nil {
		return MedicalRecord{}, fmt.Errorf("parse id: %w", err)
	}
	m.ID = id

	playerID, err := uuid.Parse(playerIDRaw)
	if err != nil {
		return MedicalRecord{}, fmt.Errorf("parse player_id: %w", err)
	}
	m.PlayerID = playerID

	m.InjuryDate = injuryDate
	m.Diagnosis = diagnosis
	if rehabRaw != nil {
		status := RehabilitationStatus(*rehabRaw)
		m.RehabilitationStatus = &status
	}
	if recoveryRaw != nil {
		status := RecoveryStatus(*recoveryRaw)
		m.RecoveryStatus = &status
	}
	m.AvailabilityStatus = AvailabilityStatus(availRaw)
	m.Source = Source(sourceRaw)

	return m, nil
}

// nullableDate converts an optional injury date for the driver. A provider
// record has no date, so NULL is meaningful here and must not become the zero
// time, which PostgreSQL would store as a real date in year 1.
func nullableDate(value *time.Time) any {
	if value == nil {
		return nil
	}
	return dateOnly(*value)
}

// nullableString passes an optional text field through unchanged.
func nullableString(value *string) any {
	if value == nil {
		return nil
	}
	return *value
}

// nullableStatus passes an optional status enum through as text.
func nullableStatus[T ~string](value *T) any {
	if value == nil {
		return nil
	}
	return string(*value)
}

func buildOrderClause(sort string) string {
	switch sort {
	case "injury_date":
		return "ORDER BY injury_date ASC, id ASC"
	case "-injury_date", "":
		return "ORDER BY injury_date DESC, id ASC"
	case "created_at":
		return "ORDER BY created_at ASC, id ASC"
	case "-created_at":
		return "ORDER BY created_at DESC, id ASC"
	default:
		return "ORDER BY injury_date DESC, id ASC"
	}
}
