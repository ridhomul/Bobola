package performance

import (
	"context"
	"errors"
	"fmt"
	"strings"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgxpool"
)

const performanceColumns = `id::text, player_id::text, match_id::text, match_date,
	minutes_played, goals, assists, passes_completed, passes_attempted, key_passes,
	tackles, interceptions, clearances, shots, shots_on_target, yellow_cards, red_cards,
	created_at, updated_at`

// PostgresRepository reads and writes performance records in PostgreSQL.
type PostgresRepository struct {
	pool *pgxpool.Pool
}

// NewPostgresRepository creates a PostgresRepository backed by the given connection pool.
func NewPostgresRepository(pool *pgxpool.Pool) *PostgresRepository {
	return &PostgresRepository{pool: pool}
}

// GetByID returns a single performance record by its UUID.
func (r *PostgresRepository) GetByID(ctx context.Context, id uuid.UUID) (Performance, error) {
	row := r.pool.QueryRow(ctx,
		`SELECT `+performanceColumns+` FROM performances WHERE id = $1::uuid`,
		id.String(),
	)

	item, err := scanPerformance(row)
	if errors.Is(err, pgx.ErrNoRows) {
		return Performance{}, ErrNotFound
	}
	if err != nil {
		return Performance{}, fmt.Errorf("query performance: %w", err)
	}
	return item, nil
}

// Create inserts a performance record and returns the created record.
func (r *PostgresRepository) Create(ctx context.Context, p Performance) (Performance, error) {
	row := r.pool.QueryRow(ctx,
		`INSERT INTO performances (
			id, player_id, match_id, match_date,
			minutes_played, goals, assists,
			passes_completed, passes_attempted, key_passes,
			tackles, interceptions, clearances,
			shots, shots_on_target, yellow_cards, red_cards,
			created_at, updated_at
		) VALUES (
			$1, $2, $3, $4,
			$5, $6, $7,
			$8, $9, $10,
			$11, $12, $13,
			$14, $15, $16, $17,
			$18, $19
		) RETURNING `+performanceColumns,
		p.ID.String(),
		p.PlayerID.String(),
		p.MatchID.String(),
		dateOnly(p.MatchDate),
		p.MinutesPlayed,
		p.Goals,
		p.Assists,
		p.PassesCompleted,
		p.PassesAttempted,
		p.KeyPasses,
		p.Tackles,
		p.Interceptions,
		p.Clearances,
		p.Shots,
		p.ShotsOnTarget,
		p.YellowCards,
		p.RedCards,
		p.CreatedAt,
		p.UpdatedAt,
	)

	created, err := scanPerformance(row)
	if err != nil {
		var pgErr *pgconn.PgError
		if errors.As(err, &pgErr) && pgErr.Code == "23505" {
			return Performance{}, ErrDuplicateMatch
		}
		return Performance{}, fmt.Errorf("create performance: %w", err)
	}
	return created, nil
}

// List returns a page of performance records and the total matching count.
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
	if filter.MatchID != nil {
		clauses = append(clauses, fmt.Sprintf("match_id = %s::uuid", setParam(filter.MatchID.String())))
	}
	if filter.From != nil {
		clauses = append(clauses, fmt.Sprintf("match_date >= %s", setParam(dateOnly(*filter.From))))
	}
	if filter.To != nil {
		clauses = append(clauses, fmt.Sprintf("match_date <= %s", setParam(dateOnly(*filter.To))))
	}

	where := strings.Join(clauses, " AND ")

	countQuery := fmt.Sprintf("SELECT COUNT(*) FROM performances WHERE %s", where)
	var total int
	if err := r.pool.QueryRow(ctx, countQuery, args...).Scan(&total); err != nil {
		return ListResult{}, fmt.Errorf("count performances: %w", err)
	}

	orderClause := buildOrderClause(filter.Sort)

	limitParam := setParam(filter.Limit)
	offsetParam := setParam(filter.Offset)

	query := fmt.Sprintf(`SELECT %s FROM performances WHERE %s %s LIMIT %s OFFSET %s`,
		performanceColumns, where, orderClause, limitParam, offsetParam)

	rows, err := r.pool.Query(ctx, query, args...)
	if err != nil {
		return ListResult{}, fmt.Errorf("query performances list: %w", err)
	}
	defer rows.Close()

	var items []Performance
	for rows.Next() {
		item, err := scanPerformance(rows)
		if err != nil {
			return ListResult{}, fmt.Errorf("scan performance row: %w", err)
		}
		items = append(items, item)
	}

	if err := rows.Err(); err != nil {
		return ListResult{}, fmt.Errorf("iterate performance rows: %w", err)
	}

	return ListResult{
		Performances: items,
		Total:        total,
	}, nil
}

