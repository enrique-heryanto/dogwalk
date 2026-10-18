-- One row per checkout attempt. A booking can have several (an abandoned or
-- expired checkout, then a fresh one), but at most one live attempt at a time.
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
    created_at   TIMESTAMPTZ NOT NULL DEFAULT now(),
    updated_at   TIMESTAMPTZ NOT NULL DEFAULT now(),
    UNIQUE (provider, checkout_ref)
);

-- At most one live attempt (open checkout or paid) per booking.
CREATE UNIQUE INDEX payments_booking_live_idx ON payments (booking_id)
    WHERE status IN ('pending', 'paid');
