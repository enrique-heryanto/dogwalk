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
--   sweeps, review gate,        their partial indexes, a handful of buffers
--   booking.WaitingCount        (WaitingCount: bookings_owner_waiting_idx, or
--                               the two deadline indexes while few are live)
--   review summaries            Index Only Scan on reviews_reviewee_idx /
--                               dog_reviews_dog_idx, Heap Fetches near 0
--   booking.ListActive          unpaginated: the live statuses come from
--                               bookings_walker_active_idx, how long the heavy
--                               accounts take is the question
--   booking.ListPast, earnings  each branch walks bookings_owner_idx /
--   ListByWalker                bookings_walker_idx / walker_earnings_walker_idx
--                               and stops at the page (21 rows), at any depth
--   chat.ListChats, CountUnread bookings_*_idx range scans bounded by
--                               scheduled_at > since (not the whole history), then
--                               one messages_booking_idx / messages_unread_idx
--                               probe per open chat; no Seq Scan on messages
--   chat.ListMessages           messages_booking_idx, 21 rows, at any depth

\set ON_ERROR_STOP on
\pset pager off
\set explain 'EXPLAIN (ANALYZE, BUFFERS)'

BEGIN;

-- ---------------------------------------------------------------- fixtures

SELECT relname AS "table", n_live_tup AS "rows",
       pg_size_pretty(pg_total_relation_size(relid)) AS "size with indexes"
FROM pg_stat_user_tables
WHERE relname IN ('users', 'dogs', 'walker_profiles', 'bookings', 'payments', 'reviews', 'dog_reviews', 'walker_earnings', 'messages')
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
\echo ==== booking.LockOwner (internal/booking/repository.go), probe-owner
:explain
SELECT pg_advisory_xact_lock(:probe_owner::bigint);

\echo
\echo ==== booking.WaitingCount (internal/booking/repository.go), probe-owner
:explain
SELECT count(*) FROM bookings
WHERE owner_id = :probe_owner AND status IN ('awaiting_payment', 'pending') AND (
      (status = 'awaiting_payment' AND payment_deadline_at > :'cutoff_unpaid'::timestamptz)
   OR (status = 'pending' AND acceptance_deadline_at > :'cutoff_now'::timestamptz)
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
-- listedFrom(source) wrapped around bookingColumns. ListActive's where is
-- partyFilter AND activeFilter per side, OR'd; ListPast is one branch per
-- side, each NOT activeFilter, cut at limit + 1 = 21.

-- A ListPast cursor halfway down probe-walker's past walks.
SELECT count(*) / 2 AS past_half FROM bookings
WHERE walker_id = :probe_walker AND paid_at IS NOT NULL
  AND NOT (status IN ('awaiting_payment', 'pending', 'confirmed', 'in_progress') OR (status = 'completed' AND walker_reviewed_at IS NULL)) \gset
SELECT scheduled_at AS past_before_at, id AS past_before_id FROM bookings
WHERE walker_id = :probe_walker AND paid_at IS NOT NULL
  AND NOT (status IN ('awaiting_payment', 'pending', 'confirmed', 'in_progress') OR (status = 'completed' AND walker_reviewed_at IS NULL))
ORDER BY scheduled_at DESC, id DESC OFFSET :past_half LIMIT 1 \gset

\echo
\echo ==== booking.ListActive (internal/booking/repository.go), probe-walker (heaviest walker)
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
    WHERE (owner_id = :probe_walker AND (status IN ('awaiting_payment', 'pending', 'confirmed', 'in_progress') OR (status = 'completed' AND owner_reviewed_at IS NULL)))
       OR (walker_id = :probe_walker AND paid_at IS NOT NULL AND (status IN ('awaiting_payment', 'pending', 'confirmed', 'in_progress') OR (status = 'completed' AND walker_reviewed_at IS NULL)))
) AS b
JOIN users AS o ON o.id = b.owner_id
JOIN users AS w ON w.id = b.walker_id
JOIN dogs AS d ON d.id = b.dog_id;

\echo
\echo ==== booking.ListActive (internal/booking/repository.go), probe-dual (heavy on both sides)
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
    WHERE (owner_id = :probe_dual AND (status IN ('awaiting_payment', 'pending', 'confirmed', 'in_progress') OR (status = 'completed' AND owner_reviewed_at IS NULL)))
       OR (walker_id = :probe_dual AND paid_at IS NOT NULL AND (status IN ('awaiting_payment', 'pending', 'confirmed', 'in_progress') OR (status = 'completed' AND walker_reviewed_at IS NULL)))
) AS b
JOIN users AS o ON o.id = b.owner_id
JOIN users AS w ON w.id = b.walker_id
JOIN dogs AS d ON d.id = b.dog_id;

