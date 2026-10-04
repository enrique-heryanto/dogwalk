-- Reference only: full schema derived from documentation/db.dbml.
-- Not picked up by golang-migrate (no NNNNNN_name.up/down.sql naming) — it exists
-- purely to show the end-state schema this backend's numbered migrations build up to.
--
-- Deviations from db.dbml, per project decision:
--   * All enum columns (user_role, request_status, booking_status, payment_status)
--     are plain TEXT. Valid-value checks are enforced in the application, not the DB.
--   * latitude/longitude are plain NUMERIC for now (PostGIS geometry types may replace
--     these later).
--   * Every string column is TEXT (db.dbml's varchar is ignored). No length limits in
--     the DB — character limits are validated in the application.
--   * No column defaults except timestamp DEFAULT now(). Status/flag defaults from
--     db.dbml (status 'awaiting_payment'/'confirmed'/'pending', is_late/is_read false)
--     are set by the application on insert instead, so changing them needs no migration.
--   * created_at/updated_at/sent_at columns are NOT NULL in addition to their DEFAULT
--     now(), since db.dbml gives them a default without explicitly marking [not null].
--   * dogs: every profile column is NOT NULL, plus an avatar_path column (nullable =
--     no avatar). size_kg is DECIMAL.

CREATE TABLE users (
    id            BIGINT GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    role          TEXT NOT NULL,        -- 'pet-owner' | 'walker' (checked in app)
    email         TEXT NOT NULL UNIQUE,
    password_hash TEXT NOT NULL,
    name          TEXT NOT NULL,
    phone         TEXT NOT NULL,
    avatar_path   TEXT,                 -- relative to UPLOAD_DIR, e.g. 'avatars/9f3c.jpg'
    address       TEXT,
    latitude      NUMERIC,
    longitude     NUMERIC,
    hourly_rate   NUMERIC,              -- walker's rate; unused for owners
    created_at    TIMESTAMPTZ NOT NULL DEFAULT now(),
    updated_at    TIMESTAMPTZ NOT NULL DEFAULT now()
);

CREATE TABLE dogs (
    id                    BIGINT GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    owner_id              BIGINT NOT NULL REFERENCES users (id) ON DELETE CASCADE,
    name                  TEXT NOT NULL,
    age                   INT NOT NULL,
    breed                 TEXT NOT NULL,
    size_kg               DECIMAL NOT NULL,
    avg_walk_time_minutes INT NOT NULL,
    feeding_permissions   TEXT NOT NULL,
    special_needs         TEXT NOT NULL,
    vaccination_info      TEXT NOT NULL,
    avatar_path           TEXT,                 -- relative to UPLOAD_DIR, e.g. 'dog-avatars/9f3c.jpg'
    created_at            TIMESTAMPTZ NOT NULL DEFAULT now(),
    updated_at            TIMESTAMPTZ NOT NULL DEFAULT now(),
    deleted_at            TIMESTAMPTZ           -- soft delete; row kept forever for walk history
);

CREATE INDEX dogs_owner_active_idx ON dogs (owner_id) WHERE deleted_at IS NULL;

CREATE TABLE booking_requests (
    id                     BIGINT GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    code                   TEXT NOT NULL UNIQUE,
    owner_id               BIGINT NOT NULL REFERENCES users (id),
    walker_id              BIGINT NOT NULL REFERENCES users (id),
    dog_id                 BIGINT NOT NULL REFERENCES dogs (id) ON DELETE RESTRICT,
    status                 TEXT NOT NULL,
    scheduled_at           TIMESTAMPTZ NOT NULL,
    address                TEXT NOT NULL,
    latitude               NUMERIC,
    longitude              NUMERIC,
    instructions           TEXT,
    total_price            NUMERIC NOT NULL,
    requested_at           TIMESTAMPTZ NOT NULL DEFAULT now(),
    payment_deadline_at    TIMESTAMPTZ NOT NULL,
    paid_at                TIMESTAMPTZ,
    acceptance_deadline_at TIMESTAMPTZ,
    responded_at           TIMESTAMPTZ,
    created_at             TIMESTAMPTZ NOT NULL DEFAULT now(),
    updated_at             TIMESTAMPTZ NOT NULL DEFAULT now()
);

CREATE TABLE bookings (
    id                  BIGINT GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    request_id          BIGINT NOT NULL UNIQUE REFERENCES booking_requests (id) ON DELETE CASCADE,
    status              TEXT NOT NULL,
    start_code          TEXT,
    started_at          TIMESTAMPTZ,
    ended_at            TIMESTAMPTZ,
    cancelled_at        TIMESTAMPTZ,
    cancellation_reason TEXT,
    is_late             BOOLEAN NOT NULL,
    created_at          TIMESTAMPTZ NOT NULL DEFAULT now(),
    updated_at          TIMESTAMPTZ NOT NULL DEFAULT now()
);

CREATE TABLE payments (
    id         BIGINT GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    request_id BIGINT NOT NULL UNIQUE REFERENCES booking_requests (id) ON DELETE CASCADE,
    method     TEXT NOT NULL,
    amount     NUMERIC NOT NULL,
    status     TEXT NOT NULL,
    paid_at    TIMESTAMPTZ,
    created_at TIMESTAMPTZ NOT NULL DEFAULT now()
);

CREATE TABLE messages (
    id         BIGINT GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    request_id BIGINT NOT NULL REFERENCES booking_requests (id) ON DELETE CASCADE,
    sender_id  BIGINT NOT NULL REFERENCES users (id),
    body       TEXT,
    image_url  TEXT,
    sent_at    TIMESTAMPTZ NOT NULL DEFAULT now()
);

CREATE TABLE reviews (
    id          BIGINT GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    booking_id  BIGINT NOT NULL REFERENCES bookings (id) ON DELETE CASCADE,
    reviewer_id BIGINT NOT NULL REFERENCES users (id),
    reviewee_id BIGINT NOT NULL REFERENCES users (id),
    rating      INT NOT NULL,
    comment     TEXT,
    created_at  TIMESTAMPTZ NOT NULL DEFAULT now(),
    UNIQUE (booking_id, reviewer_id)
);

CREATE TABLE notifications (
    id         BIGINT GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    user_id    BIGINT NOT NULL REFERENCES users (id) ON DELETE CASCADE,
    request_id BIGINT REFERENCES booking_requests (id) ON DELETE CASCADE,
    type       TEXT NOT NULL,
    message    TEXT NOT NULL,
    is_read    BOOLEAN NOT NULL,
    created_at TIMESTAMPTZ NOT NULL DEFAULT now()
);

CREATE TABLE walker_penalties (
    id         BIGINT GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    booking_id BIGINT NOT NULL REFERENCES bookings (id) ON DELETE CASCADE,
    walker_id  BIGINT NOT NULL REFERENCES users (id),
    amount     NUMERIC NOT NULL,
    reason     TEXT,
    created_at TIMESTAMPTZ NOT NULL DEFAULT now()
);
