-- Late walks (ST08). A confirmed walk not started by a grace period after
-- scheduled_at is flagged bookings.is_late (the grace period is a product
-- rule in internal/booking/late.go). If the walk still happens, the walker
-- loses a share of their earning, refunded to the owner for waiting:
-- amount = gross_amount - fee_amount - penalty_amount. The share is a product
-- rule in internal/earning.
--
-- The default only backfills existing rows with 0 (none were late), then goes:
-- every later row gets its penalty from the app.
ALTER TABLE walker_earnings ADD COLUMN penalty_amount BIGINT NOT NULL DEFAULT 0;
ALTER TABLE walker_earnings ALTER COLUMN penalty_amount DROP DEFAULT;

-- Late-detection sweep: confirmed walks not yet flagged, by start time.
CREATE INDEX bookings_late_check_idx ON bookings (scheduled_at)
    WHERE status = 'confirmed' AND NOT is_late;
