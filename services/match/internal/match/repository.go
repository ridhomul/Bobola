package match

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"
	"github.com/jackc/pgx/v5/pgxpool"
)

const matchColumns = `id::text, opponent, competition, match_date, venue,
	home_away, match_status, goals_for, goals_against, created_at, updated_at`

// PostgresRepository reads and writes match data in the Match database.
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
	var matchDate time.Time

	err := r.pool.QueryRow(ctx,
		`SELECT id::text, match_date FROM matches WHERE id = $1::uuid`,
		id.String(),
	).Scan(&found, &matchDate)

	if errors.Is(err, pgx.ErrNoRows) {
		return Reference{}, ErrNotFound
	}
	if err != nil {
		return Reference{}, fmt.Errorf("query match reference: %w", err)
	}

	return Reference{ID: id, MatchDate: matchDate}, nil
}

// GetByID returns a match by id.
func (r *PostgresRepository) GetByID(ctx context.Context, id uuid.UUID) (Match, error) {
	row := r.pool.QueryRow(ctx,
		`SELECT `+matchColumns+` FROM matches WHERE id = $1::uuid`,
		id.String(),
	)
	match, err := scanMatch(row)
	if errors.Is(err, pgx.ErrNoRows) {
		return Match{}, ErrNotFound
	}
	if err != nil {
		return Match{}, fmt.Errorf("query match: %w", err)
	}
	return match, nil
}

// Create inserts a match and returns the stored row.
func (r *PostgresRepository) Create(ctx context.Context, match Match) (Match, error) {
	row := r.pool.QueryRow(ctx,
		`INSERT INTO matches (
			id, opponent, competition, match_date, venue, home_away,
			match_status, goals_for, goals_against
		) VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9)
		RETURNING `+matchColumns,
		match.ID.String(),
		match.Opponent,
		match.Competition,
		dateOnly(match.MatchDate),
		valueOrNil(match.Venue),
		string(match.HomeAway),
		string(match.Status),
		valueOrNil(match.GoalsFor),
		valueOrNil(match.GoalsAgainst),
	)

	created, err := scanMatch(row)
	if err != nil {
		return Match{}, fmt.Errorf("create match: %w", err)
	}
	return created, nil
}

// Update replaces all mutable match fields and returns the stored row.
func (r *PostgresRepository) Update(ctx context.Context, match Match) (Match, error) {
	row := r.pool.QueryRow(ctx,
		`UPDATE matches SET
			opponent = $2,
			competition = $3,
			match_date = $4,
			venue = $5,
			home_away = $6,
			match_status = $7,
			goals_for = $8,
			goals_against = $9,
			updated_at = now()
		WHERE id = $1::uuid
		RETURNING `+matchColumns,
		match.ID.String(),
		match.Opponent,
		match.Competition,
		dateOnly(match.MatchDate),
		valueOrNil(match.Venue),
		string(match.HomeAway),
		string(match.Status),
		valueOrNil(match.GoalsFor),
		valueOrNil(match.GoalsAgainst),
	)

	updated, err := scanMatch(row)
	if errors.Is(err, pgx.ErrNoRows) {
		return Match{}, ErrNotFound
	}
	if err != nil {
		return Match{}, fmt.Errorf("update match: %w", err)
	}
	return updated, nil
}

// List returns a page of matches and the total matching count.
func (r *PostgresRepository) List(ctx context.Context, filter ListFilter) (ListResult, error) {
	where := []string{}
	args := []any{}

	if filter.Query != "" {
		args = append(args, "%"+filter.Query+"%")
		where = append(where, fmt.Sprintf(
			"(opponent ILIKE $%d OR competition ILIKE $%d)",
			len(args), len(args),
		))
	}
	if filter.Status != nil {
		args = append(args, string(*filter.Status))
		where = append(where, fmt.Sprintf("match_status = $%d", len(args)))
	}
	if filter.HomeAway != nil {
		args = append(args, string(*filter.HomeAway))
		where = append(where, fmt.Sprintf("home_away = $%d", len(args)))
	}
	if filter.From != nil {
		args = append(args, dateOnly(*filter.From))
		where = append(where, fmt.Sprintf("match_date >= $%d", len(args)))
	}
	if filter.To != nil {
		args = append(args, dateOnly(*filter.To))
		where = append(where, fmt.Sprintf("match_date <= $%d", len(args)))
	}

	whereSQL := ""
	if len(where) > 0 {
		whereSQL = " WHERE " + strings.Join(where, " AND ")
	}

	var total int
	if err := r.pool.QueryRow(ctx,
		"SELECT count(*) FROM matches"+whereSQL,
		args...,
	).Scan(&total); err != nil {
		return ListResult{}, fmt.Errorf("count matches: %w", err)
	}

	listArgs := append(append([]any{}, args...), filter.Limit, filter.Offset)
	query := fmt.Sprintf(
		"SELECT %s FROM matches%s ORDER BY %s LIMIT $%d OFFSET $%d",
		matchColumns,
		whereSQL,
		matchSortClause(filter.Sort),
		len(args)+1,
		len(args)+2,
	)

	rows, err := r.pool.Query(ctx, query, listArgs...)
	if err != nil {
		return ListResult{}, fmt.Errorf("query matches: %w", err)
	}
	defer rows.Close()

	matches := []Match{}
	for rows.Next() {
		match, scanErr := scanMatch(rows)
		if scanErr != nil {
			return ListResult{}, fmt.Errorf("scan match: %w", scanErr)
		}
		matches = append(matches, match)
	}
	if err := rows.Err(); err != nil {
		return ListResult{}, fmt.Errorf("iterate matches: %w", err)
	}

	return ListResult{Matches: matches, Total: total}, nil
}

func scanMatch(row pgx.Row) (Match, error) {
	var (
		match        Match
		id           string
		venue        pgtype.Text
		homeAway     string
		status       string
		goalsFor     pgtype.Int4
		goalsAgainst pgtype.Int4
	)

	if err := row.Scan(
		&id,
		&match.Opponent,
		&match.Competition,
		&match.MatchDate,
		&venue,
		&homeAway,
		&status,
		&goalsFor,
		&goalsAgainst,
		&match.CreatedAt,
		&match.UpdatedAt,
	); err != nil {
		return Match{}, err
	}

	parsedID, err := uuid.Parse(id)
	if err != nil {
		return Match{}, fmt.Errorf("parse match id: %w", err)
	}
	match.ID = parsedID
	match.HomeAway = HomeAway(homeAway)
	match.Status = Status(status)

	if venue.Valid {
		value := venue.String
		match.Venue = &value
	}
	if goalsFor.Valid {
		value := int(goalsFor.Int32)
		match.GoalsFor = &value
	}
	if goalsAgainst.Valid {
		value := int(goalsAgainst.Int32)
		match.GoalsAgainst = &value
	}

	return match, nil
}

func matchSortClause(sort string) string {
	direction := "ASC"
	field := sort
	if strings.HasPrefix(field, "-") {
		direction = "DESC"
		field = strings.TrimPrefix(field, "-")
	}

	column := "match_date"
	switch field {
	case "match_date", "opponent", "competition", "created_at", "updated_at":
		column = field
	default:
		direction = "DESC"
	}

	return fmt.Sprintf("%s %s, id ASC", column, direction)
}

func valueOrNil[T any](value *T) any {
	if value == nil {
		return nil
	}
	return *value
}