\echo
\echo ==== booking.ListActive (internal/booking/repository.go), typical owner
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
    WHERE (owner_id = :typical_owner AND (status IN ('awaiting_payment', 'pending', 'confirmed', 'in_progress') OR (status = 'completed' AND owner_reviewed_at IS NULL)))
       OR (walker_id = :typical_owner AND paid_at IS NOT NULL AND (status IN ('awaiting_payment', 'pending', 'confirmed', 'in_progress') OR (status = 'completed' AND walker_reviewed_at IS NULL)))
) AS b
JOIN users AS o ON o.id = b.owner_id
JOIN users AS w ON w.id = b.walker_id
JOIN dogs AS d ON d.id = b.dog_id;

\echo
\echo ==== booking.ListPast (internal/booking/repository.go), probe-walker, first page
:explain
SELECT b.*,
       o.id AS "owner.id", o.name AS "owner.name", o.avatar_path AS "owner.avatar_path",
       w.id AS "walker.id", w.name AS "walker.name", w.avatar_path AS "walker.avatar_path",
       d.id AS "dog.id", d.name AS "dog.name", d.breed AS "dog.breed", d.avatar_path AS "dog.avatar_path"
FROM (
    (SELECT id, code, owner_id, walker_id, dog_id, status, scheduled_at, duration_minutes,
           address, latitude, longitude, instructions, total_price,
           requested_at, payment_deadline_at, paid_at, acceptance_deadline_at, responded_at,
           start_code, owner_missing_at, started_at, ended_at, ended_by, end_reminded_at, end_photo_path, early_end_reason,
           cancelled_at, cancellation_reason, cancelled_by, refund_amount, is_late, owner_reviewed_at, walker_reviewed_at, created_at, updated_at
     FROM bookings
     WHERE owner_id = :probe_walker AND NOT (status IN ('awaiting_payment', 'pending', 'confirmed', 'in_progress') OR (status = 'completed' AND owner_reviewed_at IS NULL))
     ORDER BY scheduled_at DESC, id DESC LIMIT 21)
    UNION ALL
    (SELECT id, code, owner_id, walker_id, dog_id, status, scheduled_at, duration_minutes,
           address, latitude, longitude, instructions, total_price,
           requested_at, payment_deadline_at, paid_at, acceptance_deadline_at, responded_at,
           start_code, owner_missing_at, started_at, ended_at, ended_by, end_reminded_at, end_photo_path, early_end_reason,
           cancelled_at, cancellation_reason, cancelled_by, refund_amount, is_late, owner_reviewed_at, walker_reviewed_at, created_at, updated_at
     FROM bookings
     WHERE walker_id = :probe_walker AND paid_at IS NOT NULL AND NOT (status IN ('awaiting_payment', 'pending', 'confirmed', 'in_progress') OR (status = 'completed' AND walker_reviewed_at IS NULL))
     ORDER BY scheduled_at DESC, id DESC LIMIT 21)
) AS b
JOIN users AS o ON o.id = b.owner_id
JOIN users AS w ON w.id = b.walker_id
JOIN dogs AS d ON d.id = b.dog_id
ORDER BY b.scheduled_at DESC, b.id DESC LIMIT 21;

\echo
\echo ==== booking.ListPast (internal/booking/repository.go), probe-walker, page halfway down
:explain
SELECT b.*,
       o.id AS "owner.id", o.name AS "owner.name", o.avatar_path AS "owner.avatar_path",
       w.id AS "walker.id", w.name AS "walker.name", w.avatar_path AS "walker.avatar_path",
       d.id AS "dog.id", d.name AS "dog.name", d.breed AS "dog.breed", d.avatar_path AS "dog.avatar_path"
FROM (
    (SELECT id, code, owner_id, walker_id, dog_id, status, scheduled_at, duration_minutes,
           address, latitude, longitude, instructions, total_price,
           requested_at, payment_deadline_at, paid_at, acceptance_deadline_at, responded_at,
           start_code, owner_missing_at, started_at, ended_at, ended_by, end_reminded_at, end_photo_path, early_end_reason,
           cancelled_at, cancellation_reason, cancelled_by, refund_amount, is_late, owner_reviewed_at, walker_reviewed_at, created_at, updated_at
     FROM bookings
     WHERE owner_id = :probe_walker AND NOT (status IN ('awaiting_payment', 'pending', 'confirmed', 'in_progress') OR (status = 'completed' AND owner_reviewed_at IS NULL)) AND (scheduled_at, id) < (:'past_before_at'::timestamptz, :past_before_id)
     ORDER BY scheduled_at DESC, id DESC LIMIT 21)
    UNION ALL
    (SELECT id, code, owner_id, walker_id, dog_id, status, scheduled_at, duration_minutes,
           address, latitude, longitude, instructions, total_price,
           requested_at, payment_deadline_at, paid_at, acceptance_deadline_at, responded_at,
           start_code, owner_missing_at, started_at, ended_at, ended_by, end_reminded_at, end_photo_path, early_end_reason,
           cancelled_at, cancellation_reason, cancelled_by, refund_amount, is_late, owner_reviewed_at, walker_reviewed_at, created_at, updated_at
     FROM bookings
     WHERE walker_id = :probe_walker AND paid_at IS NOT NULL AND NOT (status IN ('awaiting_payment', 'pending', 'confirmed', 'in_progress') OR (status = 'completed' AND walker_reviewed_at IS NULL)) AND (scheduled_at, id) < (:'past_before_at'::timestamptz, :past_before_id)
     ORDER BY scheduled_at DESC, id DESC LIMIT 21)
) AS b
JOIN users AS o ON o.id = b.owner_id
JOIN users AS w ON w.id = b.walker_id
JOIN dogs AS d ON d.id = b.dog_id
ORDER BY b.scheduled_at DESC, b.id DESC LIMIT 21;

