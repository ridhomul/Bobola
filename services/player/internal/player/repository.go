package player

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgtype"
	"github.com/jackc/pgx/v5/pgxpool"
)

const playerColumns = `id::text, full_name, date_of_birth, nationality,
	position, dominant_foot, height_cm, weight_kg::float8, jersey_number,
	current_club_status, archived_at, profile_photo_path, created_at, updated_at`

// PostgresRepository reads and writes player data in the Player database.
type PostgresRepository struct {
	pool *pgxpool.Pool
}

// NewPostgresRepository creates a repository backed by the given pool.
func NewPostgresRepository(pool *pgxpool.Pool) *PostgresRepository {
	return &PostgresRepository{pool: pool}
}

// GetReference returns the reference data for a player. The query selects only
// archived_at, so no unrelated fields leave the database.
func (r *PostgresRepository) GetReference(ctx context.Context, id uuid.UUID) (Reference, error) {
	var archivedAt *time.Time

	err := r.pool.QueryRow(ctx,
		`SELECT archived_at FROM players WHERE id = $1::uuid`,
		id.String(),
	).Scan(&archivedAt)

	if errors.Is(err, pgx.ErrNoRows) {
		return Reference{}, ErrNotFound
	}
	if err != nil {
		return Reference{}, fmt.Errorf("query player reference: %w", err)
	}

	return Reference{ID: id, Archived: archivedAt != nil}, nil
}

// GetByID returns a player by id.
func (r *PostgresRepository) GetByID(ctx context.Context, id uuid.UUID) (Player, error) {
	row := r.pool.QueryRow(ctx,
		`SELECT `+playerColumns+` FROM players WHERE id = $1::uuid`,
		id.String(),
	)
	player, err := scanPlayer(row)
	if errors.Is(err, pgx.ErrNoRows) {
		return Player{}, ErrNotFound
	}
	if err != nil {
		return Player{}, fmt.Errorf("query player: %w", err)
	}
	return player, nil
}

// Create inserts a player and returns the stored row.
func (r *PostgresRepository) Create(ctx context.Context, player Player) (Player, error) {
	row := r.pool.QueryRow(ctx,
		`INSERT INTO players (
			id, full_name, date_of_birth, nationality, position, dominant_foot,
			height_cm, weight_kg, jersey_number, current_club_status
		) VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10)
		RETURNING `+playerColumns,
		player.ID.String(),
		player.FullName,
		dateOnly(player.DateOfBirth),
		player.Nationality,
		string(player.Position),
		string(player.DominantFoot),
		valueOrNil(player.HeightCM),
		valueOrNil(player.WeightKG),
		valueOrNil(player.JerseyNumber),
		string(player.CurrentClubStatus),
	)

	created, err := scanPlayer(row)
	if err != nil {
		return Player{}, mapWriteError(err)
	}
	return created, nil
}

// Update replaces all mutable player fields and returns the stored row.
func (r *PostgresRepository) Update(ctx context.Context, player Player) (Player, error) {
	row := r.pool.QueryRow(ctx,
		`UPDATE players SET
			full_name = $2,
			date_of_birth = $3,
			nationality = $4,
			position = $5,
			dominant_foot = $6,
			height_cm = $7,
			weight_kg = $8,
			jersey_number = $9,
			current_club_status = $10,
			updated_at = now()
		WHERE id = $1::uuid
		RETURNING `+playerColumns,
		player.ID.String(),
		player.FullName,
		dateOnly(player.DateOfBirth),
		player.Nationality,
		string(player.Position),
		string(player.DominantFoot),
		valueOrNil(player.HeightCM),
		valueOrNil(player.WeightKG),
		valueOrNil(player.JerseyNumber),
		string(player.CurrentClubStatus),
	)

	updated, err := scanPlayer(row)
	if errors.Is(err, pgx.ErrNoRows) {
		return Player{}, ErrNotFound
	}
	if err != nil {
		return Player{}, mapWriteError(err)
	}
	return updated, nil
}

// Archive sets archived_at. It is idempotent and never deletes the row.
func (r *PostgresRepository) Archive(ctx context.Context, id uuid.UUID) (Player, error) {
	row := r.pool.QueryRow(ctx,
		`UPDATE players SET archived_at = now(), updated_at = now()
		WHERE id = $1::uuid AND archived_at IS NULL
		RETURNING `+playerColumns,
		id.String(),
	)

	archived, err := scanPlayer(row)
	if errors.Is(err, pgx.ErrNoRows) {
		current, getErr := r.GetByID(ctx, id)
		if getErr != nil {
			return Player{}, getErr
		}
		return current, nil
	}
	if err != nil {
		return Player{}, fmt.Errorf("archive player: %w", err)
	}
	return archived, nil
}

// SetProfilePhoto stores the filename of the player's current photo.
func (r *PostgresRepository) SetProfilePhoto(ctx context.Context, id uuid.UUID, path string) (Player, error) {
	row := r.pool.QueryRow(ctx,
		`UPDATE players SET profile_photo_path = $2, updated_at = now()
		WHERE id = $1::uuid
		RETURNING `+playerColumns,
		id.String(),
		path,
	)

	updated, err := scanPlayer(row)
	if errors.Is(err, pgx.ErrNoRows) {
		return Player{}, ErrNotFound
	}
	if err != nil {
		return Player{}, fmt.Errorf("set profile photo: %w", err)
	}
	return updated, nil
}

