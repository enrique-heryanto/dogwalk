-- Past bookings page by walk date (keyset on scheduled_at, id), one index
-- per side; nothing orders booking lists by requested_at any more.
DROP INDEX IF EXISTS bookings_owner_idx;
DROP INDEX IF EXISTS bookings_walker_idx;
CREATE INDEX bookings_owner_idx ON bookings (owner_id, scheduled_at DESC, id DESC);
CREATE INDEX bookings_walker_idx ON bookings (walker_id, scheduled_at DESC, id DESC);
