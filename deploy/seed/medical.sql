INSERT INTO medical_records (
    id, player_id, injury_type, injury_date, diagnosis,
    rehabilitation_status, recovery_status, availability_status, medical_notes
) VALUES
    ('d0000000-0000-4000-8000-000000000001', 'a0000000-0000-4000-8000-000000000001', 'Synthetic Muscle Strain', '2026-09-01', 'Synthetic grade 1 strain used for local testing', 'in_progress', 'recovering', 'doubtful', 'Synthetic note only. No real medical data.'),
    ('d0000000-0000-4000-8000-000000000002', 'a0000000-0000-4000-8000-000000000002', 'Synthetic Ankle Sprain', '2026-08-15', 'Synthetic ligament stretch used for local testing', 'completed', 'fully_recovered', 'available', 'Synthetic note only. No real medical data.'),
    ('d0000000-0000-4000-8000-000000000003', 'a0000000-0000-4000-8000-000000000003', 'Synthetic Knee Contusion', '2026-09-10', 'Synthetic contusion used for local testing', 'not_started', 'diagnosed', 'unavailable', 'Synthetic note only. No real medical data.')
ON CONFLICT (id) DO NOTHING;
