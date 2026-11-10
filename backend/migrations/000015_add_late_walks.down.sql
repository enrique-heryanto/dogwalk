DROP INDEX IF EXISTS bookings_in_progress_idx;
DROP INDEX IF EXISTS bookings_confirmed_idx;
DROP INDEX IF EXISTS bookings_late_check_idx;
ALTER TABLE bookings
    DROP COLUMN IF EXISTS end_reminded_at,
    DROP COLUMN IF EXISTS ended_by;
ALTER TABLE walker_earnings DROP COLUMN IF EXISTS penalty_amount;
