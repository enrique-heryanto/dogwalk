# dogwalk backend

Go + Gin JSON API (with a Server-Sent Events stream) for the Dog Walker app. Consumed by the React client.

## Layout

```
cmd/api          HTTP process (REST + SSE)
cmd/worker       background process (deadline/expiry jobs + asynq push notification tasks)
internal/config  env -> typed Config
internal/app     composition root: wires repos -> services -> handlers, routes, realtime broker, jobs
internal/server  gin.Engine, /api/v1, /healthz
internal/middleware  JWT auth, CORS, request-id, recovery, logger
internal/realtime    SSE stream (GET /api/v1/events) + Redis pub/sub broker
internal/worker      scheduler + job registry
internal/platform    postgres (pgx pool, tx helper), redis (client), storage (image files)
internal/<domain>    one package per bounded context (see below)
pkg/             reusable helpers with no dependency on internal/
migrations/      SQL migrations (golang-migrate)
```

## What each directory is for

### `cmd/api` and `cmd/worker`

These are the two things that actually get run (`go run ./cmd/api`, `go run ./cmd/worker`).
Both are thin: they do nothing except call, in order, `config.Load` -> `postgres.Connect` ->
`app.Wire` (or `app.WireServices` + `app.Jobs`) -> start something.

- `cmd/api` starts the Gin server and the realtime broker. It handles requests only — it
  never runs the scheduled jobs (`internal/worker`), so you can run several copies of
  `cmd/api` behind a load balancer without a job firing twice.
- `cmd/worker` builds the exact same domain services as `cmd/api` (via `app.WireServices`,
  which skips HTTP handlers and the realtime broker) and runs the jobs `app.Jobs` lists, on a timer
  (`internal/worker`). Exactly one instance of this process should run. Today that's the
  two booking expiry jobs: unpaid bookings past their payment window (closes the checkout)
  and paid bookings the walker didn't answer in time (refunds). It also runs the asynq
  server that consumes push notification tasks (`app.TaskHandlers`); either process
  enqueues them through `notification.Service.Notify`.

### `internal/config`

Reads environment variables (`PORT`, `DATABASE_URL`, `REDIS_URL`, `JWT_SECRET`, `JWT_TTL`, `COOKIE_SECURE`,
`CORS_ORIGINS`, `UPLOAD_DIR`, `FRONTEND_URL`, `STRIPE_*`, `VAPID_*`) into one typed `Config` struct, failing fast if something
required is missing. The `VAPID_*` Web Push key pair is also checked to match at startup; the dev
pair in `.env.example` / `compose.yaml` must be replaced (`npx web-push generate-vapid-keys`) for any
real deploy, and replacing it invalidates every stored push subscription. Nothing outside `cmd/` and `internal/app` is allowed to call
`os.Getenv` directly — every other package receives config values as arguments instead
of reading the environment itself.

### `internal/app` — the composition root

This is the one package that is allowed to import every domain package. Nothing else may.
Its job is purely wiring: construct every repository, pass each into its service,
pass each service into its handler, and satisfy the small interfaces that one domain
declares and another domain implements (for example `booking` declares a
`PaymentProcessor` interface; `app` passes it `payment.Service`, which happens to
implement that interface). It also registers each domain's routes on the Gin group
built by `internal/server` (the realtime SSE stream included, after starting its Redis
broker), and registers jobs from `internal/worker`.

