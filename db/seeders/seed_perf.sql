-- Performance seed for the dogwalk database: a large, realistically shaped
-- dataset for checking query plans (then run seed_perf_bench.sql).
--
--   psql "$PERF_DATABASE_URL" -f dogwalk/seed_perf.sql
--   psql "$PERF_DATABASE_URL" -v users=20000 -v bookings=200000 -f dogwalk/seed_perf.sql   # smoke run
--   psql "$PERF_DATABASE_URL" -v walkers=0.6 -v accepting=1 -f dogwalk/seed_perf.sql       # denser search
--
-- !! DESTRUCTIVE: it TRUNCATEs every table first (and resets ids). Point it at
-- a scratch database with all migrations applied (e.g. dogwalk_perf), never
-- at your dev database: it replaces seed.sql's demo accounts.
--
-- Size: `users` (default 1,000,000) and `bookings` (default 10,000,000); the
-- rest follows from them. At the defaults that's ~300k walker profiles,
-- ~1.4M dogs, ~10M payments, ~16M reviews, ~8M dog reviews, ~8M earnings and
-- ~13M chat messages.
-- Expect tens of minutes and roughly 10-15 GB of disk, plus as much WAL while
-- it runs (estimates, not measured). bookings must stay under ~60M: the
-- booking-code math is bigint.
--
-- Everything up to COMMIT runs in one transaction, schema changes included:
-- if anything fails, the database is left exactly as it was.
--
-- Deterministic: every "random" value is a hash of the row's number
-- (pg_temp.rnd), so reruns produce the same data, apart from timestamps,
-- which are relative to now() like seed.sql's.
--
-- Every account's password is: password123
--
-- Bulk accounts are user<n>@perf.test. Probe accounts, for the bench (all in
-- central Jakarta, the densest area):
--
--   probe-walker@perf.test  accepting walker, 50 km radius, 0.5% of all bookings
--                           (~50k) as walker: the most reviews and earnings
--   probe-owner@perf.test   3 dogs, 0.05% of all bookings (~5k) as owner
--   probe-dual@perf.test    both sides: 0.2% as walker, 0.02% as owner (1 dog)
--   probe-new@perf.test     no dogs, bookings or walker profile: the baseline
--
-- Shape of the bulk data:
--   users     clustered on 8 Indonesian cities (Jakarta ~50%); ~3% have no
--             location (no dogs or walker profile, like a brand-new account)
--   walkers   `walkers` (default 0.31) of located users; radius mostly 3-10 km;
--             `accepting` (default 0.85) of them accepting bookings, i.e. in
--             the partial index matchmaking searches. walkers must be > 0
--   dogs      ~60% of located users own 1-4; ~5% soft-deleted
--   bookings  spread over the past 2 years to 14 days ahead, ids roughly in
--             time order. Walkers are picked skewed: the busiest bulk walker has
--             ~0.2% of all bookings, a typical one a few dozen. Mostly
--             completed; the live statuses (awaiting_payment, pending,
--             confirmed, in_progress) are ~2% of the table, as in production,
--             with small overdue backlogs for every worker sweep. Overlapping
--             slots for one walker are NOT prevented (irrelevant to plans).
--   payments  one per booking past awaiting_payment, derived like seed.sql's;
--             ~5% also have an earlier abandoned (expired) checkout
--   reviews   one per review flag set on a completed booking (~1% still owed)
--   earnings  per completed walk, late cancellation and owner no-show, at
--             internal/earning's 10% fee and 20% late penalty
--   messages  on the bookings internal/chat opens a chat for (paid, and not
--             rejected/expired): 70% of open chats and 25% of closed ones have
--             a thread, mostly 1-12 messages, 1% 50-200. Open chats leave the
--             last 0-3 unread, 10% of closed ones the last 1. probe-walker's
--             future confirmed bookings (~700 open chats) are ListChats' worst case

\set ON_ERROR_STOP on
\if :{?users}
\else
    \set users 1000000
\endif
\if :{?bookings}
\else
    \set bookings 10000000
\endif
\if :{?walkers}
\else
    \set walkers 0.31
\endif
\if :{?accepting}
\else
    \set accepting 0.85
\endif
\timing on
\pset pager off

-- Bulk-load settings, this session only. work_mem is large so the bookings
-- joins hash in a single batch, which keeps the generated rows (and so the
-- ids) in time order.
SET synchronous_commit = off;
SET maintenance_work_mem = '1GB';
SET work_mem = '512MB';
SET client_min_messages = warning;

BEGIN;

TRUNCATE users, dogs, walker_profiles, bookings, payments, reviews, dog_reviews, walker_earnings, messages
    RESTART IDENTITY CASCADE;

-- ---------------------------------------------------------------- helpers
-- Temporary (pg_temp) functions, gone when the session ends.

-- A deterministic pseudo-random number in [0, 1) for (key, salt). Each
-- column draws with its own salt, so a row's draws are independent.
CREATE FUNCTION pg_temp.rnd(k bigint, salt bigint) RETURNS float8
LANGUAGE sql IMMUTABLE AS $$
    SELECT (hashint8extended(k, salt) & 9007199254740991)::float8 / 9007199254740992
$$;

-- A deterministic element of arr for (key, salt).
CREATE FUNCTION pg_temp.pick(arr anyarray, k bigint, salt bigint) RETURNS anyelement
LANGUAGE sql IMMUTABLE AS $$
    SELECT arr[1 + floor(pg_temp.rnd(k, salt) * cardinality(arr))::int]
$$;

-- The elements of arr, each kept with probability p (may be empty).
CREATE FUNCTION pg_temp.subset(arr text[], p float8, k bigint, salt bigint) RETURNS text[]
LANGUAGE sql IMMUTABLE AS $$
    SELECT ARRAY(SELECT v FROM unnest(arr) WITH ORDINALITY AS t (v, i)
                 WHERE pg_temp.rnd(k, salt * 16 + i) < p ORDER BY i)
$$;

-- subset, but never empty (falls back to one element).
CREATE FUNCTION pg_temp.subset1(arr text[], p float8, k bigint, salt bigint) RETURNS text[]
LANGUAGE sql IMMUTABLE AS $$
    SELECT CASE WHEN cardinality(s) > 0 THEN s ELSE ARRAY[pg_temp.pick(arr, k, salt)] END
    FROM (SELECT pg_temp.subset(arr, p, k, salt) AS s) AS x
