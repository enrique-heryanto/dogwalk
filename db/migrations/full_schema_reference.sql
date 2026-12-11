-- Reference only: full schema derived from the original db.dbml design (not in this repo).
-- Not picked up by golang-migrate (no NNNNNN_name.up/down.sql naming) — it exists
-- purely to show the end-state schema this backend's numbered migrations build up to.
--
-- Deviations from db.dbml, per project decision:
--   * All enum columns (booking_status, payment_status)
--     are plain TEXT. Valid-value checks are enforced in the application, not the DB.
--   * latitude/longitude are plain NUMERIC (users, bookings). walker_profiles adds a
--     PostGIS geography copy of its user's location (needs the postgis extension), so
--     matchmaking can search one table through a spatial index.
--   * Every string column is TEXT (db.dbml's varchar is ignored). No length limits in
--     the DB — character limits are validated in the application.
--   * No column defaults except timestamp DEFAULT now(). Status/flag defaults from
--     db.dbml (status 'awaiting_payment'/'confirmed'/'pending', is_late/is_read false)
--     are set by the application on insert instead, so changing them needs no migration.
--   * created_at/updated_at/sent_at columns are NOT NULL in addition to their DEFAULT
--     now(), since db.dbml gives them a default without explicitly marking [not null].
--   * dogs: every profile column is NOT NULL, plus an avatar_path column (nullable =
--     no avatar). birth_date is DATE; the age group is computed in app, not stored.
--   * Money is BIGINT whole rupiah (bookings.total_price, payments.amount), never a
--     float or NUMERIC.
--   * payments: one row per checkout attempt (provider, checkout_ref, checkout_url,
--     payment_ref, refunded_at, updated_at added; method dropped), with a partial
--     unique index allowing one live attempt per booking.
--   * bookings: extra duration_minutes column - the dog's avg walk time, snapshotted
--     at booking so slot-overlap checks keep a fixed end time even if the dog profile
--     is edited later.

CREATE TABLE users (
    id            BIGINT GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    email         TEXT NOT NULL UNIQUE,
    password_hash TEXT NOT NULL,
    name          TEXT NOT NULL,
    phone         TEXT NOT NULL,
    avatar_path   TEXT,                 -- relative to UPLOAD_DIR, e.g. 'avatars/9f3c.jpg'
    address       TEXT,
    latitude      NUMERIC,
    longitude     NUMERIC,
    created_at    TIMESTAMPTZ NOT NULL DEFAULT now(),
    updated_at    TIMESTAMPTZ NOT NULL DEFAULT now()
);

-- One optional row per user: the walker side of an account. The service area is
-- a service_radius_km circle around users.latitude/longitude; there is no separate
-- walker location (location below is a copy of it, not a second one).
CREATE EXTENSION IF NOT EXISTS postgis;

CREATE TABLE walker_profiles (
    user_id                 BIGINT PRIMARY KEY REFERENCES users (id) ON DELETE CASCADE,
    service_radius_km       INT NOT NULL,          -- 1-50, checked in app

    -- matchmaking: a dog matches when its value is in the list (values checked in app)
    accepted_sizes          TEXT[] NOT NULL,       -- dogs.size
    accepted_energy_levels  TEXT[] NOT NULL,       -- dogs.energy_level
    handled_leash_behaviors TEXT[] NOT NULL,       -- dogs.leash_behavior
    handled_temperaments    TEXT[] NOT NULL,       -- dogs.temperament; ranking only, may be empty
    accepted_age_groups     TEXT[] NOT NULL,       -- computed from dogs.birth_date
    handles_reactive_dogs   BOOLEAN NOT NULL,
    handles_escape_artists  BOOLEAN NOT NULL,

    accepting_bookings      BOOLEAN NOT NULL,      -- walker's on/off switch; false = can't be booked

    -- copy of users.latitude/longitude, written by the app in the same transaction
    -- as the users row; never set on its own
    location                geography(Point, 4326) NOT NULL,

    created_at              TIMESTAMPTZ NOT NULL DEFAULT now(),
    updated_at              TIMESTAMPTZ NOT NULL DEFAULT now()
);

-- Nearest-first matchmaking search over bookable walkers only.
CREATE INDEX walker_profiles_location_idx ON walker_profiles USING gist (location)
    WHERE accepting_bookings;

CREATE TABLE dogs (
    id                    BIGINT GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    owner_id              BIGINT NOT NULL REFERENCES users (id) ON DELETE CASCADE,
    name                  TEXT NOT NULL,
    breed                 TEXT NOT NULL,
    sex                   TEXT NOT NULL,        -- 'male' | 'female' (checked in app)
    birth_date            DATE NOT NULL,        -- age group (young/adult/senior) is computed from this, never stored

    -- matchmaking attributes; allowed values are checked in app
    size                  TEXT NOT NULL,        -- 'toy' | 'small' | 'medium' | 'large' | 'giant'
    energy_level          TEXT NOT NULL,        -- 'low' | 'moderate' | 'high' | 'very_high'
    leash_behavior        TEXT NOT NULL,        -- 'calm' | 'pulls' | 'lunges'
    temperament           TEXT NOT NULL,        -- 'independent' | 'stubborn' | 'aloof'
    is_reactive           BOOLEAN NOT NULL,
    is_escape_artist      BOOLEAN NOT NULL,

    avg_walk_time_minutes INT NOT NULL,         -- snapshotted into bookings.duration_minutes

    -- informational free text, shown to the walker; '' when there's nothing to say
    feeding_permissions   TEXT NOT NULL,
    special_needs         TEXT NOT NULL,
    vaccination_info      TEXT NOT NULL,
    other_notes           TEXT NOT NULL,

    avatar_path           TEXT,                 -- relative to UPLOAD_DIR, e.g. 'dog-avatars/9f3c.jpg'; NULL = no avatar
    created_at            TIMESTAMPTZ NOT NULL DEFAULT now(),
    updated_at            TIMESTAMPTZ NOT NULL DEFAULT now(),
    deleted_at            TIMESTAMPTZ           -- soft delete; row kept forever for walk history
);

CREATE INDEX dogs_owner_active_idx ON dogs (owner_id) WHERE deleted_at IS NULL;

CREATE TABLE bookings (
    id                     BIGINT GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    code                   TEXT NOT NULL UNIQUE,         -- e.g. 'DOREMIFA', shown to both parties
    owner_id               BIGINT NOT NULL REFERENCES users (id),
    walker_id              BIGINT NOT NULL REFERENCES users (id),
    dog_id                 BIGINT NOT NULL REFERENCES dogs (id) ON DELETE RESTRICT,
    status                 TEXT NOT NULL,                -- booking_status values (checked in app)
    scheduled_at           TIMESTAMPTZ NOT NULL,
    duration_minutes       INT NOT NULL,                 -- dog's avg walk time, snapshotted at booking
    address                TEXT NOT NULL,
    latitude               NUMERIC,
    longitude              NUMERIC,
    instructions           TEXT,
    total_price            BIGINT NOT NULL,              -- whole rupiah

    -- request phase
    requested_at           TIMESTAMPTZ NOT NULL DEFAULT now(),
    payment_deadline_at    TIMESTAMPTZ NOT NULL,
    paid_at                TIMESTAMPTZ,                  -- NULL until paid; walker can't see the booking before
    acceptance_deadline_at TIMESTAMPTZ,                  -- paid_at + acceptance window
    responded_at           TIMESTAMPTZ,                  -- walker accepted or rejected

    -- walk phase
    start_code             TEXT,                         -- set on accept; walker enters it to start (ST06)
    start_failures         INTEGER NOT NULL,             -- wrong start codes entered; /start refuses after a limit (app-enforced)
    started_at             TIMESTAMPTZ,
    owner_missing_at       TIMESTAMPTZ,                  -- walker at pickup reported the owner missing ("I'm here, owner isn't")
    ended_at               TIMESTAMPTZ,
    ended_by               TEXT,                         -- 'walker' | 'system' (never ended, completed by the worker); checked in app
    end_reminded_at        TIMESTAMPTZ,                  -- walker reminded once to end a walk running over
    end_photo_path         TEXT,                         -- walker's photo at the end of the walk (ST07), relative to UPLOAD_DIR
    early_end_reason       TEXT,                         -- required (app-enforced) when the walk ran under 80% of duration_minutes; NULL otherwise
    cancelled_at           TIMESTAMPTZ,
    cancellation_reason    TEXT,                         -- optional for the owner, required for the walker (app-enforced)
    cancelled_by           TEXT,                         -- 'pet-owner' | 'walker' | 'system' (walker or owner no-show) (checked in app)
    refund_amount          BIGINT,                       -- whole rupiah back to the owner on cancelling, or a late walk's penalty on completing; NULL if none
    is_late                BOOLEAN NOT NULL,             -- ST08: confirmed and not started by a grace period after scheduled_at (internal/booking/late.go)

    -- reviews (ST11, ST12): NULL until that side submits its review
    owner_reviewed_at      TIMESTAMPTZ,
    walker_reviewed_at     TIMESTAMPTZ,                  -- covers the walker's owner and dog reviews

    created_at             TIMESTAMPTZ NOT NULL DEFAULT now(),
    updated_at             TIMESTAMPTZ NOT NULL DEFAULT now()
);

-- Slot-overlap checks: is this walker / this dog already held for a time range?
CREATE INDEX bookings_walker_active_idx ON bookings (walker_id, scheduled_at)
    WHERE status IN ('awaiting_payment', 'pending', 'confirmed', 'in_progress');
CREATE INDEX bookings_dog_active_idx ON bookings (dog_id, scheduled_at)
    WHERE status IN ('awaiting_payment', 'pending', 'confirmed', 'in_progress');

-- Booking lists (owner: everything they booked, walker: what was sent to them), latest walk first.
CREATE INDEX bookings_owner_idx ON bookings (owner_id, scheduled_at DESC, id DESC);
CREATE INDEX bookings_walker_idx ON bookings (walker_id, scheduled_at DESC, id DESC);

-- Expiry sweeps.
CREATE INDEX bookings_payment_deadline_idx ON bookings (payment_deadline_at)
    WHERE status = 'awaiting_payment';
-- Waiting-booking cap per owner, checked on every booking creation.
CREATE INDEX bookings_owner_waiting_idx ON bookings (owner_id)
    WHERE status IN ('awaiting_payment', 'pending');
CREATE INDEX bookings_acceptance_deadline_idx ON bookings (acceptance_deadline_at)
    WHERE status = 'pending';
-- Late / no-show sweeps, and end reminder / auto-complete sweeps (ST08).
CREATE INDEX bookings_confirmed_idx ON bookings (scheduled_at)
    WHERE status = 'confirmed';
CREATE INDEX bookings_in_progress_idx ON bookings (started_at)
    WHERE status = 'in_progress';

-- ReviewGate: completed bookings still owing a review.
CREATE INDEX bookings_owner_review_due_idx ON bookings (owner_id)
    WHERE status = 'completed' AND owner_reviewed_at IS NULL;
CREATE INDEX bookings_walker_review_due_idx ON bookings (walker_id)
    WHERE status = 'completed' AND walker_reviewed_at IS NULL;

CREATE TABLE payments (
    id           BIGINT GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    booking_id   BIGINT NOT NULL REFERENCES bookings (id) ON DELETE CASCADE,
    provider     TEXT NOT NULL,                -- e.g. 'stripe'
    checkout_ref TEXT NOT NULL,                -- provider's checkout id (Stripe: cs_...)
    payment_ref  TEXT,                         -- provider's payment id once paid (Stripe: pi_...), used for refunds
    checkout_url TEXT NOT NULL,                -- hosted payment page
    amount       BIGINT NOT NULL,              -- whole rupiah
    currency     TEXT NOT NULL,
    status       TEXT NOT NULL,                -- payment_status values (checked in app)
    paid_at      TIMESTAMPTZ,
    refunded_at  TIMESTAMPTZ,
    refunded_amount BIGINT,                    -- whole rupiah; can be partial (cancellation window)
    created_at   TIMESTAMPTZ NOT NULL DEFAULT now(),
    updated_at   TIMESTAMPTZ NOT NULL DEFAULT now(),
    UNIQUE (provider, checkout_ref)
);

-- At most one live attempt (open checkout or paid) per booking.
CREATE UNIQUE INDEX payments_booking_live_idx ON payments (booking_id)
    WHERE status IN ('pending', 'paid');

-- Provider calls owed after commit (outbox): refunds to send, checkouts to
-- close. Sent by the worker's send_payment_tasks job, retried with backoff.
CREATE TABLE payment_tasks (
    id         BIGINT GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    payment_id BIGINT NOT NULL REFERENCES payments (id),
    kind       TEXT NOT NULL,    -- 'refund' | 'expire_checkout' (checked in app)
    amount     BIGINT,           -- refunds only, whole rupiah
    status     TEXT NOT NULL,    -- 'pending' | 'done' | 'failed' (checked in app)
    attempts   INT NOT NULL,
    last_error TEXT,
    run_at     TIMESTAMPTZ NOT NULL,  -- next try; a claimed task's lease
    created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT now()
);

CREATE INDEX payment_tasks_due_idx ON payment_tasks (run_at) WHERE status = 'pending';

CREATE TABLE messages (
    id         BIGINT GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    booking_id BIGINT NOT NULL REFERENCES bookings (id) ON DELETE CASCADE,
    sender_id  BIGINT NOT NULL REFERENCES users (id),
    body       TEXT,
    image_url  TEXT,
    sent_at    TIMESTAMPTZ NOT NULL DEFAULT now(),
    read_at    TIMESTAMPTZ           -- NULL = unread by the other side of the booking
);

-- Chat (internal/chat): expiry is computed from the booking, not stored.
CREATE INDEX messages_booking_idx ON messages (booking_id, id DESC);
CREATE INDEX messages_unread_idx ON messages (booking_id) INCLUDE (sender_id) WHERE read_at IS NULL;

CREATE TABLE reviews (
    id            BIGINT GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    booking_id    BIGINT NOT NULL REFERENCES bookings (id) ON DELETE CASCADE,
    reviewer_id   BIGINT NOT NULL REFERENCES users (id),
    reviewee_id   BIGINT NOT NULL REFERENCES users (id),
    reviewee_role TEXT NOT NULL,              -- 'walker' | 'pet-owner': the side the reviewee was on
    rating        INT NOT NULL,
    comment       TEXT,
    created_at    TIMESTAMPTZ NOT NULL DEFAULT now(),
    UNIQUE (booking_id, reviewer_id)
);

CREATE INDEX reviews_reviewee_idx ON reviews (reviewee_id, reviewee_role, id DESC) INCLUDE (rating);

-- The walker's review of the booking's dog, submitted with their owner review.
CREATE TABLE dog_reviews (
    id          BIGINT GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    booking_id  BIGINT NOT NULL UNIQUE REFERENCES bookings (id) ON DELETE CASCADE,
    reviewer_id BIGINT NOT NULL REFERENCES users (id),
    dog_id      BIGINT NOT NULL REFERENCES dogs (id),
    rating      INT NOT NULL,
    comment     TEXT,
    created_at  TIMESTAMPTZ NOT NULL DEFAULT now()
);

CREATE INDEX dog_reviews_dog_idx ON dog_reviews (dog_id, id DESC) INCLUDE (rating);

-- Web Push subscriptions (internal/notification): one row per browser or device.
CREATE TABLE push_subscriptions (
    id         BIGINT GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    user_id    BIGINT NOT NULL REFERENCES users (id) ON DELETE CASCADE,
    endpoint   TEXT NOT NULL UNIQUE,
    p256dh     TEXT NOT NULL,
    auth       TEXT NOT NULL,
    created_at TIMESTAMPTZ NOT NULL DEFAULT now()
);

CREATE INDEX push_subscriptions_user_idx ON push_subscriptions (user_id);

-- Walker earnings ledger (internal/earning): one row per booking that paid the
-- walker (a completed walk, or a late owner cancellation's kept share), after
-- the platform fee. Not a payout. amount = gross_amount - fee_amount.
CREATE TABLE walker_earnings (
    id           BIGINT GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    walker_id    BIGINT NOT NULL REFERENCES users (id),
    booking_id   BIGINT NOT NULL UNIQUE REFERENCES bookings (id),
    kind         TEXT NOT NULL,                -- 'walk' | 'late_cancellation' | 'owner_no_show' (checked in app)
    gross_amount BIGINT NOT NULL,              -- whole rupiah the platform kept for the booking
    fee_amount     BIGINT NOT NULL,            -- the platform's cut
    penalty_amount BIGINT NOT NULL,            -- ST08: a late walk's penalty, refunded to the owner; 0 otherwise
    amount       BIGINT NOT NULL,              -- the walker's earning: gross - fee - penalty
    created_at   TIMESTAMPTZ NOT NULL DEFAULT now()
);

CREATE INDEX walker_earnings_walker_idx ON walker_earnings (walker_id, id DESC) INCLUDE (amount);