\echo
\echo ==== booking.ListPast (internal/booking/repository.go), probe-dual, first page
:explain
SELECT b.*,
       o.id AS "owner.id", o.name AS "owner.name", o.avatar_path AS "owner.avatar_path",
       w.id AS "walker.id", w.name AS "walker.name", w.avatar_path AS "walker.avatar_path",
       d.id AS "dog.id", d.name AS "dog.name", d.breed AS "dog.breed", d.avatar_path AS "dog.avatar_path"
FROM (
    (SELECT id, code, owner_id, walker_id, dog_id, status, scheduled_at, duration_minutes,
           address, latitude, longitude, instructions, total_price,
           requested_at, payment_deadline_at, paid_at, acceptance_deadline_at, responded_at,
           start_code, owner_missing_at, started_at, ended_at, ended_by, end_reminded_at, end_photo_path, early_end_reason,
           cancelled_at, cancellation_reason, cancelled_by, refund_amount, is_late, owner_reviewed_at, walker_reviewed_at, created_at, updated_at
     FROM bookings
     WHERE owner_id = :probe_dual AND NOT (status IN ('awaiting_payment', 'pending', 'confirmed', 'in_progress') OR (status = 'completed' AND owner_reviewed_at IS NULL))
     ORDER BY scheduled_at DESC, id DESC LIMIT 21)
    UNION ALL
    (SELECT id, code, owner_id, walker_id, dog_id, status, scheduled_at, duration_minutes,
           address, latitude, longitude, instructions, total_price,
           requested_at, payment_deadline_at, paid_at, acceptance_deadline_at, responded_at,
           start_code, owner_missing_at, started_at, ended_at, ended_by, end_reminded_at, end_photo_path, early_end_reason,
           cancelled_at, cancellation_reason, cancelled_by, refund_amount, is_late, owner_reviewed_at, walker_reviewed_at, created_at, updated_at
     FROM bookings
     WHERE walker_id = :probe_dual AND paid_at IS NOT NULL AND NOT (status IN ('awaiting_payment', 'pending', 'confirmed', 'in_progress') OR (status = 'completed' AND walker_reviewed_at IS NULL))
     ORDER BY scheduled_at DESC, id DESC LIMIT 21)
) AS b
JOIN users AS o ON o.id = b.owner_id
JOIN users AS w ON w.id = b.walker_id
JOIN dogs AS d ON d.id = b.dog_id
ORDER BY b.scheduled_at DESC, b.id DESC LIMIT 21;

\echo
\echo ==== booking.ListPast (internal/booking/repository.go), typical owner, first page
:explain
SELECT b.*,
       o.id AS "owner.id", o.name AS "owner.name", o.avatar_path AS "owner.avatar_path",
       w.id AS "walker.id", w.name AS "walker.name", w.avatar_path AS "walker.avatar_path",
       d.id AS "dog.id", d.name AS "dog.name", d.breed AS "dog.breed", d.avatar_path AS "dog.avatar_path"
FROM (
    (SELECT id, code, owner_id, walker_id, dog_id, status, scheduled_at, duration_minutes,
           address, latitude, longitude, instructions, total_price,
           requested_at, payment_deadline_at, paid_at, acceptance_deadline_at, responded_at,
           start_code, owner_missing_at, started_at, ended_at, ended_by, end_reminded_at, end_photo_path, early_end_reason,
           cancelled_at, cancellation_reason, cancelled_by, refund_amount, is_late, owner_reviewed_at, walker_reviewed_at, created_at, updated_at
     FROM bookings
     WHERE owner_id = :typical_owner AND NOT (status IN ('awaiting_payment', 'pending', 'confirmed', 'in_progress') OR (status = 'completed' AND owner_reviewed_at IS NULL))
     ORDER BY scheduled_at DESC, id DESC LIMIT 21)
    UNION ALL
    (SELECT id, code, owner_id, walker_id, dog_id, status, scheduled_at, duration_minutes,
           address, latitude, longitude, instructions, total_price,
           requested_at, payment_deadline_at, paid_at, acceptance_deadline_at, responded_at,
           start_code, owner_missing_at, started_at, ended_at, ended_by, end_reminded_at, end_photo_path, early_end_reason,
           cancelled_at, cancellation_reason, cancelled_by, refund_amount, is_late, owner_reviewed_at, walker_reviewed_at, created_at, updated_at
     FROM bookings
     WHERE walker_id = :typical_owner AND paid_at IS NOT NULL AND NOT (status IN ('awaiting_payment', 'pending', 'confirmed', 'in_progress') OR (status = 'completed' AND walker_reviewed_at IS NULL))
     ORDER BY scheduled_at DESC, id DESC LIMIT 21)
) AS b
JOIN users AS o ON o.id = b.owner_id
JOIN users AS w ON w.id = b.walker_id
JOIN dogs AS d ON d.id = b.dog_id
ORDER BY b.scheduled_at DESC, b.id DESC LIMIT 21;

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

