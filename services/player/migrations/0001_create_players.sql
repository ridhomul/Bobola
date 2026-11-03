-- +goose Up
CREATE TABLE players (
    id uuid PRIMARY KEY,
    full_name text NOT NULL,
    date_of_birth date NOT NULL,
    nationality char(2) NOT NULL,
    position text NOT NULL,
    dominant_foot text NOT NULL,
    height_cm integer,
    weight_kg numeric(4,1),
    jersey_number integer,
    current_club_status text NOT NULL DEFAULT 'active',
    archived_at timestamptz,
    created_at timestamptz NOT NULL DEFAULT now(),
    updated_at timestamptz NOT NULL DEFAULT now(),
    CONSTRAINT players_full_name_length
        CHECK (char_length(btrim(full_name)) BETWEEN 1 AND 200),
    CONSTRAINT players_date_of_birth_min
        CHECK (date_of_birth >= DATE '1900-01-01'),
    CONSTRAINT players_nationality_format
        CHECK (nationality ~ '^[A-Z]{2}$'),
    CONSTRAINT players_position_valid
        CHECK (position IN ('goalkeeper', 'defender', 'midfielder', 'forward')),
    CONSTRAINT players_dominant_foot_valid
        CHECK (dominant_foot IN ('left', 'right', 'both')),
    CONSTRAINT players_height_cm_range
        CHECK (height_cm IS NULL OR height_cm BETWEEN 100 AND 250),
    CONSTRAINT players_weight_kg_range
        CHECK (weight_kg IS NULL OR weight_kg BETWEEN 20.0 AND 250.0),
    CONSTRAINT players_jersey_number_range
        CHECK (jersey_number IS NULL OR jersey_number BETWEEN 1 AND 99),
    CONSTRAINT players_club_status_valid
        CHECK (current_club_status IN ('active', 'loaned_out', 'suspended', 'retired', 'released'))
);

-- A jersey number is unique among active players only. Archived players keep
-- their historical number and do not block reuse.
CREATE UNIQUE INDEX players_jersey_number_active_uniq
    ON players (jersey_number)
    WHERE jersey_number IS NOT NULL AND archived_at IS NULL;

CREATE INDEX players_archived_at_idx ON players (archived_at);

-- +goose Down
DROP TABLE players;