$$;

-- A 1-5 rating, skewed toward 5 like real reviews.
CREATE FUNCTION pg_temp.rating(k bigint, salt bigint) RETURNS int
LANGUAGE sql IMMUTABLE AS $$
    SELECT 1 + width_bucket(pg_temp.rnd(k, salt), '{0.05,0.10,0.20,0.45}'::float8[])
$$;

-- A booking code: 8 letters, unique per n. n * P mod 26^8 is a bijection
-- (P is coprime to 26), so codes never collide and don't look sequential.
CREATE FUNCTION pg_temp.letters(x bigint) RETURNS text
LANGUAGE sql IMMUTABLE AS $$
    SELECT chr(65 + (x % 26)::int)
        || chr(65 + (x / 26 % 26)::int)
        || chr(65 + (x / 676 % 26)::int)
        || chr(65 + (x / 17576 % 26)::int)
        || chr(65 + (x / 456976 % 26)::int)
        || chr(65 + (x / 11881376 % 26)::int)
        || chr(65 + (x / 308915776 % 26)::int)
        || chr(65 + (x / 8031810176 % 26)::int)
$$;

CREATE FUNCTION pg_temp.code(n bigint) RETURNS text
LANGUAGE sql IMMUTABLE AS $$
    SELECT pg_temp.letters(n * 137438953447 % 208827064576)
$$;

-- A coordinate scattered around centre: the sum of three uniforms, so
-- roughly normal with a standard deviation of spread / 2 degrees.
CREATE FUNCTION pg_temp.scatter(centre float8, spread float8, k bigint, salt bigint) RETURNS numeric
LANGUAGE sql IMMUTABLE AS $$
    SELECT round((centre + (pg_temp.rnd(k, salt) + pg_temp.rnd(k, salt + 1)
                          + pg_temp.rnd(k, salt + 2) - 1.5) * spread)::numeric, 6)
$$;

-- ---------------------------------------------------------------- drop constraints and indexes
-- Loading bare tables is far faster than maintaining ~30 indexes and
-- checking every FK row by row. The definitions are read from the catalog,
-- so this never drifts from the migrations, and re-adding them at the end
-- re-validates the whole dataset (FKs, UNIQUEs) in one pass. Primary keys
-- stay.

CREATE TEMP TABLE perf_ddl (step int, drop_sql text, create_sql text) ON COMMIT DROP;

INSERT INTO perf_ddl
SELECT CASE c.contype WHEN 'f' THEN 1 ELSE 2 END,
       format('ALTER TABLE %s DROP CONSTRAINT %I', c.conrelid::regclass, c.conname),
       format('ALTER TABLE %s ADD CONSTRAINT %I %s', c.conrelid::regclass, c.conname, pg_get_constraintdef(c.oid))
FROM pg_constraint AS c
WHERE c.conrelid = ANY ('{users,dogs,walker_profiles,bookings,payments,reviews,dog_reviews,walker_earnings,messages}'::regclass[])
  AND c.contype IN ('f', 'u');

INSERT INTO perf_ddl
SELECT 3, format('DROP INDEX %s', i.indexrelid::regclass), pg_get_indexdef(i.indexrelid)
FROM pg_index AS i
WHERE i.indrelid = ANY ('{users,dogs,walker_profiles,bookings,payments,reviews,dog_reviews,walker_earnings,messages}'::regclass[])
  AND NOT EXISTS (
      SELECT 1 FROM pg_constraint AS c
      WHERE c.conindid = i.indexrelid AND c.contype IN ('p', 'u', 'x')
  );

-- FKs first (one could depend on a UNIQUE), then UNIQUEs, then plain indexes.
DO $$
DECLARE r record;
BEGIN
    FOR r IN SELECT drop_sql FROM perf_ddl ORDER BY step LOOP
        EXECUTE r.drop_sql;
    END LOOP;
END $$;

SELECT CASE step WHEN 1 THEN 'foreign keys' WHEN 2 THEN 'unique constraints' ELSE 'indexes' END AS dropped,
       count(*)
FROM perf_ddl GROUP BY step ORDER BY step;

-- ---------------------------------------------------------------- probe accounts
-- Inserted first, so they get the lowest ids; the bookings insert routes a
-- fixed share of bookings to them.

INSERT INTO users (email, password_hash, name, phone, address, latitude, longitude, created_at, updated_at) VALUES
    ('probe-walker@perf.test', '$2a$10$NxurPnmwScxCwW.ALslOce60OBMrBvrwEUbk/cSl1oopSCZcolqkm',
     'Probe Walker', '+6281299990001', 'Jl. Medan Merdeka Barat 1, Gambir, Jakarta Pusat', -6.175400, 106.827200,
     now() - interval '3 years', now() - interval '3 years'),
    ('probe-owner@perf.test', '$2a$10$NxurPnmwScxCwW.ALslOce60OBMrBvrwEUbk/cSl1oopSCZcolqkm',
     'Probe Owner', '+6281299990002', 'Jl. Kebon Sirih 20, Menteng, Jakarta Pusat', -6.182000, 106.830000,
     now() - interval '3 years', now() - interval '3 years'),
    ('probe-dual@perf.test', '$2a$10$NxurPnmwScxCwW.ALslOce60OBMrBvrwEUbk/cSl1oopSCZcolqkm',
     'Probe Dual', '+6281299990003', 'Jl. M.H. Thamrin 10, Menteng, Jakarta Pusat', -6.190000, 106.823000,
     now() - interval '3 years', now() - interval '3 years'),
    ('probe-new@perf.test', '$2a$10$NxurPnmwScxCwW.ALslOce60OBMrBvrwEUbk/cSl1oopSCZcolqkm',
     'Probe New', '+6281299990004', 'Jl. Cikini Raya 5, Menteng, Jakarta Pusat', -6.192000, 106.838000,
     now() - interval '1 day', now() - interval '1 day');

SELECT max(id) FILTER (WHERE email = 'probe-walker@perf.test') AS probe_walker,
       max(id) FILTER (WHERE email = 'probe-owner@perf.test')  AS probe_owner,
       max(id) FILTER (WHERE email = 'probe-dual@perf.test')   AS probe_dual,
       max(id)                                                  AS probe_last_user
