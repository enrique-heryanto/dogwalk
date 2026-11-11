-- Query bench: EXPLAIN (ANALYZE, BUFFERS) of every hot repository query,
-- against the data seed_perf.sql loads.
--
--   psql "$PERF_DATABASE_URL" -f dogwalk/seed_perf_bench.sql > bench.txt
--
-- Run it twice and read the second run: the first one mostly measures a cold
-- cache. Everything runs in one transaction that is rolled back (a few of
-- the queries take row locks), so it changes nothing.
--
-- Each query is a copy of the Go one, named in its header. Update the copy
-- when the Go query changes. Parameters are inlined as literals, which gives
-- the custom plans Postgres uses for a prepared statement's first executions;
-- to check the generic plan instead, PREPARE the query and run it with
-- SET plan_cache_mode = force_generic_plan.
--
-- What to look for (see CLAUDE.md, "Geography queries"):
--   matchmaking.NearbyWalkers   an Index Scan on walker_profiles_location_idx
--                               ordered by <->, stopping at the LIMIT, not a
--                               sort of every walker in range
--   sweeps, review gate         their partial indexes, a handful of buffers
--   review summaries            Index Only Scan on reviews_reviewee_idx /
--                               dog_reviews_dog_idx, Heap Fetches near 0
--   booking.List, earnings      how long the heaviest accounts take: neither
--                               is paginated

\set ON_ERROR_STOP on
\pset pager off
\set explain 'EXPLAIN (ANALYZE, BUFFERS)'

BEGIN;

-- ---------------------------------------------------------------- fixtures

SELECT relname AS "table", n_live_tup AS "rows",
       pg_size_pretty(pg_total_relation_size(relid)) AS "size with indexes"
FROM pg_stat_user_tables
WHERE relname IN ('users', 'dogs', 'walker_profiles', 'bookings', 'payments', 'reviews', 'dog_reviews', 'walker_earnings')
ORDER BY n_live_tup DESC;

SELECT max(id) FILTER (WHERE email = 'probe-walker@perf.test') AS probe_walker,
       max(id) FILTER (WHERE email = 'probe-owner@perf.test')  AS probe_owner,
       max(id) FILTER (WHERE email = 'probe-dual@perf.test')   AS probe_dual,
       max(id) FILTER (WHERE email = 'probe-new@perf.test')    AS probe_new
FROM users
WHERE email LIKE 'probe-%@perf.test' \gset

-- A typical account on each side: the parties of the booking halfway
-- through the table.
SELECT owner_id AS typical_owner, walker_id AS typical_walker
FROM bookings
WHERE id = (SELECT max(id) / 2 FROM bookings) \gset

SELECT min(id) AS probe_dog FROM dogs WHERE owner_id = :probe_owner \gset

-- A paid, unrefunded walk of probe-walker's, and its live payment.
SELECT max(id) AS probe_booking
FROM bookings
WHERE walker_id = :probe_walker AND status = 'completed' AND refund_amount IS NULL \gset

SELECT checkout_ref AS probe_checkout_ref
FROM payments
WHERE booking_id = :probe_booking AND status IN ('pending', 'paid') \gset

-- A slot tomorrow, and the HoldCutoffs / sweep cutoffs as the app computes
-- them (booking.HoldCutoffs: unpaid holds get paymentConfirmGrace = 2 min).
SELECT date_bin('30 minutes', now() + interval '1 day', timestamptz '2000-01-01 00:00+00') AS slot_start,
       date_bin('30 minutes', now() + interval '1 day', timestamptz '2000-01-01 00:00+00') + interval '45 minutes' AS slot_end,
       now() AS cutoff_now,
       now() - interval '2 minutes' AS cutoff_unpaid,
       now() - interval '15 minutes' AS cutoff_late \gset

-- Pickup points: central Jakarta (dense: the worst case for matchmaking)
-- and Makassar (sparse). Caller: probe-new, who isn't a walker.
\set dense_lat -6.1754
\set dense_lng 106.8272
\set sparse_lat -5.1477
\set sparse_lng 119.4327

