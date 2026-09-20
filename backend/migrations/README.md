# migrations

Plain SQL, applied with [golang-migrate](https://github.com/golang-migrate/migrate).

Naming: `NNNNNN_short_name.up.sql` / `NNNNNN_short_name.down.sql`, six-digit zero-padded sequence.

The first migration (`000001_init`) mirrors `documentation/db.dbml`: enums `user_role`, `request_status`,
`booking_status`, `payment_status`; tables `users`, `dogs`, `booking_requests`, `bookings`, `payments`,
`messages`, `reviews`, `notifications`, `walker_penalties`; and the FKs/unique indexes listed there.

Run with `make migrate-up` / `make migrate-down` (requires `DATABASE_URL`).
