-- +goose Up
-- +goose StatementBegin
CREATE TABLE performances (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    player_id UUID NOT NULL,
    match_id UUID NOT NULL,
    match_date DATE NOT NULL,
    minutes_played INTEGER NOT NULL CHECK (minutes_played >= 0 AND minutes_played <= 130),
    goals INTEGER NOT NULL CHECK (goals >= 0),
    assists INTEGER NOT NULL CHECK (assists >= 0),
    passes_completed INTEGER NOT NULL CHECK (passes_completed >= 0),
    passes_attempted INTEGER NOT NULL CHECK (passes_attempted >= passes_completed),
    key_passes INTEGER NOT NULL DEFAULT 0 CHECK (key_passes >= 0),
    tackles INTEGER NOT NULL CHECK (tackles >= 0),
    interceptions INTEGER NOT NULL CHECK (interceptions >= 0),
    clearances INTEGER NOT NULL CHECK (clearances >= 0),
    shots INTEGER NOT NULL DEFAULT 0 CHECK (shots >= 0),
    shots_on_target INTEGER NOT NULL DEFAULT 0 CHECK (shots_on_target >= 0 AND shots_on_target <= shots),
    yellow_cards INTEGER NOT NULL DEFAULT 0 CHECK (yellow_cards >= 0 AND yellow_cards <= 2),
    red_cards INTEGER NOT NULL DEFAULT 0 CHECK (red_cards >= 0 AND red_cards <= 1),
    created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    CONSTRAINT uq_performances_player_match UNIQUE (player_id, match_id)
);

CREATE INDEX idx_performances_player_date ON performances (player_id, match_date);
CREATE INDEX idx_performances_match ON performances (match_id);
CREATE INDEX idx_performances_date ON performances (match_date);
-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
DROP TABLE IF EXISTS performances;
-- +goose StatementEnd