-- matchmaking's candidateLimit and maxServiceRadiusKm * 1000.
\set candidate_limit 500
\set max_distance_m 50000

-- The candidates NearbyWalkers returns for the dense point, for BusyWalkers.
SELECT coalesce(array_agg(user_id), '{}')::text AS nearby_ids
FROM (
    SELECT wp.user_id
    FROM walker_profiles AS wp
    WHERE wp.accepting_bookings
      AND wp.user_id <> :probe_new
      AND wp.location && _ST_Expand(ST_SetSRID(ST_MakePoint(:dense_lng, :dense_lat), 4326)::geography, :max_distance_m)
      AND ST_Distance(wp.location, ST_SetSRID(ST_MakePoint(:dense_lng, :dense_lat), 4326)::geography, false)
          <= LEAST(wp.service_radius_km * 1000, :max_distance_m)
    ORDER BY wp.location <-> ST_SetSRID(ST_MakePoint(:dense_lng, :dense_lat), 4326)::geography
    LIMIT :candidate_limit
) AS c \gset

\echo
\echo probe_walker=:probe_walker probe_owner=:probe_owner probe_dual=:probe_dual probe_new=:probe_new
\echo typical_owner=:typical_owner typical_walker=:typical_walker probe_dog=:probe_dog probe_booking=:probe_booking
\echo slot=:slot_start .. :slot_end

-- ---------------------------------------------------------------- matchmaking

\echo
\echo ==== matchmaking.NearbyWalkers (internal/matchmaking/repository.go), dense: central Jakarta
:explain
SELECT c.user_id, u.name, u.avatar_path, c.distance_m / 1000 AS distance_km,
       c.accepted_sizes, c.accepted_energy_levels, c.handled_leash_behaviors,
       c.handled_temperaments, c.accepted_age_groups,
       c.handles_reactive_dogs, c.handles_escape_artists
FROM (
    SELECT wp.user_id, ST_Distance(wp.location, ST_SetSRID(ST_MakePoint(:dense_lng, :dense_lat), 4326)::geography, false) AS distance_m,
           wp.accepted_sizes, wp.accepted_energy_levels, wp.handled_leash_behaviors,
           wp.handled_temperaments, wp.accepted_age_groups,
           wp.handles_reactive_dogs, wp.handles_escape_artists
    FROM walker_profiles AS wp
    WHERE wp.accepting_bookings
      AND wp.user_id <> :probe_new
      AND wp.location && _ST_Expand(ST_SetSRID(ST_MakePoint(:dense_lng, :dense_lat), 4326)::geography, :max_distance_m)
      AND ST_Distance(wp.location, ST_SetSRID(ST_MakePoint(:dense_lng, :dense_lat), 4326)::geography, false)
          <= LEAST(wp.service_radius_km * 1000, :max_distance_m)
    ORDER BY wp.location <-> ST_SetSRID(ST_MakePoint(:dense_lng, :dense_lat), 4326)::geography
    LIMIT :candidate_limit
) AS c
JOIN users AS u ON u.id = c.user_id;

\echo
\echo ==== matchmaking.NearbyWalkers (internal/matchmaking/repository.go), sparse: Makassar
:explain
SELECT c.user_id, u.name, u.avatar_path, c.distance_m / 1000 AS distance_km,
       c.accepted_sizes, c.accepted_energy_levels, c.handled_leash_behaviors,
       c.handled_temperaments, c.accepted_age_groups,
       c.handles_reactive_dogs, c.handles_escape_artists
FROM (
    SELECT wp.user_id, ST_Distance(wp.location, ST_SetSRID(ST_MakePoint(:sparse_lng, :sparse_lat), 4326)::geography, false) AS distance_m,
           wp.accepted_sizes, wp.accepted_energy_levels, wp.handled_leash_behaviors,
           wp.handled_temperaments, wp.accepted_age_groups,
           wp.handles_reactive_dogs, wp.handles_escape_artists
    FROM walker_profiles AS wp
    WHERE wp.accepting_bookings
      AND wp.user_id <> :probe_new
      AND wp.location && _ST_Expand(ST_SetSRID(ST_MakePoint(:sparse_lng, :sparse_lat), 4326)::geography, :max_distance_m)
      AND ST_Distance(wp.location, ST_SetSRID(ST_MakePoint(:sparse_lng, :sparse_lat), 4326)::geography, false)
          <= LEAST(wp.service_radius_km * 1000, :max_distance_m)
    ORDER BY wp.location <-> ST_SetSRID(ST_MakePoint(:sparse_lng, :sparse_lat), 4326)::geography
    LIMIT :candidate_limit
) AS c
JOIN users AS u ON u.id = c.user_id;

