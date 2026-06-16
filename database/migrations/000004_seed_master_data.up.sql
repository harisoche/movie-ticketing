BEGIN;

INSERT INTO categories (id, name, slug) VALUES
    (1, 'Music', 'music'),
    (2, 'Technology', 'technology'),
    (3, 'Sport', 'sport'),
    (4, 'Education', 'education'),
    (5, 'Community', 'community')
ON CONFLICT DO NOTHING;

INSERT INTO venues (id, name, address, city) VALUES
    (1, 'Lapangan Saparua', 'Jl. Ambon, Bandung', 'Bandung'),
    (2, 'Jakarta Convention Center', 'Jl. Gatot Subroto, Jakarta', 'Jakarta'),
    (3, 'GOR Pajajaran', 'Jl. Pajajaran, Bandung', 'Bandung'),
    (4, 'Surabaya Creative Hub', 'Jl. Tunjungan, Surabaya', 'Surabaya')
ON CONFLICT DO NOTHING;

INSERT INTO events (
    id,
    category_id,
    venue_id,
    title,
    slug,
    description,
    poster_url,
    event_at,
    sales_start_at,
    sales_end_at,
    status
) VALUES
    (
        1,
        1,
        1,
        'Bandung Music Festival',
        'bandung-music-festival',
        'Outdoor music festival for students and families.',
        'https://example.com/posters/bandung-music-festival.jpg',
        '2026-07-18 12:00:00+00',
        '2026-06-01 00:00:00+00',
        '2026-07-17 16:59:59+00',
        'published'
    ),
    (
        2,
        2,
        2,
        'Jakarta Developer Conference',
        'jakarta-developer-conference',
        'Technology conference for beginner and intermediate developers.',
        'https://example.com/posters/jakarta-dev-conf.jpg',
        '2026-08-05 02:00:00+00',
        '2026-06-01 00:00:00+00',
        '2026-08-04 16:59:59+00',
        'published'
    ),
    (
        3,
        4,
        4,
        'Surabaya Education Fair',
        'surabaya-education-fair',
        'Education fair for students, parents, and teachers.',
        'https://example.com/posters/surabaya-education-fair.jpg',
        '2026-09-12 03:00:00+00',
        '2026-06-01 00:00:00+00',
        '2026-09-11 16:59:59+00',
        'published'
    )
ON CONFLICT DO NOTHING;

INSERT INTO ticket_types (id, event_id, name, price, quota, sold_quantity) VALUES
    (1, 1, 'Regular', 75000, 500, 0),
    (2, 1, 'VIP', 150000, 100, 0),
    (3, 2, 'Early Bird', 100000, 300, 0),
    (4, 2, 'Regular', 150000, 500, 0),
    (5, 3, 'Student', 25000, 1000, 0),
    (6, 3, 'General', 50000, 1000, 0)
ON CONFLICT DO NOTHING;

SELECT setval(pg_get_serial_sequence('categories', 'id'), COALESCE((SELECT MAX(id) FROM categories), 1), true);
SELECT setval(pg_get_serial_sequence('venues', 'id'), COALESCE((SELECT MAX(id) FROM venues), 1), true);
SELECT setval(pg_get_serial_sequence('events', 'id'), COALESCE((SELECT MAX(id) FROM events), 1), true);
SELECT setval(pg_get_serial_sequence('ticket_types', 'id'), COALESCE((SELECT MAX(id) FROM ticket_types), 1), true);

COMMIT;