// Summary calculates aggregated metrics for a player, optionally filtered by date range.
func (r *PostgresRepository) Summary(ctx context.Context, filter SummaryFilter) (SummaryResult, error) {
	clauses := []string{"player_id = $1::uuid"}
	args := []any{filter.PlayerID.String()}

	if filter.From != nil {
		args = append(args, dateOnly(*filter.From))
		clauses = append(clauses, fmt.Sprintf("match_date >= $%d", len(args)))
	}
	if filter.To != nil {
		args = append(args, dateOnly(*filter.To))
		clauses = append(clauses, fmt.Sprintf("match_date <= $%d", len(args)))
	}

	where := strings.Join(clauses, " AND ")

	query := fmt.Sprintf(`
		SELECT
			COUNT(*),
			COALESCE(SUM(minutes_played), 0),
			COALESCE(SUM(goals), 0),
			COALESCE(SUM(assists), 0),
			COALESCE(SUM(passes_completed), 0),
			COALESCE(SUM(passes_attempted), 0),
			COALESCE(SUM(key_passes), 0),
			COALESCE(SUM(tackles), 0),
			COALESCE(SUM(interceptions), 0),
			COALESCE(SUM(clearances), 0),
			COALESCE(SUM(shots), 0),
			COALESCE(SUM(shots_on_target), 0),
			COALESCE(SUM(yellow_cards), 0),
			COALESCE(SUM(red_cards), 0)
		FROM performances
		WHERE %s
	`, where)

	var res SummaryResult
	res.PlayerID = filter.PlayerID

	err := r.pool.QueryRow(ctx, query, args...).Scan(
		&res.MatchesPlayed,
		&res.TotalMinutesPlayed,
		&res.TotalGoals,
		&res.TotalAssists,
		&res.TotalPassesCompleted,
		&res.TotalPassesAttempted,
		&res.TotalKeyPasses,
		&res.TotalTackles,
		&res.TotalInterceptions,
		&res.TotalClearances,
		&res.TotalShots,
		&res.TotalShotsOnTarget,
		&res.TotalYellowCards,
		&res.TotalRedCards,
	)
	if err != nil {
		return SummaryResult{}, fmt.Errorf("calculate summary: %w", err)
	}

	if res.TotalPassesAttempted > 0 {
		res.PassAccuracyPercentage = (float64(res.TotalPassesCompleted) / float64(res.TotalPassesAttempted)) * 100
	}

	return res, nil
}

func scanPerformance(scanner pgx.Row) (Performance, error) {
	var (
		idRaw       string
		playerIDRaw string
		matchIDRaw  string
		p           Performance
	)

	err := scanner.Scan(
		&idRaw,
		&playerIDRaw,
		&matchIDRaw,
		&p.MatchDate,
		&p.MinutesPlayed,
		&p.Goals,
		&p.Assists,
		&p.PassesCompleted,
		&p.PassesAttempted,
		&p.KeyPasses,
		&p.Tackles,
		&p.Interceptions,
		&p.Clearances,
		&p.Shots,
		&p.ShotsOnTarget,
		&p.YellowCards,
		&p.RedCards,
		&p.CreatedAt,
		&p.UpdatedAt,
	)
	if err != nil {
		return Performance{}, err
	}

	id, err := uuid.Parse(idRaw)
	if err != nil {
		return Performance{}, fmt.Errorf("parse id: %w", err)
	}
	p.ID = id

	playerID, err := uuid.Parse(playerIDRaw)
	if err != nil {
		return Performance{}, fmt.Errorf("parse player_id: %w", err)
	}
	p.PlayerID = playerID

	matchID, err := uuid.Parse(matchIDRaw)
	if err != nil {
		return Performance{}, fmt.Errorf("parse match_id: %w", err)
	}
	p.MatchID = matchID

	return p, nil
}

func buildOrderClause(sort string) string {
	switch sort {
	case "match_date":
		return "ORDER BY match_date ASC, id ASC"
	case "-match_date", "":
		return "ORDER BY match_date DESC, id ASC"
	case "minutes_played":
		return "ORDER BY minutes_played ASC, id ASC"
	case "-minutes_played":
		return "ORDER BY minutes_played DESC, id ASC"
	case "goals":
		return "ORDER BY goals ASC, id ASC"
	case "-goals":
		return "ORDER BY goals DESC, id ASC"
	case "assists":
		return "ORDER BY assists ASC, id ASC"
	case "-assists":
		return "ORDER BY assists DESC, id ASC"
	case "created_at":
		return "ORDER BY created_at ASC, id ASC"
	case "-created_at":
		return "ORDER BY created_at DESC, id ASC"
	default:
		return "ORDER BY match_date DESC, id ASC"
	}
}