\echo
\echo ==== matchmaking.GetDog (internal/matchmaking/repository.go)
:explain
SELECT size, energy_level, leash_behavior, temperament, is_reactive, is_escape_artist,
       birth_date, avg_walk_time_minutes
FROM dogs
WHERE id = :probe_dog AND owner_id = :probe_owner AND deleted_at IS NULL;

-- ---------------------------------------------------------------- booking: availability

\echo
\echo ==== booking.BusyWalkers (internal/booking/repository.go), the 500 dense candidates
:explain
SELECT DISTINCT walker_id FROM bookings
WHERE walker_id = ANY (:'nearby_ids'::bigint[]) AND
    status IN ('awaiting_payment', 'pending', 'confirmed', 'in_progress')
    AND scheduled_at < :'slot_end'::timestamptz
    AND scheduled_at + make_interval(mins => duration_minutes) > :'slot_start'::timestamptz
    AND (
          (status = 'awaiting_payment' AND payment_deadline_at > :'cutoff_unpaid'::timestamptz)
       OR (status = 'pending' AND acceptance_deadline_at > :'cutoff_now'::timestamptz)
       OR status IN ('confirmed', 'in_progress')
    );

\echo
\echo ==== booking.WalkerBusy / slotHeld (internal/booking/repository.go), probe-walker
:explain
SELECT EXISTS (
    SELECT 1 FROM bookings
    WHERE walker_id = :probe_walker AND
        status IN ('awaiting_payment', 'pending', 'confirmed', 'in_progress')
        AND scheduled_at < :'slot_end'::timestamptz
        AND scheduled_at + make_interval(mins => duration_minutes) > :'slot_start'::timestamptz
        AND (
              (status = 'awaiting_payment' AND payment_deadline_at > :'cutoff_unpaid'::timestamptz)
           OR (status = 'pending' AND acceptance_deadline_at > :'cutoff_now'::timestamptz)
           OR status IN ('confirmed', 'in_progress')
        )
);

\echo
\echo ==== booking.DogBusy / slotHeld (internal/booking/repository.go), probe dog
:explain
SELECT EXISTS (
    SELECT 1 FROM bookings
    WHERE dog_id = :probe_dog AND
        status IN ('awaiting_payment', 'pending', 'confirmed', 'in_progress')
        AND scheduled_at < :'slot_end'::timestamptz
        AND scheduled_at + make_interval(mins => duration_minutes) > :'slot_start'::timestamptz
        AND (
              (status = 'awaiting_payment' AND payment_deadline_at > :'cutoff_unpaid'::timestamptz)
           OR (status = 'pending' AND acceptance_deadline_at > :'cutoff_now'::timestamptz)
           OR status IN ('confirmed', 'in_progress')
        )
);

\echo
\echo ==== booking.LockWalker (internal/booking/repository.go), probe-walker
:explain
SELECT u.id, u.latitude, u.longitude, wp.service_radius_km, wp.accepting_bookings
FROM users AS u
JOIN walker_profiles AS wp ON wp.user_id = u.id
WHERE u.id = :probe_walker
FOR NO KEY UPDATE;

-- ---------------------------------------------------------------- booking: lists and lookups
-- listedQuery(where) wrapped around bookingColumns; List's where is
-- partyFilter(owner) OR partyFilter(walker).

