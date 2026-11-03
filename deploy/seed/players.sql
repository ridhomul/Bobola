INSERT INTO players (
    id, full_name, date_of_birth, nationality, position, dominant_foot,
    height_cm, weight_kg, jersey_number, current_club_status, archived_at
) VALUES
    ('a0000000-0000-4000-8000-000000000001', 'Synthetic Keeper', '1998-03-12', 'ID', 'goalkeeper', 'right', 188, 82.0, 31, 'active', NULL),
    ('a0000000-0000-4000-8000-000000000002', 'Synthetic Defender', '1999-07-04', 'ID', 'defender', 'left', 184, 78.5, 32, 'active', NULL),
    ('a0000000-0000-4000-8000-000000000003', 'Synthetic Midfielder', '2001-01-22', 'BR', 'midfielder', 'right', 176, 70.0, 33, 'loaned_out', NULL),
    ('a0000000-0000-4000-8000-000000000004', 'Synthetic Forward', '2002-11-09', 'ES', 'forward', 'both', 180, 74.5, 34, 'suspended', NULL),
    ('a0000000-0000-4000-8000-000000000005', 'Synthetic Retired Player', '1990-05-18', 'ID', 'midfielder', 'right', 172, 68.0, 35, 'retired', now())
ON CONFLICT DO NOTHING;
