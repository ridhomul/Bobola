-- +goose Up
-- +goose StatementBegin
CREATE TABLE medical_records (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    player_id UUID NOT NULL,
    injury_type TEXT NOT NULL,
    injury_date DATE NOT NULL,
    diagnosis TEXT NOT NULL,
    rehabilitation_status TEXT NOT NULL,
    recovery_status TEXT NOT NULL,
    availability_status TEXT NOT NULL,
    medical_notes TEXT,
    created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    CONSTRAINT chk_rehabilitation_status CHECK (
        rehabilitation_status IN ('not_required', 'not_started', 'in_progress', 'completed')
    ),
    CONSTRAINT chk_recovery_status CHECK (
        recovery_status IN ('diagnosed', 'under_treatment', 'recovering', 'fully_recovered')
    ),
    CONSTRAINT chk_availability_status CHECK (
        availability_status IN ('available', 'doubtful', 'unavailable')
    ),
    CONSTRAINT chk_injury_type_len CHECK (
        length(trim(injury_type)) > 0 AND length(trim(injury_type)) <= 100
    ),
    CONSTRAINT chk_diagnosis_len CHECK (
        length(trim(diagnosis)) > 0 AND length(trim(diagnosis)) <= 500
    ),
    CONSTRAINT chk_medical_notes_len CHECK (
        medical_notes IS NULL OR length(medical_notes) <= 2000
    )
);

CREATE INDEX idx_medical_player_date ON medical_records (player_id, injury_date DESC);
CREATE INDEX idx_medical_availability ON medical_records (player_id, availability_status);
CREATE INDEX idx_medical_recovery ON medical_records (recovery_status);
-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
DROP TABLE IF EXISTS medical_records;
-- +goose StatementEnd