FROM users \gset

INSERT INTO walker_profiles (
    user_id, service_radius_km, accepted_sizes, accepted_energy_levels, handled_leash_behaviors,
    handled_temperaments, accepted_age_groups, handles_reactive_dogs, handles_escape_artists,
    accepting_bookings, location, created_at, updated_at
)
SELECT u.id, v.radius, '{toy,small,medium,large,giant}', '{low,moderate,high,very_high}',
       '{calm,pulls,lunges,reactive}', '{independent,stubborn,aloof}', '{young,adult,senior}', true, true, true,
       ST_SetSRID(ST_MakePoint(u.longitude::float8, u.latitude::float8), 4326)::geography,
       u.created_at, u.created_at
FROM users AS u
JOIN (VALUES (:probe_walker, 50), (:probe_dual, 10)) AS v (user_id, radius) ON v.user_id = u.id;

INSERT INTO dogs (
    owner_id, name, breed, sex, birth_date, size, energy_level, leash_behavior, temperament,
    is_reactive, is_escape_artist, avg_walk_time_minutes,
    feeding_permissions, special_needs, vaccination_info, other_notes, created_at, updated_at
) VALUES
    (:probe_owner, 'Probe A', 'Beagle', 'male', '2020-01-01', 'medium', 'moderate', 'pulls', 'stubborn',
     false, false, 30, '', '', 'Up to date.', '', now() - interval '3 years', now() - interval '3 years'),
    (:probe_owner, 'Probe B', 'Toy Poodle', 'female', '2021-01-01', 'toy', 'high', 'calm', 'aloof',
     false, false, 45, '', '', 'Up to date.', '', now() - interval '3 years', now() - interval '3 years'),
    (:probe_owner, 'Probe C', 'Golden Retriever', 'male', '2019-01-01', 'large', 'very_high', 'lunges', 'independent',
     true, true, 60, '', '', 'Up to date.', '', now() - interval '3 years', now() - interval '3 years'),
    (:probe_dual, 'Probe D', 'Shih Tzu', 'female', '2022-01-01', 'small', 'low', 'calm', 'stubborn',
     false, false, 20, '', '', 'Up to date.', '', now() - interval '3 years', now() - interval '3 years');

-- probe-owner's dogs are probe_owner_dog .. probe_owner_dog + 2.
SELECT min(id) FILTER (WHERE owner_id = :probe_owner) AS probe_owner_dog,
       max(id) FILTER (WHERE owner_id = :probe_dual)  AS probe_dual_dog
FROM dogs \gset

-- ---------------------------------------------------------------- users
-- City i: centre, spread (degrees), cumulative share (Jakarta takes half).

INSERT INTO users (email, password_hash, name, phone, address, latitude, longitude, created_at, updated_at)
SELECT 'user' || g || '@perf.test',
       '$2a$10$NxurPnmwScxCwW.ALslOce60OBMrBvrwEUbk/cSl1oopSCZcolqkm',
       pg_temp.pick('{Andi,Ayu,Bayu,Bima,Citra,Dian,Dimas,Eka,Fajar,Fitri,Gilang,Hana,Hendra,Indra,Intan,Joko,Kartika,Lestari,Made,Maya,Nanda,Nur,Putri,Rafi,Rina,Sari,Taufik,Tika,Wahyu,Yudi}'::text[], g, 101)
           || ' ' ||
       pg_temp.pick('{Wijaya,Santoso,Lestari,Pratama,Saputra,Nugroho,Hidayat,Kusuma,Setiawan,Gunawan,Halim,Siregar,Nasution,Simanjuntak,Wibowo,Susanto,Purnomo,Hartono,Utomo,Permana,Rahman,Sitompul,Tanjung,Kurniawan,Suryadi,Firmansyah,Maulana,Putra,Anggraini,Budiman}'::text[], g, 102),
       '+62812' || lpad(g::text, 8, '0'),
       CASE WHEN located THEN
           'Jl. ' || pg_temp.pick('{Sudirman,Thamrin,"Gatot Subroto",Diponegoro,"Ahmad Yani",Pemuda,Merdeka,Pahlawan,Veteran,"Gajah Mada","Hayam Wuruk",Kartini,"Imam Bonjol",Cendrawasih,Melati,Mawar,Kenanga,Anggrek,Flamboyan,Cempaka}'::text[], g, 103)
           || ' No. ' || (1 + floor(pg_temp.rnd(g, 104) * 200))::int || ', '
           || ('{Jakarta,Surabaya,Bandung,Medan,Denpasar,Yogyakarta,Semarang,Makassar}'::text[])[city]
       END,
       CASE WHEN located THEN
           pg_temp.scatter(('{-6.2000,-7.2575,-6.9175,3.5952,-8.6705,-7.7956,-6.9667,-5.1477}'::float8[])[city],
                           ('{0.24,0.12,0.10,0.10,0.10,0.08,0.08,0.08}'::float8[])[city], g, 110)
       END,
       CASE WHEN located THEN
           pg_temp.scatter(('{106.8166,112.7521,107.6191,98.6722,115.2126,110.3695,110.4167,119.4327}'::float8[])[city],
                           ('{0.24,0.12,0.10,0.10,0.10,0.08,0.08,0.08}'::float8[])[city], g, 120)
       END,
       created,
       created
FROM (
    SELECT g,
           1 + width_bucket(pg_temp.rnd(g, 105), '{0.50,0.62,0.72,0.80,0.87,0.92,0.97}'::float8[]) AS city,
           pg_temp.rnd(g, 106) >= 0.03 AS located,
           -- Everyone signed up before the booking history starts (2 years ago).
           now() - interval '3 years' + interval '1 year' * pg_temp.rnd(g, 107) AS created
    FROM generate_series(1, :users) AS g
) AS u;

-- ---------------------------------------------------------------- walker profiles