-- Keyset cursor halfway down probe-walker's ledger.
SELECT count(*) / 2 AS earn_half FROM walker_earnings WHERE walker_id = :probe_walker \gset
SELECT coalesce((SELECT id FROM walker_earnings WHERE walker_id = :probe_walker
                 ORDER BY id DESC OFFSET :earn_half LIMIT 1), 9223372036854775807) AS earn_before \gset

\echo
\echo ==== earning.Totals (internal/earning/repository.go), probe-walker
:explain
SELECT COALESCE(SUM(amount), 0) AS total, COUNT(*) AS count
FROM walker_earnings
WHERE walker_id = :probe_walker;

\echo
\echo ==== earning.ListByWalker (internal/earning/repository.go), probe-walker, first page
:explain
SELECT e.id, e.booking_id, e.kind, e.gross_amount, e.fee_amount, e.penalty_amount, e.amount, e.created_at,
       b.code AS booking_code, b.scheduled_at, d.name AS dog_name, o.name AS owner_name
FROM walker_earnings AS e
JOIN bookings AS b ON b.id = e.booking_id
JOIN dogs AS d ON d.id = b.dog_id
JOIN users AS o ON o.id = b.owner_id
WHERE e.walker_id = :probe_walker AND e.id < 9223372036854775807
ORDER BY e.id DESC
LIMIT 21;

\echo
\echo ==== earning.ListByWalker (internal/earning/repository.go), probe-walker, page halfway down
:explain
SELECT e.id, e.booking_id, e.kind, e.gross_amount, e.fee_amount, e.penalty_amount, e.amount, e.created_at,
       b.code AS booking_code, b.scheduled_at, d.name AS dog_name, o.name AS owner_name
FROM walker_earnings AS e
JOIN bookings AS b ON b.id = e.booking_id
JOIN dogs AS d ON d.id = b.dog_id
JOIN users AS o ON o.id = b.owner_id
WHERE e.walker_id = :probe_walker AND e.id < :earn_before
ORDER BY e.id DESC
LIMIT 21;

\echo
\echo ==== earning.ListByWalker (internal/earning/repository.go), typical walker, first page
:explain
SELECT e.id, e.booking_id, e.kind, e.gross_amount, e.fee_amount, e.penalty_amount, e.amount, e.created_at,
       b.code AS booking_code, b.scheduled_at, d.name AS dog_name, o.name AS owner_name
FROM walker_earnings AS e
JOIN bookings AS b ON b.id = e.booking_id
JOIN dogs AS d ON d.id = b.dog_id
JOIN users AS o ON o.id = b.owner_id
WHERE e.walker_id = :typical_walker AND e.id < 9223372036854775807
ORDER BY e.id DESC
LIMIT 21;

-- ---------------------------------------------------------------- chat
-- Cutoffs as internal/chat's service passes them: cutoff = now -
-- chatOpenAfter (1 h), since = now - listWindow (3 * 3 h + 1 h + 5 min).

SELECT now() - interval '1 hour' AS chat_cutoff,
       now() - interval '10 hours 5 minutes' AS chat_since \gset

-- The longest thread on probe-walker's bookings, its last id, and a keyset
-- id halfway down it.
SELECT m.booking_id AS chat_booking, max(m.id) AS chat_last_id, count(*) / 2 AS chat_half
FROM messages AS m
JOIN bookings AS b ON b.id = m.booking_id
WHERE b.walker_id = :probe_walker
GROUP BY m.booking_id
ORDER BY count(*) DESC, m.booking_id
LIMIT 1 \gset
SELECT id AS chat_before FROM messages WHERE booking_id = :chat_booking
ORDER BY id DESC OFFSET :chat_half LIMIT 1 \gset

