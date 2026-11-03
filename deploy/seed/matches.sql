INSERT INTO matches (
    id, opponent, competition, match_date, venue, home_away,
    match_status, goals_for, goals_against
) VALUES
    ('b0000000-0000-4000-8000-000000000001', 'Synthetic United', 'Synthetic League', '2026-09-20', 'Synthetic Stadium', 'home', 'completed', 2, 1),
    ('b0000000-0000-4000-8000-000000000002', 'Synthetic City', 'Synthetic League', '2026-12-05', 'Synthetic Stadium', 'home', 'scheduled', NULL, NULL),
    ('b0000000-0000-4000-8000-000000000003', 'Synthetic Rovers', 'Synthetic Cup', '2026-11-15', 'Synthetic Ground', 'away', 'postponed', NULL, NULL),
    ('b0000000-0000-4000-8000-000000000004', 'Synthetic Athletic', 'Synthetic League', '2026-08-10', 'Synthetic Park', 'away', 'completed', 0, 0)
ON CONFLICT DO NOTHING;
