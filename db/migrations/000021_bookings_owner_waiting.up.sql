-- Booking creation counts the owner's waiting bookings (maxWaitingBookings);
-- the expiry sweeps move lapsed ones out of both statuses, so this stays small.
CREATE INDEX bookings_owner_waiting_idx ON bookings (owner_id)
    WHERE status IN ('awaiting_payment', 'pending');