\echo
\echo ==== booking.List (internal/booking/repository.go), probe-walker (heaviest walker, unpaginated)
:explain
SELECT b.*,
       o.id AS "owner.id", o.name AS "owner.name", o.avatar_path AS "owner.avatar_path",
       w.id AS "walker.id", w.name AS "walker.name", w.avatar_path AS "walker.avatar_path",
       d.id AS "dog.id", d.name AS "dog.name", d.breed AS "dog.breed", d.avatar_path AS "dog.avatar_path"
FROM (
    SELECT id, code, owner_id, walker_id, dog_id, status, scheduled_at, duration_minutes,
           address, latitude, longitude, instructions, total_price,
           requested_at, payment_deadline_at, paid_at, acceptance_deadline_at, responded_at,
           start_code, owner_missing_at, started_at, ended_at, ended_by, end_reminded_at, end_photo_path, early_end_reason,
           cancelled_at, cancellation_reason, cancelled_by, refund_amount, is_late, owner_reviewed_at, walker_reviewed_at, created_at, updated_at
    FROM bookings
    WHERE (owner_id = :probe_walker) OR (walker_id = :probe_walker AND paid_at IS NOT NULL)
) AS b
JOIN users AS o ON o.id = b.owner_id
JOIN users AS w ON w.id = b.walker_id
JOIN dogs AS d ON d.id = b.dog_id
ORDER BY b.requested_at DESC, b.id DESC;

\echo
\echo ==== booking.List (internal/booking/repository.go), probe-dual (heavy on both sides)
:explain
SELECT b.*,
       o.id AS "owner.id", o.name AS "owner.name", o.avatar_path AS "owner.avatar_path",
       w.id AS "walker.id", w.name AS "walker.name", w.avatar_path AS "walker.avatar_path",
       d.id AS "dog.id", d.name AS "dog.name", d.breed AS "dog.breed", d.avatar_path AS "dog.avatar_path"
FROM (
    SELECT id, code, owner_id, walker_id, dog_id, status, scheduled_at, duration_minutes,
           address, latitude, longitude, instructions, total_price,
           requested_at, payment_deadline_at, paid_at, acceptance_deadline_at, responded_at,
           start_code, owner_missing_at, started_at, ended_at, ended_by, end_reminded_at, end_photo_path, early_end_reason,
           cancelled_at, cancellation_reason, cancelled_by, refund_amount, is_late, owner_reviewed_at, walker_reviewed_at, created_at, updated_at
    FROM bookings
    WHERE (owner_id = :probe_dual) OR (walker_id = :probe_dual AND paid_at IS NOT NULL)
) AS b
JOIN users AS o ON o.id = b.owner_id
JOIN users AS w ON w.id = b.walker_id
JOIN dogs AS d ON d.id = b.dog_id
ORDER BY b.requested_at DESC, b.id DESC;

\echo
\echo ==== booking.List (internal/booking/repository.go), typical owner
:explain
SELECT b.*,
       o.id AS "owner.id", o.name AS "owner.name", o.avatar_path AS "owner.avatar_path",
       w.id AS "walker.id", w.name AS "walker.name", w.avatar_path AS "walker.avatar_path",
       d.id AS "dog.id", d.name AS "dog.name", d.breed AS "dog.breed", d.avatar_path AS "dog.avatar_path"
FROM (
    SELECT id, code, owner_id, walker_id, dog_id, status, scheduled_at, duration_minutes,
           address, latitude, longitude, instructions, total_price,
           requested_at, payment_deadline_at, paid_at, acceptance_deadline_at, responded_at,
           start_code, owner_missing_at, started_at, ended_at, ended_by, end_reminded_at, end_photo_path, early_end_reason,
           cancelled_at, cancellation_reason, cancelled_by, refund_amount, is_late, owner_reviewed_at, walker_reviewed_at, created_at, updated_at
    FROM bookings
    WHERE (owner_id = :typical_owner) OR (walker_id = :typical_owner AND paid_at IS NOT NULL)
) AS b
JOIN users AS o ON o.id = b.owner_id
JOIN users AS w ON w.id = b.walker_id
JOIN dogs AS d ON d.id = b.dog_id
ORDER BY b.requested_at DESC, b.id DESC;

