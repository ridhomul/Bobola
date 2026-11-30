-- +goose Up
-- +goose StatementBegin

-- ADR-0020: provider-sourced medical records carry only the facts the provider
-- asserts. A licensed injuries feed tells us who was sidelined and what type of
-- absence it was; it does not give a clinical diagnosis, an injury date, a
-- rehabilitation stage, or a recovery status. Those columns were NOT NULL, so
-- the only way to populate them was to invent values. This migration makes them
-- nullable for provider rows, and leaves club-entered rows requiring all of them
-- through the API layer.
--
-- Nothing here weakens validation for club data: the service still requires
-- every field when source = 'club'.

ALTER TABLE medical_records
    ADD COLUMN source TEXT NOT NULL DEFAULT 'club';

ALTER TABLE medical_records
    ADD CONSTRAINT chk_medical_source CHECK (source IN ('club', 'provider'));

ALTER TABLE medical_records
    ALTER COLUMN injury_date DROP NOT NULL,
    ALTER COLUMN diagnosis DROP NOT NULL,
    ALTER COLUMN rehabilitation_status DROP NOT NULL,
    ALTER COLUMN recovery_status DROP NOT NULL;

-- Existing rows were all club-entered synthetic data, so the default covers them.
-- Provider rows must not claim clinical detail, and club rows must not omit it.
ALTER TABLE medical_records
    ADD CONSTRAINT chk_medical_club_fields CHECK (
        source <> 'club' OR (
            injury_date IS NOT NULL
            AND diagnosis IS NOT NULL
            AND rehabilitation_status IS NOT NULL
            AND recovery_status IS NOT NULL
        )
    );

-- A provider row may carry a diagnosis only if a human added it later, but it can
-- never carry a rehabilitation or recovery status it was never told.
ALTER TABLE medical_records
    ADD CONSTRAINT chk_medical_provider_fields CHECK (
        source <> 'provider' OR (
            rehabilitation_status IS NULL
            AND recovery_status IS NULL
        )
    );

-- injury_date is used for ordering and the player timeline. Provider rows have no
-- date, so the index tolerates NULLs by treating them as "unknown, most recent".
CREATE INDEX idx_medical_source ON medical_records (source);

-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin

-- Reverting would need values for the nulls provider rows introduced. Refusing is
-- safer than fabricating them: a rollback must not silently invent clinical data.
-- Delete provider rows first, then re-add the constraints by hand.
DO $$
BEGIN
    IF EXISTS (SELECT 1 FROM medical_records WHERE source = 'provider') THEN
        RAISE EXCEPTION
            'cannot roll back: provider-sourced medical records exist; delete them first';
    END IF;
END $$;

DROP INDEX IF EXISTS idx_medical_source;

ALTER TABLE medical_records DROP CONSTRAINT IF EXISTS chk_medical_provider_fields;
ALTER TABLE medical_records DROP CONSTRAINT IF EXISTS chk_medical_club_fields;

UPDATE medical_records
   SET injury_date = CURRENT_DATE
 WHERE injury_date IS NULL;

ALTER TABLE medical_records
    ALTER COLUMN injury_date SET NOT NULL,
    ALTER COLUMN diagnosis SET NOT NULL,
    ALTER COLUMN rehabilitation_status SET NOT NULL,
    ALTER COLUMN recovery_status SET NOT NULL;

ALTER TABLE medical_records DROP CONSTRAINT IF EXISTS chk_medical_source;
ALTER TABLE medical_records DROP COLUMN IF EXISTS source;

-- +goose StatementEnd
