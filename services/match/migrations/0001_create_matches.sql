-- +goose Up
CREATE TABLE matches (
    id uuid PRIMARY KEY,
    opponent text NOT NULL,
    competition text NOT NULL,
    match_date date NOT NULL,
    venue text,
    home_away text NOT NULL,
    match_status text NOT NULL DEFAULT 'scheduled',
    goals_for integer,
    goals_against integer,
    created_at timestamptz NOT NULL DEFAULT now(),
    updated_at timestamptz NOT NULL DEFAULT now(),
    CONSTRAINT matches_opponent_length
        CHECK (char_length(btrim(opponent)) BETWEEN 1 AND 120),
    CONSTRAINT matches_competition_length
        CHECK (char_length(btrim(competition)) BETWEEN 1 AND 120),
    CONSTRAINT matches_venue_length
        CHECK (venue IS NULL OR char_length(btrim(venue)) BETWEEN 1 AND 200),
    CONSTRAINT matches_match_date_min
        CHECK (match_date >= DATE '1900-01-01'),
    CONSTRAINT matches_home_away_valid
        CHECK (home_away IN ('home', 'away')),
    CONSTRAINT matches_status_valid
        CHECK (match_status IN ('scheduled', 'live', 'completed', 'postponed', 'cancelled')),
    CONSTRAINT matches_goals_non_negative
        CHECK ((goals_for IS NULL OR goals_for >= 0)
            AND (goals_against IS NULL OR goals_against >= 0)),
    CONSTRAINT matches_score_state
        CHECK (
            (match_status = 'completed' AND goals_for IS NOT NULL AND goals_against IS NOT NULL)
            OR (match_status <> 'completed' AND goals_for IS NULL AND goals_against IS NULL)
        )
);

CREATE INDEX matches_match_date_idx ON matches (match_date);

-- +goose Down
DROP TABLE matches;