\echo
\echo ==== booking.Get (internal/booking/repository.go), probe-walker
:explain
SELECT b.*,
       o.id AS "owner.id", o.name AS "owner.name", o.avatar_path AS "owner.avatar_path",
       w.id AS "walker.id", w.name AS "walker.name", w.avatar_path AS "walker.avatar_path",
       d.id AS "dog.id", d.name AS "dog.name", d.breed AS "dog.breed", d.avatar_path AS "dog.avatar_path"
FROM (
    SELECT id, code, owner_id, walker_id, dog_id, status, scheduled_at, duration_minutes,
           address, latitude, longitude, instructions, total_price,
           requested_at, payment_deadline_at, paid_at, acceptance_deadline_at, responded_at,
           start_code, owner_missing_at, started_at, ended_at, ended_by, end_reminded_at, end_photo_path, early_end_reason,
           cancelled_at, cancellation_reason, cancelled_by, refund_amount, is_late, owner_reviewed_at, walker_reviewed_at, created_at, updated_at
    FROM bookings
    WHERE id = :probe_booking AND ((owner_id = :probe_walker) OR (walker_id = :probe_walker AND paid_at IS NOT NULL))
) AS b
JOIN users AS o ON o.id = b.owner_id
JOIN users AS w ON w.id = b.walker_id
JOIN dogs AS d ON d.id = b.dog_id;

\echo
\echo ==== booking.GetForUpdate (internal/booking/repository.go), walker side
:explain
SELECT id, code, owner_id, walker_id, dog_id, status, scheduled_at, duration_minutes,
       address, latitude, longitude, instructions, total_price,
       requested_at, payment_deadline_at, paid_at, acceptance_deadline_at, responded_at,
       start_code, owner_missing_at, started_at, ended_at, ended_by, end_reminded_at, end_photo_path, early_end_reason,
       cancelled_at, cancellation_reason, cancelled_by, refund_amount, is_late, owner_reviewed_at, walker_reviewed_at, created_at, updated_at
FROM bookings
WHERE id = :probe_booking AND walker_id = :probe_walker AND paid_at IS NOT NULL
FOR UPDATE;

-- ---------------------------------------------------------------- booking: worker sweeps
-- Cutoffs and the batch size (expireBatchSize = 100) as internal/booking's
-- service passes them.

\echo
\echo ==== booking.ListLapsedUnpaid (internal/booking/repository.go)
:explain
SELECT id FROM bookings
WHERE status = 'awaiting_payment' AND payment_deadline_at <= :'cutoff_unpaid'::timestamptz
ORDER BY payment_deadline_at
LIMIT 100;

\echo
\echo ==== booking.ListLapsedPending (internal/booking/repository.go)
:explain
SELECT id FROM bookings
WHERE status = 'pending' AND acceptance_deadline_at <= :'cutoff_now'::timestamptz
ORDER BY acceptance_deadline_at
LIMIT 100;

\echo
\echo ==== booking.ListLate (internal/booking/repository.go)
:explain
SELECT id FROM bookings
WHERE status = 'confirmed' AND NOT is_late AND owner_missing_at IS NULL AND scheduled_at <= :'cutoff_late'::timestamptz
ORDER BY scheduled_at
LIMIT 100;

\echo
\echo ==== booking.ListNoShows (internal/booking/repository.go)
:explain
SELECT id FROM bookings
WHERE status = 'confirmed' AND scheduled_at <= :'cutoff_now'::timestamptz
  AND (scheduled_at + make_interval(mins => duration_minutes) <= :'cutoff_now'::timestamptz
       OR owner_missing_at + make_interval(secs => 900) <= :'cutoff_now'::timestamptz)
ORDER BY scheduled_at
LIMIT 100;

\echo
\echo ==== booking.ListUnreminded (internal/booking/repository.go)
:explain
SELECT id FROM bookings
WHERE status = 'in_progress' AND end_reminded_at IS NULL
  AND started_at + make_interval(mins => duration_minutes, secs => 900) <= :'cutoff_now'::timestamptz
ORDER BY started_at
LIMIT 100;

