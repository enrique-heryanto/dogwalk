# migrations

Plain SQL, applied with [golang-migrate](https://github.com/golang-migrate/migrate).

Naming: `NNNNNN_short_name.up.sql` / `NNNNNN_short_name.down.sql`, six-digit zero-padded sequence.

| Migration | Creates |
|---|---|
| `000001_create_users_table` | `users` |
| `000002_create_dogs_table` | `dogs` (+ partial index on active dogs per owner) |
| `000003_create_bookings_table` | `bookings` (+ slot-overlap, list and expiry-sweep indexes) |
| `000004_create_payments_table` | `payments` |
| `000005_create_walker_profiles_table` | `walker_profiles` (one optional row per user) |
| `000006_drop_users_hourly_rate` | drops `users.hourly_rate` (price is flat for now) |
| `000007_add_walker_profiles_accepting_bookings` | `walker_profiles.accepting_bookings` (existing rows backfilled `true`) |
| `000008_create_reviews_tables` | `reviews`, `dog_reviews` (+ per-reviewee / per-dog list indexes) |
| `000009_add_bookings_review_flags` | `bookings.owner_reviewed_at` / `walker_reviewed_at` (+ partial "review due" indexes for the review gate) |
| `000010_drop_users_role` | drops `users.role` (no account roles: a walker is any user with a walker profile) |
| `000011_add_walker_profiles_location` | `postgis` extension; `walker_profiles.location`, a `geography` copy of the user's location backfilled from `users` (+ partial GiST index on bookable walkers) |

`000011` needs PostGIS installed on the Postgres server (e.g. the `postgis/postgis`
image, or `postgresql-16-postgis-3` on Ubuntu), and a superuser to run
`CREATE EXTENSION postgis` the first time.

`full_schema_reference.sql` is a reference-only dump of the end-state schema from
`documentation/db.dbml` (not `NNNNNN`-named, so golang-migrate ignores it). It lists
the project's deliberate deviations from the dbml at the top: no Postgres `ENUM`s, every
string column is `TEXT` with no length limit, and no column defaults besides timestamp
`DEFAULT now()` — enums, character limits and defaults are all enforced in the Go
application layer.

Run with `make migrate-up` / `make migrate-down` (requires `DATABASE_URL`).
