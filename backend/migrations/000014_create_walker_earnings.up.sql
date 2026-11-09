-- What a walker earned, one row per booking that paid them: a completed walk,
-- or the share the platform kept when the owner cancelled inside the late
-- window. All amounts are whole rupiah; amount = gross_amount - fee_amount.
-- The fee rate is a product rule in internal/earning, so each row stores the
-- fee it was charged rather than a rate.
--
-- This is a ledger, not a payout: money still sits with the platform until a
-- payout method exists. A booking that earned something is never purged
-- (no ON DELETE CASCADE): these rows are financial records.
CREATE TABLE walker_earnings (
    id           BIGINT GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    walker_id    BIGINT NOT NULL REFERENCES users (id),
    booking_id   BIGINT NOT NULL UNIQUE REFERENCES bookings (id),
    kind         TEXT NOT NULL,     -- 'walk' | 'late_cancellation' (checked in app)
    gross_amount BIGINT NOT NULL,   -- what the platform kept for this booking
    fee_amount   BIGINT NOT NULL,   -- the platform's cut of it
    amount       BIGINT NOT NULL,   -- what the walker earned
    created_at   TIMESTAMPTZ NOT NULL DEFAULT now()
);

-- A walker's earnings, newest first.
CREATE INDEX walker_earnings_walker_idx ON walker_earnings (walker_id, created_at DESC);

-- Walks completed before the ledger existed, at the fee in force when it was
-- introduced (10%, rounded down; the walker keeps the remainder). A one-off
-- backfill, not a rule: later rows take their fee from the app.
INSERT INTO walker_earnings (walker_id, booking_id, kind, gross_amount, fee_amount, amount, created_at)
SELECT walker_id, id, 'walk', total_price, total_price * 10 / 100,
       total_price - total_price * 10 / 100, COALESCE(ended_at, updated_at)
FROM bookings
WHERE status = 'completed';
