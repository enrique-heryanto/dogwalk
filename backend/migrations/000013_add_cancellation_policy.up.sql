-- Cancellation policy (ST05). Either side of a confirmed walk can cancel it:
-- the owner gets a full refund until a window before the walk and part of it
-- inside the window; a walker cancelling always refunds the owner in full.
-- The window and the share are product rules in the app
-- (internal/booking/cancellation.go), not here.
--
-- cancelled_by: which side cancelled ('pet-owner' | 'walker', checked in the
-- app), for penalties and reliability later. refund_amount: whole rupiah the
-- owner got back on cancelling; NULL when nothing was paid.
ALTER TABLE bookings
    ADD COLUMN cancelled_by  TEXT,
    ADD COLUMN refund_amount BIGINT;

-- A refund can now be partial; status stays 'refunded' and this says how much
-- (whole rupiah). Every refund before this was in full, so backfill those.
ALTER TABLE payments ADD COLUMN refunded_amount BIGINT;

UPDATE payments SET refunded_amount = amount WHERE status = 'refunded';
