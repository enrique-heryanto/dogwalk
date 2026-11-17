-- Wrong start codes entered on a booking; /start refuses after maxStartFailures
-- (internal/booking). The default only backfills existing rows: limits live in Go.
ALTER TABLE bookings ADD COLUMN start_failures INTEGER NOT NULL DEFAULT 0;
ALTER TABLE bookings ALTER COLUMN start_failures DROP DEFAULT;