// ClearProfilePhoto removes the player's photo reference.
func (r *PostgresRepository) ClearProfilePhoto(ctx context.Context, id uuid.UUID) (Player, error) {
	row := r.pool.QueryRow(ctx,
		`UPDATE players SET profile_photo_path = NULL, updated_at = now()
		WHERE id = $1::uuid
		RETURNING `+playerColumns,
		id.String(),
	)

	updated, err := scanPlayer(row)
	if errors.Is(err, pgx.ErrNoRows) {
		return Player{}, ErrNotFound
	}
	if err != nil {
		return Player{}, fmt.Errorf("clear profile photo: %w", err)
	}
	return updated, nil
}

// List returns a page of players and the total matching count.
func (r *PostgresRepository) List(ctx context.Context, filter ListFilter) (ListResult, error) {
	where := []string{}
	args := []any{}

	if filter.Query != "" {
		args = append(args, "%"+filter.Query+"%")
		where = append(where, fmt.Sprintf("full_name ILIKE $%d", len(args)))
	}
	if filter.Position != nil {
		args = append(args, string(*filter.Position))
		where = append(where, fmt.Sprintf("position = $%d", len(args)))
	}
	if filter.ClubStatus != nil {
		args = append(args, string(*filter.ClubStatus))
		where = append(where, fmt.Sprintf("current_club_status = $%d", len(args)))
	}

	switch filter.Archived {
	case "true":
		where = append(where, "archived_at IS NOT NULL")
	case "all":
	default:
		where = append(where, "archived_at IS NULL")
	}

	whereSQL := ""
	if len(where) > 0 {
		whereSQL = " WHERE " + strings.Join(where, " AND ")
	}

	var total int
	if err := r.pool.QueryRow(ctx,
		"SELECT count(*) FROM players"+whereSQL,
		args...,
	).Scan(&total); err != nil {
		return ListResult{}, fmt.Errorf("count players: %w", err)
	}

	listArgs := append(append([]any{}, args...), filter.Limit, filter.Offset)
	query := fmt.Sprintf(
		"SELECT %s FROM players%s ORDER BY %s LIMIT $%d OFFSET $%d",
		playerColumns,
		whereSQL,
		sortClause(filter.Sort),
		len(args)+1,
		len(args)+2,
	)

	rows, err := r.pool.Query(ctx, query, listArgs...)
	if err != nil {
		return ListResult{}, fmt.Errorf("query players: %w", err)
	}
	defer rows.Close()

	players := []Player{}
	for rows.Next() {
		player, scanErr := scanPlayer(rows)
		if scanErr != nil {
			return ListResult{}, fmt.Errorf("scan player: %w", scanErr)
		}
		players = append(players, player)
	}
	if err := rows.Err(); err != nil {
		return ListResult{}, fmt.Errorf("iterate players: %w", err)
	}

	return ListResult{Players: players, Total: total}, nil
}

func scanPlayer(row pgx.Row) (Player, error) {
	var (
		player           Player
		id               string
		position         string
		dominantFoot     string
		clubStatus       string
		heightCM         pgtype.Int4
		weightKG         pgtype.Float8
		jerseyNumber     pgtype.Int4
		archivedAt       pgtype.Timestamptz
		profilePhotoPath pgtype.Text
	)

	if err := row.Scan(
		&id,
		&player.FullName,
		&player.DateOfBirth,
		&player.Nationality,
		&position,
		&dominantFoot,
		&heightCM,
		&weightKG,
		&jerseyNumber,
		&clubStatus,
		&archivedAt,
		&profilePhotoPath,
		&player.CreatedAt,
		&player.UpdatedAt,
	); err != nil {
		return Player{}, err
	}

	parsedID, err := uuid.Parse(id)
	if err != nil {
		return Player{}, fmt.Errorf("parse player id: %w", err)
	}
	player.ID = parsedID
	player.Position = Position(position)
	player.DominantFoot = DominantFoot(dominantFoot)
	player.CurrentClubStatus = ClubStatus(clubStatus)

	if heightCM.Valid {
		value := int(heightCM.Int32)
		player.HeightCM = &value
	}
	if weightKG.Valid {
		value := weightKG.Float64
		player.WeightKG = &value
	}
	if jerseyNumber.Valid {
		value := int(jerseyNumber.Int32)
		player.JerseyNumber = &value
	}
	if archivedAt.Valid {
		value := archivedAt.Time
		player.ArchivedAt = &value
	}
	if profilePhotoPath.Valid {
		value := profilePhotoPath.String
		player.ProfilePhotoPath = &value
	}

	return player, nil
}

func sortClause(sort string) string {
	direction := "ASC"
	field := sort
	if strings.HasPrefix(field, "-") {
		direction = "DESC"
		field = strings.TrimPrefix(field, "-")
	}

	column := "full_name"
	switch field {
	case "full_name", "date_of_birth", "jersey_number", "created_at", "updated_at":
		column = field
	default:
		direction = "ASC"
	}

	if column == "jersey_number" {
		return fmt.Sprintf("%s %s NULLS LAST, id ASC", column, direction)
	}
	return fmt.Sprintf("%s %s, id ASC", column, direction)
}

func mapWriteError(err error) error {
	var pgErr *pgconn.PgError
	if errors.As(err, &pgErr) &&
		pgErr.Code == "23505" &&
		pgErr.ConstraintName == "players_jersey_number_active_uniq" {
		return ErrJerseyConflict
	}
	return fmt.Errorf("write player: %w", err)
}

func valueOrNil[T any](value *T) any {
	if value == nil {
		return nil
	}
	return *value
}