INSERT INTO walker_profiles (
    user_id, service_radius_km, accepted_sizes, accepted_energy_levels, handled_leash_behaviors,
    handled_temperaments, accepted_age_groups, handles_reactive_dogs, handles_escape_artists,
    accepting_bookings, location, created_at, updated_at
)
SELECT u.id,
       CASE width_bucket(pg_temp.rnd(u.id, 202), '{0.70,0.95}'::float8[])
           WHEN 0 THEN 3 + floor(pg_temp.rnd(u.id, 203) * 8)::int     -- 3-10 km
           WHEN 1 THEN 11 + floor(pg_temp.rnd(u.id, 203) * 20)::int    -- 11-30 km
           ELSE 31 + floor(pg_temp.rnd(u.id, 203) * 20)::int           -- 31-50 km
       END,
       pg_temp.subset1('{toy,small,medium,large,giant}', 0.6, u.id, 210),
       pg_temp.subset1('{low,moderate,high,very_high}', 0.6, u.id, 211),
       pg_temp.subset1('{calm,pulls,lunges,reactive}', 0.5, u.id, 212),
       pg_temp.subset('{independent,stubborn,aloof}', 0.5, u.id, 213),   -- ranking only, may be empty
       pg_temp.subset1('{young,adult,senior}', 0.7, u.id, 214),
       pg_temp.rnd(u.id, 204) < 0.30,
       pg_temp.rnd(u.id, 205) < 0.40,
       pg_temp.rnd(u.id, 206) < :accepting,
       -- Built the way internal/user's usersPoint builds it: longitude first.
       ST_SetSRID(ST_MakePoint(u.longitude::float8, u.latitude::float8), 4326)::geography,
       u.created_at + interval '30 days' * pg_temp.rnd(u.id, 207),
       u.created_at + interval '30 days' * pg_temp.rnd(u.id, 207)
FROM users AS u
WHERE u.id > :probe_last_user
  AND u.latitude IS NOT NULL
  AND pg_temp.rnd(u.id, 201) < :walkers;

-- ---------------------------------------------------------------- dogs
-- Breed and size share an index into their arrays, so they go together.

INSERT INTO dogs (
    owner_id, name, breed, sex, birth_date, size, energy_level, leash_behavior, temperament,
    is_reactive, is_escape_artist, avg_walk_time_minutes,
    feeding_permissions, special_needs, vaccination_info, other_notes, deleted_at, created_at, updated_at
)
SELECT owner_id,
       pg_temp.pick('{Mochi,Kopi,Bruno,Luna,Bella,Max,Coco,Milo,Lucky,Rocky,Choco,Cookie,Buddy,Daisy,Oreo,Simba,Nala,Teddy,Bobby,Snowy,Ginger,Pepper,Toby,Lola,Charlie,Molly,Zeus,Leo,Kiki,Boba}'::text[], k, 301),
       ('{Chihuahua,Pomeranian,"Toy Poodle","Shih Tzu",Pug,Beagle,Corgi,"Shiba Inu","Border Collie",Kintamani,"Golden Retriever",Labrador,"Siberian Husky","German Shepherd","Great Dane"}'::text[])[breed],
       CASE WHEN pg_temp.rnd(k, 302) < 0.5 THEN 'male' ELSE 'female' END,
       current_date - floor(pg_temp.rnd(k, 303) * 16 * 365)::int,
       ('{toy,toy,toy,small,small,medium,medium,medium,medium,medium,large,large,large,large,giant}'::text[])[breed],
       pg_temp.pick('{low,moderate,high,very_high}'::text[], k, 304),
       leash,
       pg_temp.pick('{independent,stubborn,aloof}'::text[], k, 305),
       leash = 'reactive' OR pg_temp.rnd(k, 306) < 0.05,
       pg_temp.rnd(k, 307) < 0.08,
       pg_temp.pick('{20,30,45,60,90}'::int[], k, 308),
       CASE WHEN pg_temp.rnd(k, 309) < 0.2 THEN 'One small treat after the walk is fine.' ELSE '' END,
       CASE WHEN pg_temp.rnd(k, 310) < 0.1 THEN 'Sensitive joints: avoid stairs and long runs.' ELSE '' END,
       CASE WHEN pg_temp.rnd(k, 311) < 0.7 THEN 'Rabies and DHPP up to date.' ELSE '' END,
       '',
       CASE WHEN pg_temp.rnd(k, 312) < 0.05 THEN now() - interval '365 days' * pg_temp.rnd(k, 313) END,
       created,
       created
FROM (
    SELECT u.id AS owner_id, u.id * 8 + i AS k,
           1 + floor(pg_temp.rnd(u.id * 8 + i, 320) * 15)::int AS breed,
           ('{calm,calm,calm,calm,pulls,pulls,pulls,lunges,lunges,reactive}'::text[])
               [1 + floor(pg_temp.rnd(u.id * 8 + i, 321) * 10)::int] AS leash,
           u.created_at + interval '60 days' * pg_temp.rnd(u.id * 8 + i, 322) AS created
    FROM users AS u
    CROSS JOIN LATERAL generate_series(1, 1 + width_bucket(pg_temp.rnd(u.id, 331), '{0.60,0.85,0.95}'::float8[])) AS i
    WHERE u.id > :probe_last_user
      AND u.latitude IS NOT NULL
      AND pg_temp.rnd(u.id, 330) < 0.60
    ORDER BY u.id, i
) AS d;

-- ---------------------------------------------------------------- booking lookups
-- Narrow temp tables for the bookings insert to hash-join against.

-- The walkers a bulk booking can pick, shuffled; booking walker n is skewed
-- toward n = 1. The probes get their share separately.
CREATE TEMP TABLE perf_walkers ON COMMIT DROP AS
SELECT row_number() OVER (ORDER BY pg_temp.rnd(user_id, 240)) AS n, user_id
FROM walker_profiles
WHERE user_id > :probe_last_user;
ALTER TABLE perf_walkers ADD PRIMARY KEY (n);

-- Each dog with what a booking snapshots from it and its owner.
CREATE TEMP TABLE perf_dogs ON COMMIT DROP AS
SELECT d.id, d.owner_id, d.avg_walk_time_minutes AS dur, u.address, u.latitude, u.longitude
FROM dogs AS d
JOIN users AS u ON u.id = d.owner_id;
ALTER TABLE perf_dogs ADD PRIMARY KEY (id);

ANALYZE perf_walkers;
ANALYZE perf_dogs;

