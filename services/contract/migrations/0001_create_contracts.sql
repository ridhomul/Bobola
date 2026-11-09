-- +goose Up
-- +goose StatementBegin
CREATE TABLE contracts (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    player_id UUID NOT NULL,
    start_date DATE NOT NULL,
    end_date DATE NOT NULL,
    salary_amount NUMERIC(14, 2) NOT NULL,
    salary_currency TEXT NOT NULL,
    salary_period TEXT NOT NULL,
    contract_status TEXT NOT NULL,
    renewal_option_type TEXT NOT NULL DEFAULT 'none',
    renewal_extension_months INTEGER,
    renewal_notification_deadline DATE,
    renewal_terms TEXT,
    created_at TIMESTAMPTZ NOT NULL DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMPTZ NOT NULL DEFAULT CURRENT_TIMESTAMP,

    CONSTRAINT contracts_dates_check CHECK (start_date < end_date),
    CONSTRAINT contracts_salary_amount_check CHECK (salary_amount >= 0),
    CONSTRAINT contracts_salary_currency_check CHECK (length(salary_currency) = 3 AND salary_currency = upper(salary_currency)),
    CONSTRAINT contracts_salary_period_check CHECK (salary_period IN ('weekly', 'monthly', 'annual')),
    CONSTRAINT contracts_contract_status_check CHECK (contract_status IN ('draft', 'active', 'expired', 'terminated')),
    CONSTRAINT contracts_renewal_option_type_check CHECK (renewal_option_type IN ('none', 'club_option', 'player_option', 'mutual_option')),
    CONSTRAINT contracts_renewal_extension_months_check CHECK (
        renewal_extension_months IS NULL OR (renewal_extension_months > 0 AND renewal_extension_months <= 60)
    ),
    CONSTRAINT contracts_renewal_deadline_check CHECK (
        renewal_notification_deadline IS NULL OR renewal_notification_deadline < end_date
    ),
    CONSTRAINT contracts_renewal_terms_check CHECK (
        renewal_terms IS NULL OR length(renewal_terms) <= 1000
    )
);

-- Exactly one active contract permitted per player at any given time
CREATE UNIQUE INDEX idx_contracts_player_active ON contracts (player_id) WHERE contract_status = 'active';

CREATE INDEX idx_contracts_player_id ON contracts (player_id);
CREATE INDEX idx_contracts_status ON contracts (contract_status);
CREATE INDEX idx_contracts_start_date ON contracts (start_date);
CREATE INDEX idx_contracts_end_date ON contracts (end_date);
-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
DROP TABLE IF EXISTS contracts;
-- +goose StatementEnd
