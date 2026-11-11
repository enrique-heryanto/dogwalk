-- One row per walk, from the owner tapping "Book" to the walk ending. The
-- request phase (awaiting_payment -> pending -> accepted/rejected/expired) and
-- the walk phase (confirmed -> in_progress -> completed) share the row; see
-- documentation/db.dbml for the full status lifecycle.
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
    started_at             TIMESTAMPTZ,
    ended_at               TIMESTAMPTZ,
    cancelled_at           TIMESTAMPTZ,
    cancellation_reason    TEXT,
    is_late                BOOLEAN NOT NULL,

    created_at             TIMESTAMPTZ NOT NULL DEFAULT now(),
    updated_at             TIMESTAMPTZ NOT NULL DEFAULT now()
);

-- Slot-overlap checks: is this walker / this dog already held for a time range?
CREATE INDEX bookings_walker_active_idx ON bookings (walker_id, scheduled_at)
    WHERE status IN ('awaiting_payment', 'pending', 'confirmed', 'in_progress');
CREATE INDEX bookings_dog_active_idx ON bookings (dog_id, scheduled_at)
    WHERE status IN ('awaiting_payment', 'pending', 'confirmed', 'in_progress');

-- Booking lists (owner: everything they booked, walker: what was sent to them), newest first.
CREATE INDEX bookings_owner_idx ON bookings (owner_id, requested_at DESC);
CREATE INDEX bookings_walker_idx ON bookings (walker_id, requested_at DESC);

-- Expiry sweeps.
CREATE INDEX bookings_payment_deadline_idx ON bookings (payment_deadline_at)
    WHERE status = 'awaiting_payment';
CREATE INDEX bookings_acceptance_deadline_idx ON bookings (acceptance_deadline_at)
    WHERE status = 'pending';