-- ListChats' page-2 cursor for probe-walker: its 20th chat.
SELECT activity_at AS chats_before_at, booking_id AS chats_before_id
FROM (
	SELECT b.id AS booking_id, b.code, b.status, b.scheduled_at, b.owner_id, b.walker_id, b.dog_id,
	       m.id AS last_id, m.sender_id AS last_sender_id, m.body AS last_body,
	       m.image_url AS last_image_url, m.sent_at AS last_sent_at, m.read_at AS last_read_at,
	       COALESCE(m.sent_at, b.paid_at) AS activity_at
	FROM ((SELECT id, code, status, scheduled_at, paid_at, owner_id, walker_id, dog_id FROM bookings
		WHERE owner_id = :probe_walker AND scheduled_at > :'chat_since'::timestamptz AND (status IN ('pending', 'confirmed', 'in_progress')
	OR (status = 'completed' AND ended_at > :'chat_cutoff'::timestamptz)
	OR (status = 'cancelled' AND paid_at IS NOT NULL AND cancelled_at > :'chat_cutoff'::timestamptz))) UNION ALL (SELECT id, code, status, scheduled_at, paid_at, owner_id, walker_id, dog_id FROM bookings
		WHERE walker_id = :probe_walker AND paid_at IS NOT NULL AND scheduled_at > :'chat_since'::timestamptz AND (status IN ('pending', 'confirmed', 'in_progress')
	OR (status = 'completed' AND ended_at > :'chat_cutoff'::timestamptz)
	OR (status = 'cancelled' AND paid_at IS NOT NULL AND cancelled_at > :'chat_cutoff'::timestamptz)))) AS b
	LEFT JOIN LATERAL (
		SELECT id, sender_id, body, image_url, sent_at, read_at FROM messages
		WHERE booking_id = b.id ORDER BY id DESC LIMIT 1
	) AS m ON true
	
	ORDER BY activity_at DESC, b.id DESC
	OFFSET 19 LIMIT 1
) AS p \gset

\echo
\echo chat_booking=:chat_booking chat_last_id=:chat_last_id chats_before=:chats_before_at,:chats_before_id

SELECT count(*) AS probe_walker_open_chats
FROM ((SELECT id, code, status, scheduled_at, paid_at, owner_id, walker_id, dog_id FROM bookings
		WHERE owner_id = :probe_walker AND scheduled_at > :'chat_since'::timestamptz AND (status IN ('pending', 'confirmed', 'in_progress')
	OR (status = 'completed' AND ended_at > :'chat_cutoff'::timestamptz)
	OR (status = 'cancelled' AND paid_at IS NOT NULL AND cancelled_at > :'chat_cutoff'::timestamptz))) UNION ALL (SELECT id, code, status, scheduled_at, paid_at, owner_id, walker_id, dog_id FROM bookings
		WHERE walker_id = :probe_walker AND paid_at IS NOT NULL AND scheduled_at > :'chat_since'::timestamptz AND (status IN ('pending', 'confirmed', 'in_progress')
	OR (status = 'completed' AND ended_at > :'chat_cutoff'::timestamptz)
	OR (status = 'cancelled' AND paid_at IS NOT NULL AND cancelled_at > :'chat_cutoff'::timestamptz)))) AS b;

\echo
\echo ==== chat.GetBooking (internal/chat/repository.go), longest probe-walker thread
:explain
SELECT id, owner_id, walker_id, status, paid_at, ended_at, cancelled_at
FROM bookings
WHERE id = :chat_booking AND :probe_walker IN (owner_id, walker_id);

\echo
\echo ==== chat.ListMessages (internal/chat/repository.go), longest probe-walker thread, first page
:explain
SELECT id, booking_id, sender_id, body, image_url, sent_at, read_at
FROM messages
WHERE booking_id = :chat_booking AND id < 9223372036854775807
ORDER BY id DESC
LIMIT 21;

\echo
\echo ==== chat.ListMessages (internal/chat/repository.go), longest probe-walker thread, page halfway down
:explain
SELECT id, booking_id, sender_id, body, image_url, sent_at, read_at
FROM messages
WHERE booking_id = :chat_booking AND id < :chat_before
ORDER BY id DESC
LIMIT 21;

\echo
\echo ==== chat.MarkRead (internal/chat/repository.go), probe-walker reads the whole thread
:explain
UPDATE messages SET read_at = now()
WHERE booking_id = :chat_booking AND sender_id <> :probe_walker AND read_at IS NULL AND id <= :chat_last_id;

\echo
\echo ==== chat.ListChats (internal/chat/repository.go), probe-walker, first page
:explain
SELECT p.booking_id, p.code, p.status, p.scheduled_at,
       u.id AS "counterpart.id", u.name AS "counterpart.name", u.avatar_path AS "counterpart.avatar_path",
       d.id AS "dog.id", d.name AS "dog.name", d.avatar_path AS "dog.avatar_path",
       p.last_id, p.last_sender_id, p.last_body, p.last_image_url, p.last_sent_at, p.last_read_at,
       unread.n AS unread_count, p.activity_at
