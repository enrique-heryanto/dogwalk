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
| `000012_add_bookings_end_photo` | `bookings.end_photo_path`, `early_end_reason` |
| `000013_add_cancellation_policy` | `bookings.cancelled_by`, `refund_amount`; `payments.refunded_amount` (partial refunds; past refunds backfilled in full) |
| `000014_create_walker_earnings` | `walker_earnings` ledger (+ per-walker index; completed walks backfilled at a 10% fee) |
| `000015_add_late_walks` | `walker_earnings.penalty_amount`; `bookings.ended_by`, `end_reminded_at` (+ partial indexes for the confirmed / in-progress sweeps) |
| `000016_add_owner_no_show` | `bookings.owner_missing_at` |
| `000017_bookings_list_by_schedule` | rebuilds the per-owner / per-walker booking indexes on `(scheduled_at, id)` |
| `000018_walker_earnings_list_by_id` | rebuilds the earnings index on `(walker_id, id)` including `amount` |
| `000019_create_messages` | `messages` (per-booking chat, + thread and partial unread indexes) |
| `000020_create_push_subscriptions` | `push_subscriptions` (one row per browser) |
| `000021_bookings_owner_waiting` | partial index on an owner's `awaiting_payment` / `pending` bookings |
| `000022_bookings_start_failures` | `bookings.start_failures` |
| `000023_drop_reactive_leash_behavior` | data only: leash behavior `reactive` becomes `lunges` + the reactive flag |
| `000024_create_payment_tasks` | `payment_tasks`, the payment outbox (refunds and checkout closings the worker sends after commit, + partial "due" index) |

`000011` needs PostGIS installed on the Postgres server (e.g. the `postgis/postgis`
image, or `postgresql-16-postgis-3` on Ubuntu), and a superuser to run
`CREATE EXTENSION postgis` the first time.

`full_schema_reference.sql` is a reference-only dump of the end-state schema, derived
from the original `db.dbml` design (not in this repo). It isn't `NNNNNN`-named, so
golang-migrate ignores it. The same end state as DBML, for dbdiagram.io:
[docs/schema.dbml](../../docs/schema.dbml). It lists
the project's deliberate deviations from the dbml at the top: no Postgres `ENUM`s, every
string column is `TEXT` with no length limit, and no column defaults besides timestamp
`DEFAULT now()` — enums, character limits and defaults are all enforced in the Go
application layer.

`docker compose up` applies them (the `migrate` service). By hand, from the repo root:
`migrate -path db/migrations -database "$DATABASE_URL" up` (or `down 1` to roll back one).
