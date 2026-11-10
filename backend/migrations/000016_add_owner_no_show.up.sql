-- Owner no-show (ST08). A walker at pickup whose owner hasn't handed over the
-- start code taps "I'm here, owner isn't": owner_missing_at records when. From
-- then the walk can't be flagged late, and if the owner doesn't hand over the
-- code within a wait (capped at the end of the slot), the system cancels it
-- with the late-cancellation split. The wait is a product rule in the app
-- (internal/booking/timeouts.go), not here.
ALTER TABLE bookings ADD COLUMN owner_missing_at TIMESTAMPTZ;