FROM (
	SELECT b.id AS booking_id, b.code, b.status, b.scheduled_at, b.owner_id, b.walker_id, b.dog_id,
	       m.id AS last_id, m.sender_id AS last_sender_id, m.body AS last_body,
	       m.image_url AS last_image_url, m.sent_at AS last_sent_at, m.read_at AS last_read_at,
	       COALESCE(m.sent_at, b.paid_at) AS activity_at
	FROM ((SELECT id, code, status, scheduled_at, paid_at, owner_id, walker_id, dog_id FROM bookings
		WHERE owner_id = :probe_walker AND scheduled_at > :'chat_since'::timestamptz AND (status IN ('pending', 'confirmed', 'in_progress')
	OR (status = 'completed' AND ended_at > :'chat_cutoff'::timestamptz)
	OR (status = 'cancelled' AND paid_at IS NOT NULL AND cancelled_at > :'chat_cutoff'::timestamptz))) UNION ALL (SELECT id, code, status, scheduled_at, paid_at, owner_id, walker_id, dog_id FROM bookings
		WHERE walker_id = :probe_walker AND paid_at IS NOT NULL AND scheduled_at > :'chat_since'::timestamptz AND (status IN ('pending', 'confirmed', 'in_progress')
	OR (status = 'completed' AND ended_at > :'chat_cutoff'::timestamptz)
	OR (status = 'cancelled' AND paid_at IS NOT NULL AND cancelled_at > :'chat_cutoff'::timestamptz)))) AS b
	LEFT JOIN LATERAL (
		SELECT id, sender_id, body, image_url, sent_at, read_at FROM messages
		WHERE booking_id = b.id ORDER BY id DESC LIMIT 1
	) AS m ON true
	
	ORDER BY activity_at DESC, b.id DESC
	LIMIT 21
) AS p
JOIN users AS u ON u.id = CASE WHEN p.owner_id = :probe_walker THEN p.walker_id ELSE p.owner_id END
JOIN dogs AS d ON d.id = p.dog_id
CROSS JOIN LATERAL (
	SELECT count(*) AS n FROM messages
	WHERE booking_id = p.booking_id AND read_at IS NULL AND sender_id <> :probe_walker
) AS unread
ORDER BY p.activity_at DESC, p.booking_id DESC;

\echo
\echo ==== chat.ListChats (internal/chat/repository.go), probe-walker, second page
:explain
SELECT p.booking_id, p.code, p.status, p.scheduled_at,
       u.id AS "counterpart.id", u.name AS "counterpart.name", u.avatar_path AS "counterpart.avatar_path",
       d.id AS "dog.id", d.name AS "dog.name", d.avatar_path AS "dog.avatar_path",
       p.last_id, p.last_sender_id, p.last_body, p.last_image_url, p.last_sent_at, p.last_read_at,
       unread.n AS unread_count, p.activity_at
FROM (
	SELECT b.id AS booking_id, b.code, b.status, b.scheduled_at, b.owner_id, b.walker_id, b.dog_id,
	       m.id AS last_id, m.sender_id AS last_sender_id, m.body AS last_body,
	       m.image_url AS last_image_url, m.sent_at AS last_sent_at, m.read_at AS last_read_at,
	       COALESCE(m.sent_at, b.paid_at) AS activity_at
	FROM ((SELECT id, code, status, scheduled_at, paid_at, owner_id, walker_id, dog_id FROM bookings
		WHERE owner_id = :probe_walker AND scheduled_at > :'chat_since'::timestamptz AND (status IN ('pending', 'confirmed', 'in_progress')
	OR (status = 'completed' AND ended_at > :'chat_cutoff'::timestamptz)
	OR (status = 'cancelled' AND paid_at IS NOT NULL AND cancelled_at > :'chat_cutoff'::timestamptz))) UNION ALL (SELECT id, code, status, scheduled_at, paid_at, owner_id, walker_id, dog_id FROM bookings
		WHERE walker_id = :probe_walker AND paid_at IS NOT NULL AND scheduled_at > :'chat_since'::timestamptz AND (status IN ('pending', 'confirmed', 'in_progress')
	OR (status = 'completed' AND ended_at > :'chat_cutoff'::timestamptz)
	OR (status = 'cancelled' AND paid_at IS NOT NULL AND cancelled_at > :'chat_cutoff'::timestamptz)))) AS b
	LEFT JOIN LATERAL (
		SELECT id, sender_id, body, image_url, sent_at, read_at FROM messages
		WHERE booking_id = b.id ORDER BY id DESC LIMIT 1
	) AS m ON true
	WHERE (COALESCE(m.sent_at, b.paid_at), b.id) < (:'chats_before_at'::timestamptz, :chats_before_id)
	ORDER BY activity_at DESC, b.id DESC
	LIMIT 21
) AS p
JOIN users AS u ON u.id = CASE WHEN p.owner_id = :probe_walker THEN p.walker_id ELSE p.owner_id END
JOIN dogs AS d ON d.id = p.dog_id
CROSS JOIN LATERAL (
	SELECT count(*) AS n FROM messages
	WHERE booking_id = p.booking_id AND read_at IS NULL AND sender_id <> :probe_walker
) AS unread
ORDER BY p.activity_at DESC, p.booking_id DESC;

