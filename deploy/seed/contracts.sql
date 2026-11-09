INSERT INTO contracts (
    id, player_id, start_date, end_date, salary_amount, salary_currency,
    salary_period, contract_status, renewal_option_type,
    renewal_extension_months, renewal_notification_deadline, renewal_terms
) VALUES
    ('e0000000-0000-4000-8000-000000000001', 'a0000000-0000-4000-8000-000000000001', '2025-07-01', '2027-06-30', 5000000.00, 'IDR', 'monthly', 'active', 'club_option', 12, '2027-05-31', 'Synthetic renewal terms for local testing only.'),
    ('e0000000-0000-4000-8000-000000000002', 'a0000000-0000-4000-8000-000000000002', '2024-07-01', '2026-06-30', 3500000.00, 'IDR', 'monthly', 'expired', 'none', NULL, NULL, NULL),
    ('e0000000-0000-4000-8000-000000000003', 'a0000000-0000-4000-8000-000000000003', '2026-01-01', '2028-12-31', 4500000.00, 'IDR', 'monthly', 'active', 'mutual_option', 24, '2028-11-30', 'Synthetic renewal terms for local testing only.')
ON CONFLICT (id) DO NOTHING;
