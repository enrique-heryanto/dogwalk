DROP INDEX IF EXISTS bookings_owner_idx;
DROP INDEX IF EXISTS bookings_walker_idx;
CREATE INDEX bookings_owner_idx ON bookings (owner_id, requested_at DESC);
CREATE INDEX bookings_walker_idx ON bookings (walker_id, requested_at DESC);