\echo
\echo ==== booking.ListOverdueEnds (internal/booking/repository.go)
:explain
SELECT id FROM bookings
WHERE status = 'in_progress'
  AND started_at + make_interval(mins => duration_minutes * 2) <= :'cutoff_now'::timestamptz
ORDER BY started_at
LIMIT 100;

-- ---------------------------------------------------------------- reviews

\echo
\echo ==== review.HasPendingReview (internal/review/repository.go), probe-walker
:explain
SELECT EXISTS (
    SELECT 1 FROM bookings
    WHERE owner_id = :probe_walker AND status = 'completed' AND owner_reviewed_at IS NULL
) OR EXISTS (
    SELECT 1 FROM bookings
    WHERE walker_id = :probe_walker AND status = 'completed' AND walker_reviewed_at IS NULL
);

\echo
\echo ==== review.HasPendingReview (internal/review/repository.go), typical owner
:explain
SELECT EXISTS (
    SELECT 1 FROM bookings
    WHERE owner_id = :typical_owner AND status = 'completed' AND owner_reviewed_at IS NULL
) OR EXISTS (
    SELECT 1 FROM bookings
    WHERE walker_id = :typical_owner AND status = 'completed' AND walker_reviewed_at IS NULL
);

\echo
\echo ==== review.LockBooking (internal/review/repository.go)
:explain
SELECT id, owner_id, walker_id, dog_id, status, owner_reviewed_at, walker_reviewed_at
FROM bookings
WHERE id = :probe_booking AND :probe_walker IN (owner_id, walker_id)
FOR UPDATE;

\echo
\echo ==== review.Summary (internal/review/repository.go), probe-walker as walker
:explain
SELECT COUNT(r.id) AS review_count, ROUND(AVG(r.rating), 1)::float8 AS average_rating
FROM users AS u
LEFT JOIN reviews AS r ON r.reviewee_id = u.id AND r.reviewee_role = 'walker'
WHERE u.id = :probe_walker
GROUP BY u.id;

\echo
\echo ==== review.Summary (internal/review/repository.go), probe-owner as pet-owner
:explain
SELECT COUNT(r.id) AS review_count, ROUND(AVG(r.rating), 1)::float8 AS average_rating
FROM users AS u
LEFT JOIN reviews AS r ON r.reviewee_id = u.id AND r.reviewee_role = 'pet-owner'
WHERE u.id = :probe_owner
GROUP BY u.id;

\echo
\echo ==== review.ListByReviewee (internal/review/repository.go), probe-walker, first page
:explain
SELECT r.id, r.booking_id, r.reviewer_id, r.reviewee_id, r.reviewee_role, r.rating, r.comment, r.created_at,
       u.name AS reviewer_name, u.avatar_path AS reviewer_avatar_path
FROM reviews AS r
JOIN users AS u ON u.id = r.reviewer_id
WHERE r.reviewee_id = :probe_walker AND r.reviewee_role = 'walker' AND r.id < 9223372036854775807
ORDER BY r.id DESC
LIMIT 20;

-- Keyset cursor halfway down probe-walker's reviews.
SELECT count(*) / 2 AS half FROM reviews WHERE reviewee_id = :probe_walker AND reviewee_role = 'walker' \gset
SELECT coalesce((SELECT id FROM reviews
                 WHERE reviewee_id = :probe_walker AND reviewee_role = 'walker'
                 ORDER BY id DESC OFFSET :half LIMIT 1), 9223372036854775807) AS deep_before \gset

\echo
\echo ==== review.ListByReviewee (internal/review/repository.go), probe-walker, page halfway down
:explain
SELECT r.id, r.booking_id, r.reviewer_id, r.reviewee_id, r.reviewee_role, r.rating, r.comment, r.created_at,
       u.name AS reviewer_name, u.avatar_path AS reviewer_avatar_path
FROM reviews AS r
JOIN users AS u ON u.id = r.reviewer_id
WHERE r.reviewee_id = :probe_walker AND r.reviewee_role = 'walker' AND r.id < :deep_before
ORDER BY r.id DESC
LIMIT 20;

