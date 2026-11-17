-- Dev seed for the dogwalk database.
--
--   psql "$DATABASE_URL" -v ON_ERROR_STOP=1 -f dogwalk/seed.sql
--
-- !! DESTRUCTIVE: it TRUNCATEs every table first (and resets ids), so it's
-- for a local dev database only. Run it after all migrations are applied.
-- Everything runs in one transaction: it either fully seeds or changes nothing.
--
-- Every account's password is: password123
--
-- All times are relative to when the seed runs, so the live walk, the request
-- countdowns and "tomorrow" stay meaningful whenever you seed. Walk times sit
-- on the :00/:30 grid like real bookings. Reseed to reset the clock.
--
-- Accounts (all @dogwalk.test). There are no account roles: anyone can book
-- for their own dogs, and anyone with a walker profile is a walker.
--
--           dogs  walker profile
--   ana     2     yes, accepting   The dual-role demo account: walks of every status as owner,
--                                  plus incoming requests (and one accepted walk) as walker.
--   budi    -     yes, accepting   Busy walker: 10 km radius, handles reactive dogs and escape
--                                  artists, several reviews (avg 4.3).
--   citra   -     yes, PAUSED      accepting_bookings = false: booking her gives 409
--                                  walker_not_accepting_bookings, but she can still accept the
--                                  pending request sent before she paused. No temperaments
--                                  handled, one 1-star review.
--   dewi    -     no               Brand-new account: no location, dogs, bookings or walker
--                                  profile. The empty-dashboard case; booking her as a walker
--                                  gives 404 walker_not_found.
--   eko     1     no               Owes a review on a completed walk. POST /bookings gives 409
--                                  pending_review until he submits it.
--   fajar   -     yes, accepting   Owes a review as walker, so accepting his pending request
--                                  gives 409 pending_review.
--   gita    1     no               Very long name and dog name (layout edge case), a senior dog
--                                  with long special-needs notes.
--   hadi    -     yes, accepting   In Bandung, far out of every Jakarta owner's 10 km booking
--                                  range (409 walker_out_of_range). No reviews.
--   indah   1(+1) no               Her deleted dog still shows in walk history; owns a puppy
--                                  with requests out to several walkers.
--
-- Booking codes (8 letters, searchable in the UI/DB):
--   ana as owner   LIVEWALK in_progress · BOOKEDAA confirmed · AWAITWLK pending (to paused
--                  citra) · UNPAIDAA awaiting_payment · DONEWALK, LATEWALK completed ·
--                  CANCELED cancelled after paying · CANCELUN cancelled before paying ·
--                  REJECTED · EXPIREDW · PAYEXPIR payment_expired
--   ana as walker  REQGITAA pending, 18 min left · REQINDAH pending, ~3 min left ·
--                  REQLAPSE pending, deadline already passed (not yet swept) ·
--                  WALKGITA confirmed · HIDDENUN awaiting_payment, invisible to ana as walker
--   others         REQBUDIA (indah -> budi, pending) · OWESREVW (eko owes review) ·
--                  FAJAROWE (fajar owes review) · FAJARREQ (blocked by it) ·
--                  LUNAWALK (deleted dog) · CITRABAD (1-star walk)
--
-- Payments: paid bookings get a `paid` payment row (refunded ones `refunded`)
-- with fake Stripe refs. Refunds work against them as long as
-- STRIPE_SIMULATE_REFUNDS=true, so reject/cancel/expiry all go through.
-- Unpaid (awaiting_payment) bookings deliberately get NO payment row: their
-- checkouts would not exist in the Stripe emulator. So cancel and the expiry
-- sweep are no-ops on the payment side, and "Pay" (POST /bookings/:id/pay)
-- opens a real emulator checkout, like the `checkout_url: null` retry case.
-- No avatars are seeded (the files wouldn't exist under UPLOAD_DIR).
--
-- Deadlines keep running after you seed. With the worker running
-- (go run ./cmd/worker, separate from the API), each request expires (and is
-- refunded) within a minute of its deadline: REQLAPSE on the first tick,
-- REQINDAH a few minutes later, then the others; UNPAIDAA and HIDDENUN go
-- payment_expired ~32 min in. Reseed to get them back.

BEGIN;

TRUNCATE users, dogs, walker_profiles, bookings, payments, reviews, dog_reviews
    RESTART IDENTITY CASCADE;

-- ---------------------------------------------------------------- helpers
-- Temporary (pg_temp) functions, gone when the session ends.

-- A walk slot: now + offset, rounded down to the :00/:30 grid.
CREATE FUNCTION pg_temp.slot(offset_by interval) RETURNS timestamptz
LANGUAGE sql AS $$
    SELECT date_bin('30 minutes', now() + offset_by, timestamptz '2000-01-01 00:00+00')
$$;

CREATE FUNCTION pg_temp.uid(user_email text) RETURNS bigint
LANGUAGE plpgsql AS $$
DECLARE found_id bigint;
BEGIN
    SELECT id INTO found_id FROM users WHERE email = user_email;
    IF found_id IS NULL THEN RAISE EXCEPTION 'seed: no user %', user_email; END IF;
    RETURN found_id;
END $$;

-- A walker profile's location: a copy of the user's, built the way the app
-- builds it (internal/user usersPoint).
CREATE FUNCTION pg_temp.home(user_email text) RETURNS geography
LANGUAGE sql AS $$
    SELECT ST_SetSRID(ST_MakePoint(longitude::float8, latitude::float8), 4326)::geography
    FROM users WHERE id = pg_temp.uid(user_email)
$$;

-- Inserts a booking plus the payment row its status implies. Derived like
-- the app does it: price 50000, walk length = the dog's avg walk time,
-- pickup = the owner's address, payment window 30 min, acceptance window
-- 20 min from payment, start code once accepted.
CREATE FUNCTION pg_temp.book(
    code text, owner_email text, walker_email text, dog_name text, status text,
    scheduled timestamptz, requested timestamptz,
    paid timestamptz DEFAULT NULL,
    responded timestamptz DEFAULT NULL,
    started timestamptz DEFAULT NULL,
    ended timestamptz DEFAULT NULL,
    cancelled timestamptz DEFAULT NULL,
    reason text DEFAULT NULL,
    late boolean DEFAULT false,
    note text DEFAULT NULL,
    owner_reviewed timestamptz DEFAULT NULL,
    walker_reviewed timestamptz DEFAULT NULL
) RETURNS void
LANGUAGE plpgsql AS $$
#variable_conflict use_variable
DECLARE
    o users;
    d dogs;
    booking_id bigint;
    pay_status text;
    refunded timestamptz;
BEGIN
    SELECT * INTO o FROM users WHERE email = owner_email;
    SELECT * INTO d FROM dogs WHERE owner_id = o.id AND name = dog_name;
    IF d.id IS NULL THEN
        RAISE EXCEPTION 'seed: % has no dog %', owner_email, dog_name;
    END IF;

    INSERT INTO bookings (
        code, owner_id, walker_id, dog_id, status, scheduled_at, duration_minutes,
        address, latitude, longitude, instructions, total_price,
        requested_at, payment_deadline_at, paid_at, acceptance_deadline_at, responded_at,
        start_code, start_failures, started_at, ended_at, cancelled_at, cancellation_reason, is_late,
        owner_reviewed_at, walker_reviewed_at, created_at, updated_at
    ) VALUES (
        code, o.id, pg_temp.uid(walker_email), d.id, status, scheduled, d.avg_walk_time_minutes,
        o.address, o.latitude, o.longitude, note, 50000,
        requested, requested + interval '30 minutes', paid, paid + interval '20 minutes', responded,
        CASE WHEN status IN ('confirmed', 'in_progress', 'completed')
             THEN lpad((abs(hashtext(code)::bigint) % 1000000)::text, 6, '0') END,
        0, started, ended, cancelled, reason, late,
        owner_reviewed, walker_reviewed,
        requested,
        greatest(requested, paid, responded, started, ended, cancelled, owner_reviewed, walker_reviewed)
    ) RETURNING id INTO booking_id;

    IF status = 'awaiting_payment' THEN
        RETURN; -- no checkout row; see the header
    ELSIF paid IS NULL THEN
        pay_status := 'expired'; -- checkout closed unpaid
    ELSIF status IN ('rejected', 'expired', 'cancelled') THEN
        pay_status := 'refunded';
        refunded := coalesce(responded, cancelled, paid + interval '20 minutes');
    ELSE
        pay_status := 'paid';
    END IF;

    INSERT INTO payments (
        booking_id, provider, checkout_ref, payment_ref, checkout_url,
        amount, currency, status, paid_at, refunded_at, created_at, updated_at
    ) VALUES (
        booking_id, 'stripe', 'cs_seed_' || lower(code),
        CASE WHEN paid IS NOT NULL THEN 'pi_seed_' || lower(code) END,
        'http://localhost:4000/checkout/cs_seed_' || lower(code),
        50000, 'idr', pay_status, paid, refunded,
        requested, greatest(requested, paid, refunded)
    );
END $$;

-- A post-walk review of one side of a booking. about = the reviewee's side:
-- 'walker' (owner reviews walker) or 'pet-owner' (walker reviews owner).
-- Dated when that side's reviewed flag was set on the booking.
CREATE FUNCTION pg_temp.review(booking_code text, about text, rating int, comment text)
RETURNS void
LANGUAGE plpgsql AS $$
#variable_conflict use_variable
DECLARE b bookings;
BEGIN
    SELECT * INTO b FROM bookings WHERE code = booking_code;
    IF (CASE WHEN about = 'walker' THEN b.owner_reviewed_at ELSE b.walker_reviewed_at END) IS NULL THEN
        RAISE EXCEPTION 'seed: % has no reviewed flag for the % review', booking_code, about;
    END IF;

    INSERT INTO reviews (booking_id, reviewer_id, reviewee_id, reviewee_role, rating, comment, created_at)
    VALUES (
        b.id,
        CASE WHEN about = 'walker' THEN b.owner_id ELSE b.walker_id END,
        CASE WHEN about = 'walker' THEN b.walker_id ELSE b.owner_id END,
        about, rating, comment,
        CASE WHEN about = 'walker' THEN b.owner_reviewed_at ELSE b.walker_reviewed_at END
    );
END $$;

-- The walker's review of the booking's dog (submitted with their owner review).
CREATE FUNCTION pg_temp.dog_review(booking_code text, rating int, comment text)
RETURNS void
LANGUAGE plpgsql AS $$
#variable_conflict use_variable
DECLARE b bookings;
BEGIN
    SELECT * INTO b FROM bookings WHERE code = booking_code;
    IF b.walker_reviewed_at IS NULL THEN
        RAISE EXCEPTION 'seed: % has no walker review flag', booking_code;
    END IF;

    INSERT INTO dog_reviews (booking_id, reviewer_id, dog_id, rating, comment, created_at)
    VALUES (b.id, b.walker_id, b.dog_id, rating, comment, b.walker_reviewed_at);
END $$;

-- ---------------------------------------------------------------- users
-- bcrypt of "password123" (cost 10).

INSERT INTO users (email, password_hash, name, phone, address, latitude, longitude, created_at, updated_at) VALUES
    ('ana@dogwalk.test', '$2a$10$NxurPnmwScxCwW.ALslOce60OBMrBvrwEUbk/cSl1oopSCZcolqkm',
     'Ana Wijaya', '+6281211110001', 'Jl. Jend. Sudirman Kav. 52, Senayan, Jakarta Selatan', -6.2250, 106.8090,
     now() - interval '60 days', now() - interval '60 days'),
    ('budi@dogwalk.test', '$2a$10$NxurPnmwScxCwW.ALslOce60OBMrBvrwEUbk/cSl1oopSCZcolqkm',
     'Budi Santoso', '+6281211110002', 'Jl. Teuku Umar 8, Menteng, Jakarta Pusat', -6.1985, 106.8320,
     now() - interval '90 days', now() - interval '90 days'),
    ('citra@dogwalk.test', '$2a$10$NxurPnmwScxCwW.ALslOce60OBMrBvrwEUbk/cSl1oopSCZcolqkm',
     'Citra Lestari', '+6281211110003', 'Jl. Kemang Raya 15, Jakarta Selatan', -6.2607, 106.8137,
     now() - interval '45 days', now() - interval '45 days'),
    ('dewi@dogwalk.test', '$2a$10$NxurPnmwScxCwW.ALslOce60OBMrBvrwEUbk/cSl1oopSCZcolqkm',
     'Dewi', '+6281211110004', NULL, NULL, NULL,
     now() - interval '10 minutes', now() - interval '10 minutes'),
    ('eko@dogwalk.test', '$2a$10$NxurPnmwScxCwW.ALslOce60OBMrBvrwEUbk/cSl1oopSCZcolqkm',
     'Eko Prasetyo', '+6281211110005', 'Jl. H.R. Rasuna Said, Kuningan, Jakarta Selatan', -6.2297, 106.8295,
     now() - interval '30 days', now() - interval '30 days'),
    ('fajar@dogwalk.test', '$2a$10$NxurPnmwScxCwW.ALslOce60OBMrBvrwEUbk/cSl1oopSCZcolqkm',
     'Fajar Nugroho', '+6281211110006', 'Jl. Tebet Raya 40, Jakarta Selatan', -6.2260, 106.8550,
     now() - interval '40 days', now() - interval '40 days'),
    ('gita@dogwalk.test', '$2a$10$NxurPnmwScxCwW.ALslOce60OBMrBvrwEUbk/cSl1oopSCZcolqkm',
     'Gita Anindya Kusumawardhani Prameswari', '+6281211110007',
     'Jl. Senopati No. 77, Kebayoran Baru, Jakarta Selatan, DKI Jakarta 12190', -6.2335, 106.8090,
     now() - interval '50 days', now() - interval '50 days'),
    ('hadi@dogwalk.test', '$2a$10$NxurPnmwScxCwW.ALslOce60OBMrBvrwEUbk/cSl1oopSCZcolqkm',
     'Hadi Gunawan', '+6281211110008', 'Jl. Braga 10, Bandung', -6.9175, 107.6191,
     now() - interval '20 days', now() - interval '20 days'),
    ('indah@dogwalk.test', '$2a$10$NxurPnmwScxCwW.ALslOce60OBMrBvrwEUbk/cSl1oopSCZcolqkm',
     'Indah Permata', '+6281211110009', 'Jl. Setiabudi Tengah 3, Setiabudi, Jakarta Selatan', -6.2150, 106.8300,
     now() - interval '70 days', now() - interval '70 days');

-- ---------------------------------------------------------------- walker profiles

INSERT INTO walker_profiles (
    user_id, service_radius_km, accepted_sizes, accepted_energy_levels, handled_leash_behaviors,
    handled_temperaments, accepted_age_groups, handles_reactive_dogs, handles_escape_artists,
    accepting_bookings, location, created_at, updated_at
) VALUES
    -- Dual-role: a pet owner who also walks small dogs nearby.
    (pg_temp.uid('ana@dogwalk.test'), 3, '{toy,small,medium}', '{low,moderate,high}', '{calm,pulls}',
     '{stubborn}', '{young,adult}', false, false, true, pg_temp.home('ana@dogwalk.test'), now() - interval '20 days', now() - interval '20 days'),
    -- Handles everything.
    (pg_temp.uid('budi@dogwalk.test'), 10, '{toy,small,medium,large,giant}', '{low,moderate,high,very_high}',
     '{calm,pulls,lunges,reactive}', '{independent,stubborn,aloof}', '{young,adult,senior}', true, true, true,
     pg_temp.home('budi@dogwalk.test'), now() - interval '89 days', now() - interval '89 days'),
    -- Paused; handled_temperaments empty (it's ranking-only, so empty is valid).
    (pg_temp.uid('citra@dogwalk.test'), 5, '{toy,small}', '{low,moderate}', '{calm}',
     '{}', '{adult,senior}', false, false, false, pg_temp.home('citra@dogwalk.test'), now() - interval '44 days', now() - interval '1 hour'),
    (pg_temp.uid('fajar@dogwalk.test'), 8, '{small,medium,large}', '{moderate,high}', '{calm,pulls}',
     '{independent}', '{adult}', false, true, true, pg_temp.home('fajar@dogwalk.test'), now() - interval '39 days', now() - interval '39 days'),
    -- Max radius, but in Bandung: out of range for every Jakarta booking.
    (pg_temp.uid('hadi@dogwalk.test'), 50, '{toy,small,medium,large,giant}', '{low,moderate,high,very_high}',
     '{calm,pulls,lunges,reactive}', '{independent,stubborn,aloof}', '{young,adult,senior}', true, true, true,
     pg_temp.home('hadi@dogwalk.test'), now() - interval '19 days', now() - interval '19 days');

-- ---------------------------------------------------------------- dogs

INSERT INTO dogs (
    owner_id, name, breed, sex, birth_date, size, energy_level, leash_behavior, temperament,
    is_reactive, is_escape_artist, avg_walk_time_minutes,
    feeding_permissions, special_needs, vaccination_info, other_notes, deleted_at, created_at, updated_at
) VALUES
    (pg_temp.uid('ana@dogwalk.test'), 'Mochi', 'Toy Poodle', 'female', '2022-03-14', 'toy', 'high', 'pulls', 'stubborn',
     false, false, 45, 'One small treat after the walk is fine.', '', 'Rabies and DHPP, up to date (Jan 2026).', '',
     NULL, now() - interval '59 days', now() - interval '59 days'),
    -- Every "hard" flag set: reactive, escape artist, very high energy, lunges.
    (pg_temp.uid('ana@dogwalk.test'), 'Kopi', 'Golden Retriever', 'male', '2019-08-02', 'large', 'very_high', 'lunges', 'independent',
     true, true, 60, 'No treats: on a diet.', 'Reactive to bicycles and motorbikes. Keep on a short leash near roads.',
     'Rabies and DHPP, up to date.', 'Will try to slip the harness if it''s loose.',
     NULL, now() - interval '58 days', now() - interval '58 days'),
    (pg_temp.uid('eko@dogwalk.test'), 'Bruno', 'Beagle', 'male', '2023-01-20', 'medium', 'moderate', 'pulls', 'stubborn',
     false, false, 30, '', '', 'Up to date.', 'Follows his nose everywhere 🐾',
     NULL, now() - interval '29 days', now() - interval '29 days'),
    -- Long name, senior, long notes.
    (pg_temp.uid('gita@dogwalk.test'), 'Sir Reginald Fluffington the Third', 'Pomeranian', 'male', '2013-06-30', 'toy', 'low', 'calm', 'aloof',
     false, false, 20, 'Only the kibble in his pouch, never human food.',
     'Senior with a heart murmur and arthritic hips: short, flat walks only, no stairs, rest in the shade every '
     || '5 minutes when it''s hot. Carry him if he sits down and refuses to move. Call me right away if he '
     || 'coughs repeatedly or his gums look pale.',
     'Rabies up to date; DHPP titer tested instead of boosters (vet''s advice).', '',
     NULL, now() - interval '49 days', now() - interval '49 days'),
    -- Soft-deleted after its last walk: gone from /dogs, still in walk history.
    (pg_temp.uid('indah@dogwalk.test'), 'Luna', 'Siberian Husky', 'female', '2018-11-11', 'large', 'high', 'pulls', 'independent',
     false, true, 60, '', '', 'Up to date.', '',
     now() - interval '5 days', now() - interval '69 days', now() - interval '5 days'),
    -- Puppy (young age group).
    (pg_temp.uid('indah@dogwalk.test'), 'Bella', 'Shih Tzu', 'female', (current_date - interval '5 months')::date, 'small', 'moderate', 'calm', 'stubborn',
     false, false, 20, 'Puppy food only.', '', 'Second DHPP shot done; rabies due next month.', '',
     NULL, now() - interval '20 days', now() - interval '20 days');

-- ---------------------------------------------------------------- bookings
-- pg_temp.book(code, owner, walker, dog, status, scheduled_at, requested_at, ...named)

DO $seed$ BEGIN

-- ana as owner: one booking in every status --------------------------------

-- Walk happening right now.
PERFORM pg_temp.book('LIVEWALK', 'ana@dogwalk.test', 'budi@dogwalk.test', 'Mochi', 'in_progress',
    pg_temp.slot(interval '-20 minutes'), now() - interval '1 day',
    paid      => now() - interval '1 day' + interval '4 minutes',
    responded => now() - interval '1 day' + interval '9 minutes',
    started   => pg_temp.slot(interval '-20 minutes') + interval '3 minutes',
    note      => 'Gate code is 4321. Mochi''s harness is on the hook by the door.');

-- Accepted, tomorrow.
PERFORM pg_temp.book('BOOKEDAA', 'ana@dogwalk.test', 'budi@dogwalk.test', 'Kopi', 'confirmed',
    pg_temp.slot(interval '1 day'), now() - interval '2 hours',
    paid      => now() - interval '2 hours' + interval '3 minutes',
    responded => now() - interval '1 hour',
    note      => 'Please avoid the main road, he lunges at motorbikes.');

-- Paid, waiting on a walker who has since paused (pausing doesn't touch it).
PERFORM pg_temp.book('AWAITWLK', 'ana@dogwalk.test', 'citra@dogwalk.test', 'Mochi', 'pending',
    pg_temp.slot(interval '2 days'), now() - interval '6 minutes',
    paid => now() - interval '5 minutes');

-- Slot held, not paid yet (25 min left to pay). No payment row: "Pay" opens a real checkout.
PERFORM pg_temp.book('UNPAIDAA', 'ana@dogwalk.test', 'budi@dogwalk.test', 'Mochi', 'awaiting_payment',
    pg_temp.slot(interval '3 days'), now() - interval '5 minutes');

-- Completed and reviewed by both sides.
PERFORM pg_temp.book('DONEWALK', 'ana@dogwalk.test', 'budi@dogwalk.test', 'Mochi', 'completed',
    pg_temp.slot(interval '-7 days'), now() - interval '8 days',
    paid            => now() - interval '8 days' + interval '2 minutes',
    responded       => now() - interval '8 days' + interval '6 minutes',
    started         => pg_temp.slot(interval '-7 days') + interval '2 minutes',
    ended           => pg_temp.slot(interval '-7 days') + interval '47 minutes',
    owner_reviewed  => pg_temp.slot(interval '-7 days') + interval '2 hours',
    walker_reviewed => pg_temp.slot(interval '-7 days') + interval '1 hour');

-- Completed, walker started late.
PERFORM pg_temp.book('LATEWALK', 'ana@dogwalk.test', 'budi@dogwalk.test', 'Kopi', 'completed',
    pg_temp.slot(interval '-4 days'), now() - interval '5 days',
    paid            => now() - interval '5 days' + interval '1 minute',
    responded       => now() - interval '5 days' + interval '15 minutes',
    started         => pg_temp.slot(interval '-4 days') + interval '17 minutes',
    ended           => pg_temp.slot(interval '-4 days') + interval '77 minutes',
    late            => true,
    owner_reviewed  => pg_temp.slot(interval '-4 days') + interval '3 hours',
    walker_reviewed => pg_temp.slot(interval '-4 days') + interval '2 hours');

-- Cancelled by the owner after paying, before the walker answered (refunded).
PERFORM pg_temp.book('CANCELED', 'ana@dogwalk.test', 'budi@dogwalk.test', 'Kopi', 'cancelled',
    pg_temp.slot(interval '1 day 3 hours'), now() - interval '3 hours',
    paid      => now() - interval '3 hours' + interval '2 minutes',
    cancelled => now() - interval '2 hours 50 minutes',
    reason    => 'Plans changed, we''re going out of town.');

-- Cancelled while still unpaid (checkout closed, no refund).
PERFORM pg_temp.book('CANCELUN', 'ana@dogwalk.test', 'budi@dogwalk.test', 'Mochi', 'cancelled',
    pg_temp.slot(interval '-1 day'), now() - interval '2 days',
    cancelled => now() - interval '2 days' + interval '4 minutes');

-- Walker said no (refunded).
PERFORM pg_temp.book('REJECTED', 'ana@dogwalk.test', 'budi@dogwalk.test', 'Kopi', 'rejected',
    pg_temp.slot(interval '-1 day 4 hours'), now() - interval '2 days',
    paid      => now() - interval '2 days' + interval '3 minutes',
    responded => now() - interval '2 days' + interval '8 minutes');

-- Walker never answered (refunded at the acceptance deadline).
PERFORM pg_temp.book('EXPIREDW', 'ana@dogwalk.test', 'citra@dogwalk.test', 'Mochi', 'expired',
    pg_temp.slot(interval '-2 days'), now() - interval '3 days',
    paid => now() - interval '3 days' + interval '5 minutes');

-- Never paid within the window.
PERFORM pg_temp.book('PAYEXPIR', 'ana@dogwalk.test', 'budi@dogwalk.test', 'Kopi', 'payment_expired',
    pg_temp.slot(interval '-4 days 6 hours'), now() - interval '5 days');

-- ana as walker -----------------------------------------------------------

-- Incoming request, 18 min left to answer.
PERFORM pg_temp.book('REQGITAA', 'gita@dogwalk.test', 'ana@dogwalk.test', 'Sir Reginald Fluffington the Third', 'pending',
    pg_temp.slot(interval '1 day 3 hours'), now() - interval '3 minutes',
    paid => now() - interval '2 minutes',
    note => 'He walks very slowly. Please be patient with him!');

-- Incoming request about to expire (~3 min left): the most urgent one.
PERFORM pg_temp.book('REQINDAH', 'indah@dogwalk.test', 'ana@dogwalk.test', 'Bella', 'pending',
    pg_temp.slot(interval '2 days'), now() - interval '18 minutes',
    paid => now() - interval '17 minutes');

-- Deadline already passed but not swept yet. Clients must not offer it; the
-- expiry worker (cmd/worker) turns it `expired` (and refunds) on its next tick.
PERFORM pg_temp.book('REQLAPSE', 'gita@dogwalk.test', 'ana@dogwalk.test', 'Sir Reginald Fluffington the Third', 'pending',
    pg_temp.slot(interval '1 day 6 hours'), now() - interval '22 minutes',
    paid => now() - interval '21 minutes');

-- Accepted walk ana will do for gita.
PERFORM pg_temp.book('WALKGITA', 'gita@dogwalk.test', 'ana@dogwalk.test', 'Sir Reginald Fluffington the Third', 'confirmed',
    pg_temp.slot(interval '2 days 4 hours'), now() - interval '1 day',
    paid      => now() - interval '1 day' + interval '2 minutes',
    responded => now() - interval '1 day' + interval '10 minutes');

-- Sent to ana but unpaid: invisible to her (walker side lists paid only).
PERFORM pg_temp.book('HIDDENUN', 'indah@dogwalk.test', 'ana@dogwalk.test', 'Bella', 'awaiting_payment',
    pg_temp.slot(interval '5 days'), now() - interval '4 minutes');

-- everyone else ---------------------------------------------------------

-- budi's incoming request.
PERFORM pg_temp.book('REQBUDIA', 'indah@dogwalk.test', 'budi@dogwalk.test', 'Bella', 'pending',
    pg_temp.slot(interval '4 days'), now() - interval '2 minutes',
    paid => now() - interval '1 minute');

-- eko hasn't reviewed (budi has): eko can't book until he does.
PERFORM pg_temp.book('OWESREVW', 'eko@dogwalk.test', 'budi@dogwalk.test', 'Bruno', 'completed',
    pg_temp.slot(interval '-2 days'), now() - interval '3 days',
    paid            => now() - interval '3 days' + interval '2 minutes',
    responded       => now() - interval '3 days' + interval '5 minutes',
    started         => pg_temp.slot(interval '-2 days'),
    ended           => pg_temp.slot(interval '-2 days') + interval '30 minutes',
    walker_reviewed => pg_temp.slot(interval '-2 days') + interval '1 hour');

-- fajar hasn't reviewed (gita has): fajar can't accept until he does...
PERFORM pg_temp.book('FAJAROWE', 'gita@dogwalk.test', 'fajar@dogwalk.test', 'Sir Reginald Fluffington the Third', 'completed',
    pg_temp.slot(interval '-3 days'), now() - interval '4 days',
    paid           => now() - interval '4 days' + interval '1 minute',
    responded      => now() - interval '4 days' + interval '4 minutes',
    started        => pg_temp.slot(interval '-3 days') + interval '1 minute',
    ended          => pg_temp.slot(interval '-3 days') + interval '21 minutes',
    owner_reviewed => pg_temp.slot(interval '-3 days') + interval '1 hour');

-- ...such as this one.
PERFORM pg_temp.book('FAJARREQ', 'indah@dogwalk.test', 'fajar@dogwalk.test', 'Bella', 'pending',
    pg_temp.slot(interval '3 days'), now() - interval '4 minutes',
    paid => now() - interval '3 minutes');

-- Walk with a dog that has since been deleted.
PERFORM pg_temp.book('LUNAWALK', 'indah@dogwalk.test', 'budi@dogwalk.test', 'Luna', 'completed',
    pg_temp.slot(interval '-10 days'), now() - interval '11 days',
    paid            => now() - interval '11 days' + interval '2 minutes',
    responded       => now() - interval '11 days' + interval '7 minutes',
    started         => pg_temp.slot(interval '-10 days') + interval '4 minutes',
    ended           => pg_temp.slot(interval '-10 days') + interval '64 minutes',
    owner_reviewed  => pg_temp.slot(interval '-10 days') + interval '5 hours',
    walker_reviewed => pg_temp.slot(interval '-10 days') + interval '2 hours');

-- A bad walk: citra's only review is 1 star.
PERFORM pg_temp.book('CITRABAD', 'gita@dogwalk.test', 'citra@dogwalk.test', 'Sir Reginald Fluffington the Third', 'completed',
    pg_temp.slot(interval '-9 days'), now() - interval '10 days',
    paid            => now() - interval '10 days' + interval '3 minutes',
    responded       => now() - interval '10 days' + interval '12 minutes',
    started         => pg_temp.slot(interval '-9 days') + interval '25 minutes',
    ended           => pg_temp.slot(interval '-9 days') + interval '35 minutes',
    late            => true,
    owner_reviewed  => pg_temp.slot(interval '-9 days') + interval '1 hour',
    walker_reviewed => pg_temp.slot(interval '-9 days') + interval '3 hours');

END $seed$;

-- ---------------------------------------------------------------- reviews
-- budi as walker: 5, 3, 5 -> avg 4.3. citra: one 1-star. fajar, hadi: none.

DO $seed$ BEGIN
PERFORM pg_temp.review('DONEWALK', 'walker', 5, 'Mochi came back tired and happy. Sent photos too!');
PERFORM pg_temp.review('DONEWALK', 'pet-owner', 5, 'Clear instructions, harness ready at the door.');
PERFORM pg_temp.dog_review('DONEWALK', 4, 'Pulls a bit at the start, settles after 10 minutes.');

PERFORM pg_temp.review('LATEWALK', 'walker', 3, 'Arrived almost 20 minutes late, but the walk itself was fine.');
PERFORM pg_temp.review('LATEWALK', 'pet-owner', 5, NULL);
PERFORM pg_temp.dog_review('LATEWALK', 2, 'Lunged at a cyclist twice. Needs an experienced walker.');

PERFORM pg_temp.review('OWESREVW', 'pet-owner', 4, 'Friendly owner, dog was ready on time.');
PERFORM pg_temp.dog_review('OWESREVW', 5, 'Bruno is a sweetheart.');

PERFORM pg_temp.review('FAJAROWE', 'walker', 5, 'Very gentle with my old boy.');

PERFORM pg_temp.review('LUNAWALK', 'walker', 5, NULL);
PERFORM pg_temp.review('LUNAWALK', 'pet-owner', 4, NULL);
PERFORM pg_temp.dog_review('LUNAWALK', 5, 'Luna was a joy, great recall.');

PERFORM pg_temp.review('CITRABAD', 'walker', 1, 'Showed up 25 minutes late and brought him back after 10 minutes.');
PERFORM pg_temp.review('CITRABAD', 'pet-owner', 3, 'Notes were long but helpful.');
PERFORM pg_temp.dog_review('CITRABAD', 4, NULL);
END $seed$;

COMMIT;

-- Summary of what was seeded.
SELECT status, count(*) AS bookings FROM bookings GROUP BY status ORDER BY status;