SELECT (SELECT count(*) FROM perf_walkers) AS n_walkers,
       (SELECT max(id) FROM dogs) AS n_dogs \gset

-- ---------------------------------------------------------------- bookings
-- Built up in steps, one CTE each. OFFSET 0 keeps each step a separate plan
-- node, so its columns are computed once per row rather than re-expanded
-- into every expression that uses them.
--
-- Timeline rules follow the app (internal/booking): payment window 30 min,
-- acceptance window 20 min, late after 15 min, owner cancellation refunded
-- 50% inside 2 h, owner no-show wait 15 min, end reminder 15 min after the
-- planned end, auto-end at 2x the duration, price 50000.
--
-- Status mix by when the walk is scheduled:
--   future         80% confirmed, 7% cancelled, 4% payment_expired, 3% rejected,
--                  2% expired, 2% pending, 2% awaiting_payment. The pending and
--                  unpaid ones were requested in the last ~40 min, so some are
--                  already overdue (expiry sweep backlog).
--   last 3 hours   85% walked (completed / in progress / not started yet),
--                  10% confirmed but never started (late and no-show sweep
--                  backlog), 5% cancelled by the walker
--   older          80% completed, 7% cancelled, 5% payment_expired, 4% rejected,
--                  4% expired
-- Cancellations: 30% owner before paying, 20% owner while pending, 25% owner
-- after acceptance, 13% walker, 12% system no-show (walker 70%, owner 30%;
-- only once the slot is over, else it's a walker cancellation).

INSERT INTO bookings (
    code, owner_id, walker_id, dog_id, status, scheduled_at, duration_minutes,
    address, latitude, longitude, instructions, total_price,
    requested_at, payment_deadline_at, paid_at, acceptance_deadline_at, responded_at,
    start_code, owner_missing_at, started_at, ended_at, ended_by, end_reminded_at,
    cancelled_at, cancellation_reason, cancelled_by, refund_amount, is_late,
    owner_reviewed_at, walker_reviewed_at, created_at, updated_at
)
WITH
-- The slot, on the :00/:30 grid, spread evenly (so ids follow time) from
-- 730 days ago to 14 days ahead; the bulk walker draw (skewed toward n = 1).
s0 AS (
    SELECT g,
           date_bin('30 minutes',
                    now() - interval '730 days'
                        + interval '744 days' * ((g - 1 + pg_temp.rnd(g, 401)) / :bookings::float8),
                    timestamptz '2000-01-01 00:00+00') AS s,
           least(1 + floor(:n_walkers * pg_temp.rnd(g, 405) ^ 2)::bigint, :n_walkers) AS wn
    FROM generate_series(1, :bookings::bigint) AS g
    OFFSET 0
),
-- Dog, walker and coarse status. 'walked' becomes completed / in_progress /
-- confirmed in s5, once the walk's times are known.
s1 AS (
    SELECT g, s, wn,
           CASE WHEN pg_temp.rnd(g, 402) < 0.0005 THEN :probe_owner_dog + floor(pg_temp.rnd(g, 403) * 3)::bigint
                WHEN pg_temp.rnd(g, 402) < 0.0007 THEN :probe_dual_dog
                ELSE 1 + floor(pg_temp.rnd(g, 403) * :n_dogs)::bigint
           END AS dog_id,
           CASE WHEN pg_temp.rnd(g, 404) < 0.005 THEN :probe_walker
                WHEN pg_temp.rnd(g, 404) < 0.007 THEN :probe_dual
                ELSE w.user_id
           END AS walker_pick,
           CASE
               WHEN s >= now() THEN
                   CASE width_bucket(pg_temp.rnd(g, 410), '{0.80,0.87,0.91,0.94,0.96,0.98}'::float8[])
                       WHEN 0 THEN 'confirmed' WHEN 1 THEN 'cancelled' WHEN 2 THEN 'payment_expired'
                       WHEN 3 THEN 'rejected' WHEN 4 THEN 'expired' WHEN 5 THEN 'pending'
                       ELSE 'awaiting_payment'
                   END
               WHEN s >= now() - interval '3 hours' THEN
                   CASE width_bucket(pg_temp.rnd(g, 410), '{0.85,0.95}'::float8[])
                       WHEN 0 THEN 'walked' WHEN 1 THEN 'confirmed' ELSE 'cancelled'
                   END
               ELSE
                   CASE width_bucket(pg_temp.rnd(g, 410), '{0.80,0.87,0.92,0.96}'::float8[])
                       WHEN 0 THEN 'walked' WHEN 1 THEN 'cancelled' WHEN 2 THEN 'payment_expired'
                       WHEN 3 THEN 'rejected' ELSE 'expired'
                   END
           END AS status0,
           pg_temp.rnd(g, 413) < 0.05 AS late
    FROM s0
    JOIN perf_walkers AS w ON w.n = s0.wn
    OFFSET 0
),
-- Owner and snapshot from the dog; never book yourself (fall back to the
-- next walker); how a cancellation happened.
s2 AS (
    SELECT g, s, dog_id, d.owner_id, d.dur, d.address, d.latitude, d.longitude, status0, late,
           CASE WHEN walker_pick <> d.owner_id THEN walker_pick ELSE w.user_id END AS walker_id,
           CASE WHEN status0 = 'cancelled' THEN
               CASE
                   WHEN s <= now() AND s >= now() - interval '3 hours' THEN 'walker'
                   WHEN pg_temp.rnd(g, 411) < 0.30 THEN 'unpaid'
                   WHEN pg_temp.rnd(g, 411) < 0.50 THEN 'pending'
                   WHEN pg_temp.rnd(g, 411) < 0.75 THEN 'owner'
                   WHEN pg_temp.rnd(g, 411) < 0.88 THEN 'walker'
                   WHEN s + make_interval(mins => d.dur) > now() THEN 'walker'
                   WHEN pg_temp.rnd(g, 412) < 0.70 THEN 'noshow_walker'
                   ELSE 'noshow_owner'
               END
           END AS ck
    FROM s1
    JOIN perf_dogs AS d ON d.id = s1.dog_id
    JOIN perf_walkers AS w ON w.n = s1.wn % :n_walkers + 1
    OFFSET 0
),
-- Requested: live requests in the last ~40 min, everything else 1 h - 7 days
-- before the slot and at least 40 min ago (so its windows have closed).
s3 AS (
    SELECT s2.*,
           CASE status0
               WHEN 'awaiting_payment' THEN now() - interval '40 minutes' * pg_temp.rnd(g, 421)
               WHEN 'pending' THEN now() - interval '3 minutes' - interval '30 minutes' * pg_temp.rnd(g, 421)
               ELSE least(s - interval '1 hour' - interval '7 days' * pg_temp.rnd(g, 420) ^ 2,
                          now() - interval '40 minutes' - interval '1 day' * pg_temp.rnd(g, 421))
           END AS req
    FROM s2
    OFFSET 0
),
s4 AS (
    SELECT s3.*,
           CASE
               WHEN status0 IN ('awaiting_payment', 'payment_expired') OR ck = 'unpaid' THEN NULL
               WHEN status0 = 'pending' THEN req + interval '2 minutes'
               ELSE req + interval '1 minute' + interval '9 minutes' * pg_temp.rnd(g, 422)
           END AS paid
    FROM s3
    OFFSET 0
),
s5 AS (
    SELECT s4.*,
           CASE WHEN status0 IN ('confirmed', 'walked', 'rejected') OR ck IN ('owner', 'walker', 'noshow_walker', 'noshow_owner')
                THEN paid + interval '1 minute' + interval '14 minutes' * pg_temp.rnd(g, 423)
           END AS resp,
           CASE WHEN status0 = 'walked' THEN
               CASE WHEN late THEN s + interval '16 minutes' + interval '14 minutes' * pg_temp.rnd(g, 431)
                    ELSE s + interval '10 minutes' * pg_temp.rnd(g, 431)
               END
           END AS started0,
           CASE WHEN status0 = 'walked' THEN
               CASE WHEN pg_temp.rnd(g, 432) < 0.02 THEN 'system' ELSE 'walker' END
           END AS ended_by0,
           CASE
               WHEN ck = 'noshow_owner' THEN s + interval '5 minutes' + interval '10 minutes' * pg_temp.rnd(g, 433)
               WHEN status0 = 'confirmed' AND s + interval '5 minutes' <= now() AND pg_temp.rnd(g, 433) < 0.15
                   THEN s + interval '5 minutes'
           END AS owner_missing
    FROM s4
    OFFSET 0
),
s6 AS (
    SELECT s5.*,
           CASE WHEN ended_by0 = 'system' THEN started0 + make_interval(mins => 2 * dur)
                ELSE started0 + make_interval(mins => dur) * (0.85 + 0.25 * pg_temp.rnd(g, 434))
           END AS ended0
    FROM s5
    OFFSET 0
),
-- Final status and cancellation time.
s7 AS (
    SELECT s6.*,
           CASE WHEN status0 = 'walked' THEN
               CASE WHEN started0 > now() THEN 'confirmed'
                    WHEN ended0 <= now() THEN 'completed'
                    ELSE 'in_progress'
               END
               ELSE status0
           END AS status,
           CASE ck
               WHEN 'unpaid' THEN req + interval '1 minute' + interval '24 minutes' * pg_temp.rnd(g, 430)
               WHEN 'pending' THEN paid + interval '1 minute' + interval '14 minutes' * pg_temp.rnd(g, 430)
               WHEN 'owner' THEN greatest(resp + interval '1 minute', least(s - interval '2 days' * pg_temp.rnd(g, 430), now()))
               WHEN 'walker' THEN greatest(resp + interval '1 minute', least(s - interval '2 days' * pg_temp.rnd(g, 430), now()))
               WHEN 'noshow_walker' THEN s + make_interval(mins => dur)
               WHEN 'noshow_owner' THEN least(owner_missing + interval '15 minutes', s + make_interval(mins => dur))
           END AS cancelled
    FROM s6
    OFFSET 0
),
-- Everything that follows from the final status.
s8 AS (
    SELECT s7.*,
           CASE WHEN status IN ('in_progress', 'completed') THEN started0 END AS started,
           CASE WHEN status = 'completed' THEN ended0 END AS ended,
           CASE WHEN status = 'completed' THEN ended_by0 END AS ended_by,
           CASE
               WHEN status = 'completed' AND ended_by0 = 'system'
                   THEN started0 + make_interval(mins => dur + 15)
               WHEN status = 'in_progress' AND started0 + make_interval(mins => dur + 15) <= now()
                    AND pg_temp.rnd(g, 450) < 0.5
                   THEN started0 + make_interval(mins => dur + 15)
           END AS end_reminded,
           CASE
               WHEN status = 'cancelled' THEN
                   CASE
                       WHEN ck = 'unpaid' THEN NULL
                       WHEN ck = 'owner' AND cancelled >= s - interval '2 hours' THEN 25000::bigint
                       WHEN ck = 'noshow_owner' THEN 25000::bigint
                       ELSE 50000::bigint
                   END
               -- A late walk's penalty, (50000 - 10% fee) * 20%, goes back to the owner.
               WHEN status = 'completed' AND late THEN 9000::bigint
           END AS refund,
           CASE
               WHEN ck = 'noshow_walker' THEN true
               WHEN status IN ('in_progress', 'completed') THEN late
               WHEN status = 'confirmed' AND owner_missing IS NULL AND s + interval '15 minutes' <= now()
                   THEN pg_temp.rnd(g, 451) < 0.7
               ELSE false
           END AS is_late,
           CASE WHEN status = 'completed' AND pg_temp.rnd(g, 452) >= 0.01
                     AND ended0 + interval '48 hours' * pg_temp.rnd(g, 453) ^ 2 <= now()
                THEN ended0 + interval '48 hours' * pg_temp.rnd(g, 453) ^ 2
           END AS owner_reviewed,
           CASE WHEN status = 'completed' AND pg_temp.rnd(g, 454) >= 0.01
                     AND ended0 + interval '48 hours' * pg_temp.rnd(g, 455) ^ 2 <= now()
                THEN ended0 + interval '48 hours' * pg_temp.rnd(g, 455) ^ 2
           END AS walker_reviewed
    FROM s7
    OFFSET 0
)
SELECT pg_temp.code(g), owner_id, walker_id, dog_id, status, s, dur,
       address, latitude, longitude,
       CASE WHEN pg_temp.rnd(g, 440) < 0.2 THEN
           pg_temp.pick('{"Gate code is 4321.","Harness is on the hook by the door.","Please avoid the main road.","Scared of motorbikes.","Treats are in the blue jar.","Ring the bell twice."}'::text[], g, 441)
       END,
       50000,
       req, req + interval '30 minutes', paid, paid + interval '20 minutes', resp,
       CASE WHEN resp IS NOT NULL AND status <> 'rejected'
            THEN lpad(floor(pg_temp.rnd(g, 442) * 1000000)::int::text, 6, '0')
       END,
       owner_missing, started, ended, ended_by, end_reminded,
       cancelled,
       CASE ck
           WHEN 'walker' THEN
               pg_temp.pick('{"I''m sick today, sorry.","Family emergency.","My motorbike broke down.","Double-booked by mistake."}'::text[], g, 443)
           WHEN 'noshow_walker' THEN 'The walker didn''t start the walk'
           WHEN 'noshow_owner' THEN 'The owner didn''t hand over the dog'
           ELSE CASE WHEN status = 'cancelled' AND pg_temp.rnd(g, 444) < 0.4 THEN
               pg_temp.pick('{"Plans changed.","Dog is unwell.","Found another walker.","Weather looks bad."}'::text[], g, 445)
           END
       END,
       CASE ck
           WHEN 'walker' THEN 'walker'
           WHEN 'noshow_walker' THEN 'system'
           WHEN 'noshow_owner' THEN 'system'
           ELSE CASE WHEN status = 'cancelled' THEN 'pet-owner' END
       END,
       refund,
       is_late,
       owner_reviewed, walker_reviewed,
       req,
       greatest(req, paid, resp, owner_missing, started, ended, end_reminded, cancelled, owner_reviewed, walker_reviewed)
FROM s8;

-- ---------------------------------------------------------------- payments
-- As seed.sql's pg_temp.book derives them: unpaid bookings get no row (their
-- checkouts wouldn't exist in the Stripe emulator), a checkout closed unpaid
-- is `expired`, a refunded one `refunded` (in part for a late cancellation,
-- owner no-show or late walk), the rest `paid`.

-- An earlier abandoned checkout for ~5% of paid bookings.
INSERT INTO payments (
    booking_id, provider, checkout_ref, payment_ref, checkout_url,
    amount, currency, status, paid_at, refunded_at, refunded_amount, created_at, updated_at
)
SELECT id, 'stripe', 'cs_perf_' || lower(code) || '_0', NULL,
       'http://localhost:4000/checkout/cs_perf_' || lower(code) || '_0',
       total_price, 'idr', 'expired', NULL, NULL, NULL,
       requested_at, requested_at + interval '1 minute'
FROM bookings
WHERE paid_at IS NOT NULL AND pg_temp.rnd(id, 501) < 0.05;

INSERT INTO payments (
    booking_id, provider, checkout_ref, payment_ref, checkout_url,
    amount, currency, status, paid_at, refunded_at, refunded_amount, created_at, updated_at
)
SELECT b.id, 'stripe', 'cs_perf_' || lower(b.code),
       CASE WHEN b.paid_at IS NOT NULL THEN 'pi_perf_' || lower(b.code) END,
       'http://localhost:4000/checkout/cs_perf_' || lower(b.code),
       b.total_price, 'idr', p.status, b.paid_at, p.refunded_at,
       CASE WHEN p.status = 'refunded' THEN coalesce(b.refund_amount, b.total_price) END,
       b.requested_at,
       greatest(b.requested_at, b.paid_at, p.refunded_at)
FROM bookings AS b
CROSS JOIN LATERAL (
    SELECT CASE WHEN b.paid_at IS NULL THEN 'expired'
                WHEN b.status IN ('rejected', 'expired') OR b.refund_amount IS NOT NULL THEN 'refunded'
                ELSE 'paid'
           END AS status,
           CASE WHEN b.paid_at IS NULL THEN NULL
                WHEN b.status = 'rejected' THEN b.responded_at
                WHEN b.status = 'expired' THEN b.acceptance_deadline_at
                WHEN b.status = 'cancelled' THEN b.cancelled_at
                WHEN b.refund_amount IS NOT NULL THEN b.ended_at
           END AS refunded_at
) AS p
WHERE b.status <> 'awaiting_payment';

-- ---------------------------------------------------------------- reviews
-- One per review flag, dated at the flag, like the app writes them.

INSERT INTO reviews (booking_id, reviewer_id, reviewee_id, reviewee_role, rating, comment, created_at)
SELECT id, owner_id, walker_id, 'walker', pg_temp.rating(id, 511),
       CASE WHEN pg_temp.rnd(id, 512) < 0.3 THEN
           pg_temp.pick('{"Great walk, sent photos too!","Arrived on time, very friendly.","Dog came back tired and happy.","A bit late, but the walk was fine.","Would book again."}'::text[], id, 513)
       END,
       owner_reviewed_at
FROM bookings
WHERE owner_reviewed_at IS NOT NULL
UNION ALL
SELECT id, walker_id, owner_id, 'pet-owner', pg_temp.rating(id, 521),
       CASE WHEN pg_temp.rnd(id, 522) < 0.3 THEN
           pg_temp.pick('{"Clear instructions.","Dog was ready on time.","Friendly owner.","Harness was missing, had to wait."}'::text[], id, 523)
       END,
       walker_reviewed_at
FROM bookings
WHERE walker_reviewed_at IS NOT NULL;

INSERT INTO dog_reviews (booking_id, reviewer_id, dog_id, rating, comment, created_at)
SELECT id, walker_id, dog_id, pg_temp.rating(id, 531),
       CASE WHEN pg_temp.rnd(id, 532) < 0.3 THEN
           pg_temp.pick('{"A sweetheart.","Pulls a bit at the start, settles after 10 minutes.","Lunged at a cyclist twice.","Great recall."}'::text[], id, 533)
       END,
       walker_reviewed_at
FROM bookings
WHERE walker_reviewed_at IS NOT NULL;

-- ---------------------------------------------------------------- walker earnings
-- internal/earning: fee 10% of gross, late penalty 20% of (gross - fee),
-- integer math rounded down. gross is the price for a walk, and what the
-- owner didn't get back for a late cancellation or owner no-show.

INSERT INTO walker_earnings (walker_id, booking_id, kind, gross_amount, fee_amount, penalty_amount, amount, created_at)
SELECT walker_id, id, kind, gross, gross * 10 / 100, penalty, gross - gross * 10 / 100 - penalty, created
FROM (
    SELECT walker_id, id,
           CASE WHEN status = 'completed' THEN 'walk'
                WHEN cancelled_by = 'system' THEN 'owner_no_show'
                ELSE 'late_cancellation'
           END AS kind,
           CASE WHEN status = 'completed' THEN total_price ELSE total_price - refund_amount END AS gross,
           CASE WHEN status = 'completed' AND is_late THEN (total_price - total_price * 10 / 100) * 20 / 100 ELSE 0 END AS penalty,
           coalesce(ended_at, cancelled_at) AS created
    FROM bookings
    WHERE status = 'completed'
       OR (status = 'cancelled' AND refund_amount < total_price)
) AS e;

-- ---------------------------------------------------------------- messages
-- internal/chat: a chat exists on paid bookings that weren't rejected or
-- expired, and stays open while live and for 1 h after it ends or is
-- cancelled. A thread's messages are spread in order between payment and
-- the chat closing (or now), so per-booking id order is send order. Each
-- message's sender is a coin flip: the queries never look at turn-taking.

INSERT INTO messages (booking_id, sender_id, body, image_url, sent_at, read_at)
SELECT id,
       CASE WHEN pg_temp.rnd(k, 603) < 0.5 THEN owner_id ELSE walker_id END,
       CASE WHEN photo AND pg_temp.rnd(k, 605) < 0.5 THEN NULL ELSE
           pg_temp.pick('{"On my way!","Arrived, waiting at the gate.","Walk started.","Halfway done, all good.","She loves the park.","Back home now.","Thanks so much!","Leash is on the hook.","Running 5 minutes late, sorry.","Can we start 10 minutes later?","Sure, no problem.","Is it okay to give a treat?"}'::text[], k, 604)
       END,
       CASE WHEN photo THEN 'chat-photos/perf-' || k || '.jpg' END,
       sent,
       CASE WHEN i <= n - unread THEN least(sent + interval '30 minutes' * pg_temp.rnd(k, 607) ^ 2, now()) END
FROM (
    SELECT c.id, c.owner_id, c.walker_id, c.n, c.unread, i, c.id * 256 + i AS k,
           c.opened + (c.closes - c.opened) * ((i - 1 + pg_temp.rnd(c.id * 256 + i, 606)) / c.n) AS sent,
           pg_temp.rnd(c.id * 256 + i, 608) < 0.05 AS photo
    FROM (
        SELECT b.id, b.owner_id, b.walker_id, b.paid_at AS opened,
               CASE WHEN o.open THEN now()
                    ELSE least(now(), coalesce(b.ended_at, b.cancelled_at) + interval '1 hour')
               END AS closes,
               t.n,
               least(t.n, CASE WHEN o.open THEN floor(pg_temp.rnd(b.id, 609) * 4)::int
                               WHEN pg_temp.rnd(b.id, 609) < 0.1 THEN 1
                               ELSE 0
                          END) AS unread
        FROM bookings AS b
        CROSS JOIN LATERAL (
            SELECT b.status IN ('pending', 'confirmed', 'in_progress')
                   OR coalesce(b.ended_at, b.cancelled_at) > now() - interval '1 hour' AS open
        ) AS o
        CROSS JOIN LATERAL (
            -- < 256, so k = id * 256 + i stays unique.
            SELECT CASE WHEN pg_temp.rnd(b.id, 602) < 0.01 THEN 50 + floor(pg_temp.rnd(b.id, 610) * 151)::int
                        ELSE 1 + floor(pg_temp.rnd(b.id, 610) ^ 2 * 12)::int
                   END AS n
        ) AS t
        WHERE b.paid_at IS NOT NULL
          AND b.status IN ('pending', 'confirmed', 'in_progress', 'completed', 'cancelled')
          AND pg_temp.rnd(b.id, 601) < CASE WHEN o.open THEN 0.70 ELSE 0.25 END
    ) AS c
    CROSS JOIN LATERAL generate_series(1, c.n) AS i
    ORDER BY c.id, i
) AS m;

-- ---------------------------------------------------------------- restore constraints and indexes
-- Indexes, then UNIQUEs, then FKs (re-validating every row).

DO $$
DECLARE r record;
BEGIN
    FOR r IN SELECT create_sql FROM perf_ddl ORDER BY step DESC LOOP
        EXECUTE r.create_sql;
    END LOOP;
END $$;

COMMIT;

-- Outside the transaction: statistics for the planner, and the visibility
-- map, without which index-only scans (reviews_reviewee_idx ... INCLUDE
-- (rating)) still visit the heap.
VACUUM (ANALYZE) users, dogs, walker_profiles, bookings, payments, reviews, dog_reviews, walker_earnings, messages;

-- ---------------------------------------------------------------- summary

SELECT 'users' AS "table", count(*) AS "rows" FROM users
UNION ALL SELECT 'walker_profiles', count(*) FROM walker_profiles
UNION ALL SELECT 'dogs', count(*) FROM dogs
UNION ALL SELECT 'bookings', count(*) FROM bookings
UNION ALL SELECT 'payments', count(*) FROM payments
UNION ALL SELECT 'reviews', count(*) FROM reviews
UNION ALL SELECT 'dog_reviews', count(*) FROM dog_reviews
UNION ALL SELECT 'walker_earnings', count(*) FROM walker_earnings
UNION ALL SELECT 'messages', count(*) FROM messages;

SELECT status, count(*) AS bookings FROM bookings GROUP BY status ORDER BY count(*) DESC;

SELECT u.email, count(*) FILTER (WHERE b.walker_id = u.id) AS as_walker,
                count(*) FILTER (WHERE b.owner_id = u.id)  AS as_owner
FROM users AS u
JOIN bookings AS b ON u.id IN (b.owner_id, b.walker_id)
WHERE u.email LIKE 'probe-%'
GROUP BY u.email ORDER BY u.email;

SELECT pg_size_pretty(pg_database_size(current_database())) AS database_size;