\echo
\echo ==== review.DogSummary (internal/review/repository.go), probe dog
:explain
SELECT COUNT(r.id) AS review_count, ROUND(AVG(r.rating), 1)::float8 AS average_rating
FROM dogs AS d
LEFT JOIN dog_reviews AS r ON r.dog_id = d.id
WHERE d.id = :probe_dog
GROUP BY d.id;

\echo
\echo ==== review.ListByDog (internal/review/repository.go), probe dog, first page
:explain
SELECT r.id, r.booking_id, r.reviewer_id, r.dog_id, r.rating, r.comment, r.created_at,
       u.name AS reviewer_name, u.avatar_path AS reviewer_avatar_path
FROM dog_reviews AS r
JOIN users AS u ON u.id = r.reviewer_id
WHERE r.dog_id = :probe_dog AND r.id < 9223372036854775807
ORDER BY r.id DESC
LIMIT 20;

-- ---------------------------------------------------------------- earnings

\echo
\echo ==== earning.ListByWalker (internal/earning/repository.go), probe-walker (unpaginated)
:explain
SELECT e.id, e.booking_id, e.kind, e.gross_amount, e.fee_amount, e.penalty_amount, e.amount, e.created_at,
       b.code AS booking_code, b.scheduled_at, d.name AS dog_name, o.name AS owner_name
FROM walker_earnings AS e
JOIN bookings AS b ON b.id = e.booking_id
JOIN dogs AS d ON d.id = b.dog_id
JOIN users AS o ON o.id = b.owner_id
WHERE e.walker_id = :probe_walker
ORDER BY e.created_at DESC, e.id DESC;

\echo
\echo ==== earning.ListByWalker (internal/earning/repository.go), typical walker
:explain
SELECT e.id, e.booking_id, e.kind, e.gross_amount, e.fee_amount, e.penalty_amount, e.amount, e.created_at,
       b.code AS booking_code, b.scheduled_at, d.name AS dog_name, o.name AS owner_name
FROM walker_earnings AS e
JOIN bookings AS b ON b.id = e.booking_id
JOIN dogs AS d ON d.id = b.dog_id
JOIN users AS o ON o.id = b.owner_id
WHERE e.walker_id = :typical_walker
ORDER BY e.created_at DESC, e.id DESC;

-- ---------------------------------------------------------------- dogs, payments, users

\echo
\echo ==== dog.List (internal/dog/repository.go), probe-owner
:explain
SELECT id, owner_id, name, breed, sex, birth_date,
       size, energy_level, leash_behavior, temperament, is_reactive, is_escape_artist,
       avg_walk_time_minutes,
       feeding_permissions, special_needs, vaccination_info, other_notes,
       avatar_path, created_at, updated_at
FROM dogs WHERE owner_id = :probe_owner AND deleted_at IS NULL ORDER BY id;

\echo
\echo ==== payment: live payment by booking (internal/payment/repository.go)
:explain
SELECT id, booking_id, provider, checkout_ref, payment_ref, checkout_url, amount,
       currency, status, paid_at, refunded_at, refunded_amount, created_at, updated_at
FROM payments WHERE booking_id = :probe_booking AND status IN ('pending', 'paid');

\echo
\echo ==== payment: by checkout ref, the webhook lookup (internal/payment/repository.go)
:explain
SELECT id, booking_id, provider, checkout_ref, payment_ref, checkout_url, amount,
       currency, status, paid_at, refunded_at, refunded_amount, created_at, updated_at
FROM payments WHERE provider = 'stripe' AND checkout_ref = :'probe_checkout_ref';

\echo
\echo ==== user.GetPublicProfile (internal/user/repository.go), probe-walker
:explain
SELECT u.id, u.name, u.avatar_path,
       w.service_radius_km,
       w.accepted_sizes, w.accepted_energy_levels, w.handled_leash_behaviors,
       w.handled_temperaments, w.accepted_age_groups,
       w.handles_reactive_dogs, w.handles_escape_artists
FROM users AS u
LEFT JOIN walker_profiles AS w ON w.user_id = u.id AND w.accepting_bookings
WHERE u.id = :probe_walker;

ROLLBACK;
