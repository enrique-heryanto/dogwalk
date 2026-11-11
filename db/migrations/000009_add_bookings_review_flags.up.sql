-- Which side of a completed walk has reviewed. NULL until that side submits;
-- the walker's flag covers both their owner review and their dog review.
ALTER TABLE bookings
    ADD COLUMN owner_reviewed_at  TIMESTAMPTZ,
    ADD COLUMN walker_reviewed_at TIMESTAMPTZ;

-- ReviewGate: does this user owe a review? Only completed bookings still
-- owing one are indexed, so the check stays small however long the history.
CREATE INDEX bookings_owner_review_due_idx ON bookings (owner_id)
    WHERE status = 'completed' AND owner_reviewed_at IS NULL;
CREATE INDEX bookings_walker_review_due_idx ON bookings (walker_id)
    WHERE status = 'completed' AND walker_reviewed_at IS NULL;
