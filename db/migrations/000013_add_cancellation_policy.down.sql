ALTER TABLE payments DROP COLUMN refunded_amount;

ALTER TABLE bookings
    DROP COLUMN refund_amount,
    DROP COLUMN cancelled_by;