Because domains only ever see interfaces (never each other's concrete types), no
domain package imports another domain package. `internal/app` is the only place that
knows the whole graph.

### `internal/server`

Owns the `gin.Engine` itself: installs the global middleware from
`internal/middleware`, creates the `/api/v1` router group that every domain attaches
its routes to (including the realtime SSE stream), and mounts `GET /healthz`. It contains no
business logic and imports no domain package — it just provides the group that
`internal/app` hands to each domain's `RegisterRoutes`.

### `internal/middleware`

Gin middleware shared across every route: `Auth` (reads the JWT from the
`access_token` HttpOnly cookie via `pkg/jwt` and stores the user ID on the Gin
context; `SetAuthCookie`/`ClearAuthCookie` set/expire that cookie),
`MaxBodySize(limit)`, `CORS`, `RequestID`, `Recovery`
(turns a panic into a 500 through `pkg/apperr`), and `Logger`. It never touches a
service or a repository — it only reads/writes the request context.

`MaxBodySize` caps the request body on upload routes so an oversized body costs at
most `limit+1` bytes regardless of what `Content-Length` claims. It doesn't write the
error itself: the read fails in whichever handler consumes the body, and that domain
maps `*http.MaxBytesError` to its own code (`avatar_too_large` for
`POST /me/avatar` and `POST /dogs/:id/avatar`). Apply it per route — these don't
stack, since a wider limit wrapped around a narrower one leaves the narrower one in
force.

### `internal/realtime`

Server → client push over Server-Sent Events, used by `chat`. Clients send over plain
REST; nothing comes in on the stream. (Notifications don't use it: `notification` sends
Web Push, which reaches the browser with the app closed.)

- `GET /api/v1/events` (cookie auth, like every route) is **one stream per user**
  carrying every event type, written as `event: <type>` + `data: <json>`. A 25s
  `: ping` comment keeps idle proxies from cutting it.
- `hub` holds this process's open connections (several per user, one per tab) and
  fans events out without blocking: a connection that falls 16 events behind is
  closed, and the browser reconnects.
- `RedisBroker` publishes to one Redis channel that every API process subscribes to,
  so an event reaches the user wherever their connection lives. Redis is required.
- No replay: on every (re)connect the client revalidates its data over REST.

Domains never import realtime. They declare their own `Publisher` interface
(`Publish(ctx, userID, type, data)`), which `RedisBroker` satisfies and `internal/app`
injects, and they decide the recipients (chat: the booking's owner and walker).
Replacing Redis (an in-memory broker, NATS, …) means a new struct with the same
`Publish`/`Subscribe` that reuses `hub`; the SSE handler only depends on `Subscriber`.

### `internal/platform/redis`

`Connect` parses `REDIS_URL` and pings, so a bad URL or a down Redis fails startup. The
same client carries realtime events (`cmd/api`) and the asynq push notification queue
(both processes; asynq shares the pool and never closes it).

### `internal/worker`

The scheduler and job registry that `cmd/worker` runs. Each job is thin: it calls one
method on a domain service (e.g. `booking.Service.ExpireUnpaid`) on a fixed interval
and logs the result. All the actual deadline/expiry logic lives inside the `booking`
domain, not here — this package is just the clock that triggers it.

### `internal/platform/postgres`

Wraps `sqlx` over the `pgx/v5` `stdlib` driver. `Connect` builds a `*sqlx.DB` from
`DATABASE_URL`. The `sqlx.ExtContext` interface (`Exec`, `Query`, `QueryRow`, `Get`,
`Select`) is satisfied by both `*sqlx.DB` and `*sqlx.Tx`, so a `repository.go` can run
its queries either standalone or inside a transaction without caring which. `TxManager.WithTx`
wraps a function in a transaction and commits or rolls it back depending on whether
the function returns an error. The `*sqlx.Tx` travels in the `context`, and
repositories run their queries through `postgres.Ext(ctx, db)` (the tx if there is
one, else the pool), so one transaction can span another domain's repository without
any sqlx type crossing a domain boundary. Services depend on it through their own
`TxRunner` interface — services call this when one use case has to touch
more than one repository (confirming a payment, for example, marks the payment paid and
moves the booking to pending together). This is the only package, besides each domain's
own `repository.go`, allowed to import `sqlx`/`pgx`. Struct fields that get scanned
need explicit `db:"column_name"` tags — sqlx's default mapper only lowercases the Go
field name, it doesn't split `CamelCase` (`PasswordHash` needs `db:"password_hash"`).

### `internal/platform/storage`

`LocalStore` writes uploaded files (avatars today, chat images later) under
`UPLOAD_DIR`, which `internal/app` serves from `/uploads/`. It deals purely in paths
relative to that root and knows nothing about URLs — building a fetchable URL is the
job of whichever domain owns the column, so the same file can move to a CDN later
without touching this package.

`Save` writes to a temp file in the destination directory and renames it into place,
so an interrupted copy never leaves a partially written file where a reader could
find it. Every path is checked with `filepath.IsLocal` before being joined onto the
root, so a stored path can't escape it. Per the usual rule the interface lives with
the consumer (`user.AvatarStore`), not here — an S3/MinIO store is just a second type
that satisfies it.

### `internal/<domain>`

One package per bounded context, each following the same five-file shape described
below. See the domain table for what each one owns and how they connect to each
other through interfaces.

### `pkg/`

Small, generic helpers that don't know anything about this app's domains:
`apperr` (typed errors + HTTP status mapping), `clock` (an injectable time source so
deadline logic is testable), `geo` (haversine distance for matchmaking), `httpx`
(the shared JSON response envelope and binding helpers), `imageupload` (sniffs an
uploaded image's real type, picks a random storage path, and maps upload failures to
field-prefixed error codes like `avatar_too_large` — shared by user and dog avatars), `jwt` (sign/parse
access tokens), `rupiah` (renders whole-rupiah amounts as `Rp 9.000` for messages). Every domain and platform package may import from `pkg/`, but `pkg/` never
imports `internal/` — that's what keeps these packages generic.

## Domains

| Package | Tables | Stories |
|---|---|---|
| `auth` | users (credentials) | ST16 |
| `user` | users (profile) | ST13, ST14 |
| `dog` | dogs | ST13 |
| `matchmaking` | read-only: walker_profiles, users, dogs | ST02 |
| `booking` | bookings | ST01, ST03-ST08, ST17, ST18 |
| `payment` | payments | Should-have |
| `earning` | walker_earnings (ledger only, no payouts yet) | ST07 |
| `chat` | messages | ST09, ST10 |
| `review` | reviews, dog_reviews, bookings.owner_reviewed_at / walker_reviewed_at | ST11, ST12 |
| `notification` | push_subscriptions (Web Push) | ST15 |

Every domain package uses the same files:

```
model.go       entities + enums (mirror documentation/db.dbml)
repository.go  Repository interface + pgx implementation; the only place SQL lives
service.go     Service interface + implementation; business rules and tx boundaries
handler.go     Gin handlers + RegisterRoutes(rg *gin.RouterGroup, ...)
dto.go         request/response structs with binding tags + mappers
errors.go      sentinel errors built on pkg/apperr
```

## How the domains connect

No domain imports another domain's package directly — that would create the kind of
tangled, circular dependency graph the layout is designed to avoid. Instead, a domain
that needs something from another domain *declares its own interface* for exactly what
it needs, and `internal/app` passes in the real implementation at wiring time. The
actual cross-domain wiring in this app:

- `auth` doesn't have its own users table — it reads/writes credentials through a
  repository interface it declares, which `user`'s data satisfies.
- `booking` is the hub of the graph. It declares these consumer-side interfaces:
  `PaymentProcessor` (implemented by `payment`, to start a checkout, record a confirmed
  payment, refund, or close a checkout),
  `ReviewGate` (implemented by `review`, to block a new booking or an accept until
  the user's pending reviews are done), `Notifier` (implemented by `notification`, to fire
  lifecycle notifications), `DogReader` (implemented by `dog`, to look up the
  active dog on a booking), `PhotoStore` (implemented by `platform/storage`, for the
  end-of-walk photo) and `Earnings` (implemented by `earning`, to record a walker's
  earnings in the same transaction as the completed walk or late cancellation).
- `payment`'s webhook handler declares a `PaymentConfirmer` interface, implemented by
  `booking`, to hand a provider-confirmed payment to the booking it pays for. The
  handler (not `payment.Service`) holds it, so the two services don't depend on each
  other in a cycle.
- `chat` declares a `ParticipantChecker` interface, implemented by `booking`, to check
  that the sender is actually the owner or walker on that booking before it lets a
  message through.
- `review` reads and writes the two review flags on `bookings`
  (`owner_reviewed_at`, `walker_reviewed_at`) directly in its own repository,
  rather than through a booking interface: booking already depends on review for
  its gate, so the reverse dependency would be a construction cycle. The flags
  are review's columns; booking only reads them back into its responses.
- `user` gets a user's aggregated rating from `review` through another
  consumer-declared interface, for public profiles.
- `matchmaking` owns no table: it reads `walker_profiles`, `users` and `dogs`
  directly (read-only), and declares an `AvailabilityChecker` interface,
  implemented by `booking`, for which walkers are already booked for the slot —
  so search and booking can't disagree on what holds a walker's time.
- `chat` pushes messages out through its `realtime.Publisher` interface, implemented by
  `internal/realtime`'s hub.

`internal/app` is the only place all of these interface/implementation pairs actually
get matched up.

## Rules

1. `handler -> service -> repository -> postgres`. Never skip a layer.
2. Gin types only in `handler.go`/`dto.go`; pgx types only in `repository.go` and
   `internal/platform/postgres`.
3. Cross-domain calls are service -> service through an interface declared by the
   *consumer* (e.g. `booking.ReviewGate`, implemented by `review.Service`).
   `internal/app` wires it. Never import another domain's repository — this is also
   what prevents import cycles.
   The same rule applies *within* a domain: `service.go` declares the `Repository`
   interface `Service` needs (not `repository.go`, which only exports the concrete
   struct); `handler.go` declares the narrow interface it needs from the service
   (e.g. `AuthService`), never a dependency on the concrete `*Service`. Service
   methods taking more than one or two related fields take a single params struct
   (`LoginParams`, `RegisterParams`) rather than individual positional args, mirroring
   `NewUser` on the repository write side; the handler maps its bound DTO into the
   params struct, so binding tags never leak into the service layer.
4. `realtime` and `worker` depend on domains; domains only depend on small interfaces
   (`realtime.Publisher`), never on the hub or scheduler concretely.
5. `pkg/` never imports `internal/`.
6. Worker jobs are thin: one job calls one service method. Deadline logic stays in the
   domain and reads time through `pkg/clock`.

## HTTP response envelope & errors

- Success: `{"data": ...}`. Error: `{"error": {"code", "message", "details"?}}` —
  `details` is only present when it has content, never emitted as `null`.
- `code` is always lowercase `snake_case`, including field-level validation codes
  (those come straight from go-playground/validator tag names).
- `pkg/apperr.Kind` decides the HTTP status: `malformed` (400), `validation` (422),
  `unauthorized` (401), `not_found` (404), `conflict` (409), `forbidden` (403),
  `internal` (500).
- Malformed requests (bad JSON, wrong field types) and field-level validation
  failures (missing/invalid values) are different `Kind`s, not the same bucket —
  `pkg/httpx.ResolveBindError` tells them apart via
  `errors.AsType[validator.ValidationErrors]`. Validation errors carry
  `details: [{field, code, param?}]`, one entry per failed field; malformed requests
  carry no details.
- Every service method should return either `nil` or a `*apperr.Error` so the client
  gets a specific code — `httpx.Error` falls back to a generic `internal_error` for
  anything else, but that fallback loses the specific code.
- 5xx responses are logged server-side (`log.Printf` in `httpx.Error`: method, path,
  status, code, message, wrapped cause). 4xx is not logged. The wrapped cause is
  never sent to the client.

## Auth specifics

- Passwords: bcrypt (`bcrypt.DefaultCost`).
- `Login` runs a bcrypt comparison against a precomputed dummy hash even when the
  email isn't found, so an unknown-email response takes the same time as a
  known-email/wrong-password one (prevents user enumeration via timing).
- JWT: `golang-jwt/jwt/v5`, HS256. User id is the standard `sub` claim
  (`jwt.RegisteredClaims.Subject`), not a custom `user_id` claim. No refresh tokens
  yet (deliberate).
- Unknown email and wrong password return the identical `invalid_credentials` error.

## Running

```
cp .env.example .env
make migrate-up
make run-api     # :8080
make run-worker
```

`cmd/api` and `cmd/worker` are real today and can be run without the `Makefile`
(which doesn't exist yet). Payments need the local Stripe emulator running too; the
`.env.example` values point at it.

```
export $(grep -v '^#' .env | xargs)   # or set the variables directly
psql "$DATABASE_URL" -f migrations/000001_create_users_table.up.sql   # until a migrate CLI/Makefile exists
psql "$DATABASE_URL" -f migrations/000002_create_dogs_table.up.sql
psql "$DATABASE_URL" -f migrations/000003_create_bookings_table.up.sql
psql "$DATABASE_URL" -f migrations/000004_create_payments_table.up.sql

go run ./cmd/api
go run ./cmd/worker
```

### Docker (dev)

`dogwalk/compose.yaml` runs the whole stack: Postgres+PostGIS, migrations, `api`, `worker`, the Stripe emulator, the frontend (static files on nginx), and a `gateway` nginx in front. The gateway (`dogwalk/gateway/nginx.conf`) is the one origin the browser uses. It sends `/api` and `/uploads` to `api` and everything else to `frontend`:

```
cd dogwalk
cp frontend/.env.example frontend/.env        # baked into the frontend build
docker compose up --build                     # http://localhost
docker compose --profile seed run --rm seed   # DESTRUCTIVE: truncates, then seeds (password123)
docker compose down -v                        # also wipes the DB and uploads volumes
```

- Backend env is set in `compose.yaml` (`x-backend-env`), not read from `backend/.env`.
- Host ports default to 80 (gateway) / 4000 / 5433 / 8090 (asynqmon, the push queue's web UI, localhost only). The API has no host port: reach it through the gateway (`http://localhost/api/...`) so the gateway's auth rate limit can't be bypassed. Override them with `FRONTEND_PORT`, `STRIPE_PORT`, `DB_PORT`, `ASYNQMON_PORT` (e.g. when the non-Docker stack is running).
- The emulator seed for Docker is `dogwalk/stripe-emulator/emulate.config.yaml`. Its webhook targets `http://api:8080`.

## Payments

`POST /api/v1/bookings` returns a hosted `checkout_url` alongside the new booking (`null`
if opening it failed), and `POST /api/v1/bookings/:id/pay` returns it again to resume or
retry. The booking only moves to `pending` when the provider's signed webhook
(`POST /api/v1/webhooks/payments/stripe`) confirms the payment. Never treat the redirect
back to the frontend as proof of payment.

- **Locally** the provider is [Vercel Labs `emulate`](https://github.com/vercel-labs/emulate):
  a stateful Stripe fake with a hosted checkout page that delivers signed webhooks to the
  API. To pay without a browser,
  `curl -X POST <checkout_url>/complete`. It has no refunds API, hence
  `STRIPE_SIMULATE_REFUNDS=true`. Pass `--port 4000`: it otherwise honors `PORT`.
- **Real Stripe test mode**: unset `STRIPE_API_BASE`, set a `sk_test_` key, create a
  product and put its id in `STRIPE_PRODUCT_ID`, set `STRIPE_SIMULATE_REFUNDS=false`,
  and forward webhooks with `stripe listen --forward-to localhost:8080/api/v1/webhooks/payments/stripe`
  (it prints the `whsec_` secret for `STRIPE_WEBHOOK_SECRET`).
- **Another provider** (Midtrans, Xendit) is one more `payment.Provider` implementation
  passed to `payment.NewService` in `internal/app`; booking doesn't change. Its webhook
  is `/api/v1/webhooks/payments/<Name()>` with no new route.
- **Webhook routes are namespaced by domain**: `/api/v1/webhooks/<domain>/:provider`,
  registered by that domain's own handler on the unauthenticated group. Payment owns
  `/webhooks/payments/*` only, so another domain's webhooks (e.g.
  `/webhooks/notifications/:provider`) never reach it, even from the same provider.
- Money is whole rupiah in `int64` everywhere (`total_price`, `payments.amount`); the
  Stripe provider multiplies by 100 at its boundary because Stripe treats IDR as a
  two-decimal currency. Every walk costs a flat `walkPrice` (Rp 50.000) for now.
