-- Late, no-show and unfinished walks (ST08). The grace periods and cutoffs
-- are product rules in the app (internal/booking/late.go, timeouts.go), not
-- here.
--
-- Late: a confirmed walk not started by a grace period after scheduled_at is
-- flagged bookings.is_late. If it still happens, the walker loses a share of
-- their earning, refunded to the owner for waiting:
-- amount = gross_amount - fee_amount - penalty_amount (rate in
-- internal/earning). The default only backfills existing rows with 0 (none
-- were late), then goes: every later row gets its penalty from the app.
ALTER TABLE walker_earnings ADD COLUMN penalty_amount BIGINT NOT NULL DEFAULT 0;
ALTER TABLE walker_earnings ALTER COLUMN penalty_amount DROP DEFAULT;

-- No-show: a walk still not started when its slot ends is cancelled by the
-- system (cancelled_by = 'system', checked in the app), refunded in full.
--
-- Unfinished: a walk the walker doesn't end is reminded once
-- (end_reminded_at), then completed by the system. ended_by: who ended a
-- completed walk ('walker' | 'system', checked in the app). Every walk
-- completed before this was ended by its walker.
ALTER TABLE bookings
    ADD COLUMN ended_by        TEXT,
    ADD COLUMN end_reminded_at TIMESTAMPTZ;

UPDATE bookings SET ended_by = 'walker' WHERE status = 'completed';

-- Sweeps over confirmed walks by start time (late flag, no-show cancel) and
-- over walks in progress (end reminder, auto-complete).
CREATE INDEX bookings_confirmed_idx ON bookings (scheduled_at)
    WHERE status = 'confirmed';
CREATE INDEX bookings_in_progress_idx ON bookings (started_at)
    WHERE status = 'in_progress';
