# dogwalk backend

Go + Gin JSON API (with a Server-Sent Events stream) for the Dog Walker app. Two processes:
`cmd/api` (HTTP) and `cmd/worker` (expiry jobs + push notification queue; run exactly one).

- Architecture, domain boundaries and conventions: [docs/architecture.md](docs/architecture.md)
- API contract: [docs/api-contract.md](docs/api-contract.md); Bruno collection in `docs/bruno/`

## Option 1: whole stack in Docker (easiest)

From `dogwalk/` (one level up):

```
cp frontend/.env.example frontend/.env        # baked into the frontend build
docker compose up --build                     # http://localhost
docker compose --profile seed run --rm seed   # optional, DESTRUCTIVE: truncates, then seeds (password password123)
docker compose down -v                        # stop and wipe the DB and uploads volumes
```

This runs Postgres+PostGIS, Redis, migrations, `api`, `worker`, the Stripe emulator, the
frontend and a `gateway` nginx. The gateway is the only origin the browser uses: `/api` and
`/uploads` go to `api`, everything else to `frontend`.

| Service | URL |
|---|---|
| App (gateway) | http://localhost (`FRONTEND_PORT`) |
| API | http://localhost/api/v1/... (no host port, so the gateway's auth rate limit can't be skipped) |
| Stripe emulator | http://localhost:4000 (`STRIPE_PORT`) |
| Postgres | localhost:5433 (`DB_PORT`) |
| Redis | localhost:6379 (`REDIS_PORT`) |
| asynqmon (push queue UI) | http://127.0.0.1:8090 (`ASYNQMON_PORT`) |

Override ports with those variables, e.g. `FRONTEND_PORT=5174 docker compose up`.
Backend env comes from `x-backend-env` in `compose.yaml`, not from `backend/.env`.

## Option 2: run the Go processes locally

Requirements: Go 1.26+, Docker (for Postgres/Redis), Node (for the Stripe emulator),
the [golang-migrate CLI](https://github.com/golang-migrate/migrate) if you migrate by hand.

1. Start Postgres (needs PostGIS) and Redis, and apply migrations. From `dogwalk/`:

   ```
   docker compose up -d db redis migrate
   ```

   Or against your own Postgres+PostGIS:
   `migrate -path ../db/migrations -database "$DATABASE_URL" up`.

2. Configure. Both processes load `backend/.env` on start:

   ```
   cp .env.example .env
   ```

   If you use the compose `db`, change the port in `DATABASE_URL` to `5433`.

3. Start the Stripe emulator. Its webhook must target your local API, not the compose
   `api` host:

   ```
   sed 's|http://api:8080|http://localhost:8080|' ../stripe-emulator/emulate.config.yaml > /tmp/emulate.local.yaml
   npx emulate@0.13.0 --service stripe --port 4000 --seed /tmp/emulate.local.yaml
   ```

   (`--port` is required: `emulate` otherwise honors `PORT`.)

4. Run the API and the worker (separate terminals):

   ```
   go run ./cmd/api      # :8080, health check at GET /healthz
   go run ./cmd/worker
   ```

   To build binaries instead: `go build -o bin/api ./cmd/api && go build -o bin/worker ./cmd/worker`
   (`bin/` is gitignored; a bare `go build ./cmd/api` drops an untracked `api` binary here).

5. Optional seed data (DESTRUCTIVE): `psql "$DATABASE_URL" -f ../db/seeders/seed.sql`.

## Payments while developing

- Creating a booking returns a `checkout_url` on the emulator. To pay without a browser:
  `curl -X POST <checkout_url>/complete`. The booking moves to `pending` only when the
  signed webhook arrives, never on the redirect back.
- The emulator has no refunds API, hence `STRIPE_SIMULATE_REFUNDS=true`.
- **Real Stripe test mode**: unset `STRIPE_API_BASE`, set an `sk_test_` key, create a
  product and put its id in `STRIPE_PRODUCT_ID`, set `STRIPE_SIMULATE_REFUNDS=false`, and run
  `stripe listen --forward-to localhost:8080/api/v1/webhooks/payments/stripe` (it prints the
  `whsec_` secret for `STRIPE_WEBHOOK_SECRET`).

## Configuration

All settings are environment variables, documented in `.env.example` (`PORT`, `DATABASE_URL`,
`REDIS_URL`, `JWT_SECRET`, `JWT_TTL`, `COOKIE_SECURE`, `CORS_ORIGINS`, `UPLOAD_DIR`,
`FRONTEND_URL`, `STRIPE_*`, `VAPID_*`). Startup fails fast if a required one is missing.

For any real deploy, replace `JWT_SECRET` and the dev `VAPID_*` pair
(`npx web-push generate-vapid-keys`). Replacing the VAPID pair invalidates every stored push
subscription.