\echo
\echo ==== chat.ListChats (internal/chat/repository.go), probe-dual, first page
:explain
SELECT p.booking_id, p.code, p.status, p.scheduled_at,
       u.id AS "counterpart.id", u.name AS "counterpart.name", u.avatar_path AS "counterpart.avatar_path",
       d.id AS "dog.id", d.name AS "dog.name", d.avatar_path AS "dog.avatar_path",
       p.last_id, p.last_sender_id, p.last_body, p.last_image_url, p.last_sent_at, p.last_read_at,
       unread.n AS unread_count, p.activity_at
FROM (
	SELECT b.id AS booking_id, b.code, b.status, b.scheduled_at, b.owner_id, b.walker_id, b.dog_id,
	       m.id AS last_id, m.sender_id AS last_sender_id, m.body AS last_body,
	       m.image_url AS last_image_url, m.sent_at AS last_sent_at, m.read_at AS last_read_at,
	       COALESCE(m.sent_at, b.paid_at) AS activity_at
	FROM ((SELECT id, code, status, scheduled_at, paid_at, owner_id, walker_id, dog_id FROM bookings
		WHERE owner_id = :probe_dual AND scheduled_at > :'chat_since'::timestamptz AND (status IN ('pending', 'confirmed', 'in_progress')
	OR (status = 'completed' AND ended_at > :'chat_cutoff'::timestamptz)
	OR (status = 'cancelled' AND paid_at IS NOT NULL AND cancelled_at > :'chat_cutoff'::timestamptz))) UNION ALL (SELECT id, code, status, scheduled_at, paid_at, owner_id, walker_id, dog_id FROM bookings
		WHERE walker_id = :probe_dual AND paid_at IS NOT NULL AND scheduled_at > :'chat_since'::timestamptz AND (status IN ('pending', 'confirmed', 'in_progress')
	OR (status = 'completed' AND ended_at > :'chat_cutoff'::timestamptz)
	OR (status = 'cancelled' AND paid_at IS NOT NULL AND cancelled_at > :'chat_cutoff'::timestamptz)))) AS b
	LEFT JOIN LATERAL (
		SELECT id, sender_id, body, image_url, sent_at, read_at FROM messages
		WHERE booking_id = b.id ORDER BY id DESC LIMIT 1
	) AS m ON true
	
	ORDER BY activity_at DESC, b.id DESC
	LIMIT 21
) AS p
JOIN users AS u ON u.id = CASE WHEN p.owner_id = :probe_dual THEN p.walker_id ELSE p.owner_id END
JOIN dogs AS d ON d.id = p.dog_id
CROSS JOIN LATERAL (
	SELECT count(*) AS n FROM messages
	WHERE booking_id = p.booking_id AND read_at IS NULL AND sender_id <> :probe_dual
) AS unread
ORDER BY p.activity_at DESC, p.booking_id DESC;

\echo
\echo ==== chat.ListChats (internal/chat/repository.go), typical owner, first page
:explain
SELECT p.booking_id, p.code, p.status, p.scheduled_at,
       u.id AS "counterpart.id", u.name AS "counterpart.name", u.avatar_path AS "counterpart.avatar_path",
       d.id AS "dog.id", d.name AS "dog.name", d.avatar_path AS "dog.avatar_path",
       p.last_id, p.last_sender_id, p.last_body, p.last_image_url, p.last_sent_at, p.last_read_at,
       unread.n AS unread_count, p.activity_at
FROM (
	SELECT b.id AS booking_id, b.code, b.status, b.scheduled_at, b.owner_id, b.walker_id, b.dog_id,
	       m.id AS last_id, m.sender_id AS last_sender_id, m.body AS last_body,
	       m.image_url AS last_image_url, m.sent_at AS last_sent_at, m.read_at AS last_read_at,
	       COALESCE(m.sent_at, b.paid_at) AS activity_at
	FROM ((SELECT id, code, status, scheduled_at, paid_at, owner_id, walker_id, dog_id FROM bookings
		WHERE owner_id = :typical_owner AND scheduled_at > :'chat_since'::timestamptz AND (status IN ('pending', 'confirmed', 'in_progress')
	OR (status = 'completed' AND ended_at > :'chat_cutoff'::timestamptz)
	OR (status = 'cancelled' AND paid_at IS NOT NULL AND cancelled_at > :'chat_cutoff'::timestamptz))) UNION ALL (SELECT id, code, status, scheduled_at, paid_at, owner_id, walker_id, dog_id FROM bookings
		WHERE walker_id = :typical_owner AND paid_at IS NOT NULL AND scheduled_at > :'chat_since'::timestamptz AND (status IN ('pending', 'confirmed', 'in_progress')
	OR (status = 'completed' AND ended_at > :'chat_cutoff'::timestamptz)
	OR (status = 'cancelled' AND paid_at IS NOT NULL AND cancelled_at > :'chat_cutoff'::timestamptz)))) AS b
	LEFT JOIN LATERAL (
		SELECT id, sender_id, body, image_url, sent_at, read_at FROM messages
		WHERE booking_id = b.id ORDER BY id DESC LIMIT 1
	) AS m ON true
	
	ORDER BY activity_at DESC, b.id DESC
	LIMIT 21
) AS p
JOIN users AS u ON u.id = CASE WHEN p.owner_id = :typical_owner THEN p.walker_id ELSE p.owner_id END
JOIN dogs AS d ON d.id = p.dog_id
CROSS JOIN LATERAL (
	SELECT count(*) AS n FROM messages
	WHERE booking_id = p.booking_id AND read_at IS NULL AND sender_id <> :typical_owner
) AS unread
ORDER BY p.activity_at DESC, p.booking_id DESC;

