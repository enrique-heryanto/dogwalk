DROP INDEX IF EXISTS bookings_walker_review_due_idx;
DROP INDEX IF EXISTS bookings_owner_review_due_idx;
ALTER TABLE bookings
    DROP COLUMN walker_reviewed_at,
    DROP COLUMN owner_reviewed_at;