\echo
\echo ==== chat.CountUnread (internal/chat/repository.go), probe-walker
:explain
SELECT COALESCE(sum(unread.n), 0)::bigint FROM ((SELECT id, code, status, scheduled_at, paid_at, owner_id, walker_id, dog_id FROM bookings
		WHERE owner_id = :probe_walker AND scheduled_at > :'chat_since'::timestamptz AND (status IN ('pending', 'confirmed', 'in_progress')
	OR (status = 'completed' AND ended_at > :'chat_cutoff'::timestamptz)
	OR (status = 'cancelled' AND paid_at IS NOT NULL AND cancelled_at > :'chat_cutoff'::timestamptz))) UNION ALL (SELECT id, code, status, scheduled_at, paid_at, owner_id, walker_id, dog_id FROM bookings
		WHERE walker_id = :probe_walker AND paid_at IS NOT NULL AND scheduled_at > :'chat_since'::timestamptz AND (status IN ('pending', 'confirmed', 'in_progress')
	OR (status = 'completed' AND ended_at > :'chat_cutoff'::timestamptz)
	OR (status = 'cancelled' AND paid_at IS NOT NULL AND cancelled_at > :'chat_cutoff'::timestamptz)))) AS b
CROSS JOIN LATERAL (
	SELECT count(*) AS n FROM messages
	WHERE booking_id = b.id AND read_at IS NULL AND sender_id <> :probe_walker
) AS unread;

\echo
\echo ==== chat.CountUnread (internal/chat/repository.go), probe-dual
:explain
SELECT COALESCE(sum(unread.n), 0)::bigint FROM ((SELECT id, code, status, scheduled_at, paid_at, owner_id, walker_id, dog_id FROM bookings
		WHERE owner_id = :probe_dual AND scheduled_at > :'chat_since'::timestamptz AND (status IN ('pending', 'confirmed', 'in_progress')
	OR (status = 'completed' AND ended_at > :'chat_cutoff'::timestamptz)
	OR (status = 'cancelled' AND paid_at IS NOT NULL AND cancelled_at > :'chat_cutoff'::timestamptz))) UNION ALL (SELECT id, code, status, scheduled_at, paid_at, owner_id, walker_id, dog_id FROM bookings
		WHERE walker_id = :probe_dual AND paid_at IS NOT NULL AND scheduled_at > :'chat_since'::timestamptz AND (status IN ('pending', 'confirmed', 'in_progress')
	OR (status = 'completed' AND ended_at > :'chat_cutoff'::timestamptz)
	OR (status = 'cancelled' AND paid_at IS NOT NULL AND cancelled_at > :'chat_cutoff'::timestamptz)))) AS b
CROSS JOIN LATERAL (
	SELECT count(*) AS n FROM messages
	WHERE booking_id = b.id AND read_at IS NULL AND sender_id <> :probe_dual
) AS unread;

\echo
\echo ==== chat.CountUnread (internal/chat/repository.go), typical owner
:explain
SELECT COALESCE(sum(unread.n), 0)::bigint FROM ((SELECT id, code, status, scheduled_at, paid_at, owner_id, walker_id, dog_id FROM bookings
		WHERE owner_id = :typical_owner AND scheduled_at > :'chat_since'::timestamptz AND (status IN ('pending', 'confirmed', 'in_progress')
	OR (status = 'completed' AND ended_at > :'chat_cutoff'::timestamptz)
	OR (status = 'cancelled' AND paid_at IS NOT NULL AND cancelled_at > :'chat_cutoff'::timestamptz))) UNION ALL (SELECT id, code, status, scheduled_at, paid_at, owner_id, walker_id, dog_id FROM bookings
		WHERE walker_id = :typical_owner AND paid_at IS NOT NULL AND scheduled_at > :'chat_since'::timestamptz AND (status IN ('pending', 'confirmed', 'in_progress')
	OR (status = 'completed' AND ended_at > :'chat_cutoff'::timestamptz)
	OR (status = 'cancelled' AND paid_at IS NOT NULL AND cancelled_at > :'chat_cutoff'::timestamptz)))) AS b
CROSS JOIN LATERAL (
	SELECT count(*) AS n FROM messages
	WHERE booking_id = b.id AND read_at IS NULL AND sender_id <> :typical_owner
) AS unread;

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
