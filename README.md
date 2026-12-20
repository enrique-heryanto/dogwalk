# Dogwalk

A dog walker booking app: owners find nearby walkers, book and pay for a walk, chat, and
review; walkers accept bookings, run the walk and track their earnings.

<table>
<tr><td align="center"><img src="docs/screenshots/landing.png" width="220" alt="Landing"><br>Landing</td><td align="center"><img src="docs/screenshots/home.png" width="220" alt="Home"><br>Home</td><td align="center"><img src="docs/screenshots/walkers.png" width="220" alt="Matched walkers"><br>Matched walkers</td></tr>
<tr><td align="center"><img src="docs/screenshots/booking.png" width="220" alt="Live walk"><br>Live walk</td><td align="center"><img src="docs/screenshots/chat.png" width="220" alt="Chat"><br>Chat</td><td align="center"><img src="docs/screenshots/history.png" width="220" alt="Your walks"><br>Your walks</td></tr>
<tr><td align="center"><img src="docs/screenshots/earnings.png" width="220" alt="Earnings"><br>Earnings</td><td align="center"><img src="docs/screenshots/dogs.png" width="220" alt="Your dogs"><br>Your dogs</td><td align="center"><img src="docs/screenshots/dog-form.png" width="220" alt="Dog form"><br>Dog form</td></tr>
<tr><td align="center"><img src="docs/screenshots/walker-profile.png" width="220" alt="Walker profile"><br>Walker profile</td></tr>
</table>

| Folder | What it is | Docs |
|---|---|---|
| `backend/` | Go + Gin JSON API (`cmd/api`) and background worker (`cmd/worker`) | [README](backend/README.md), [architecture](backend/docs/architecture.md), [API contract](backend/docs/api-contract.md) |
| `frontend/` | React 19 + Vite SPA | [README](frontend/README.md), [architecture](frontend/docs/architecture.md) |
| `db/migrations/` | Plain SQL schema migrations (golang-migrate) | [README](db/migrations/README.md) |
| `db/seeders/` | Dev and performance seed data, benchmark queries | [README](db/seeders/README.md) |
| `docs/` | Cross-cutting docs | [booking lifecycle](docs/booking-lifecycle.md), [schema (DBML)](docs/schema.dbml) |
| `gateway/` | nginx: the single origin the browser talks to | |
| `stripe-emulator/` | Config for the local Stripe fake | |

## Run the whole stack in Docker

From the repo root:

```
cp frontend/.env.example frontend/.env        # baked into the frontend build: rebuild after changing it
docker compose up --build                     # http://localhost
docker compose down -v                        # stop and wipe the DB and uploads volumes
```

This runs Postgres+PostGIS, Redis, migrations, `api`, `worker`, the Stripe emulator, the
frontend and a `gateway` nginx. The gateway is the only origin the browser uses: `/api` and
`/uploads` go to `api`, everything else to `frontend`. To load sample data, see
[db/seeders](db/seeders/README.md).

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

To run the backend or frontend outside Docker (faster edit loop), see their READMEs.

## Architecture

Two processes built from the same domain services (`app.WireServices`). Inside each, the
layers are `handler -> service -> repository -> postgres`, and domains talk to each other
only through interfaces wired in `internal/app` (details:
[backend/docs/architecture.md](backend/docs/architecture.md)).

- **API** (`cmd/api`): REST handlers and the SSE stream (`GET /api/v1/events`) that pushes
  live events (chat messages, read receipts, booking changes) to open tabs. Stateless (JWT
  cookie), so it can run as several copies: Redis pub/sub relays each event to every copy,
  and the one holding the user's connection delivers it.
- **Worker** (`cmd/worker`): the scheduler (booking deadline sweeps every minute, payment
  outbox every 5 s) and the asynq handler that sends Web Push from the Redis queue. It only
  publishes realtime events; the API copies stream them.

```mermaid
flowchart LR
    Browser -->|REST| Handlers
    SSE -->|SSE stream| Browser

    subgraph API[cmd/api]
        Handlers[HTTP handlers] --> S1[Services]
        SSE[SSE handler]
    end

    subgraph Worker[cmd/worker]
        Scheduler[Scheduler jobs] --> S2[Services]
        Asynq[asynq handler<br/>push:send]
    end

    S1 & S2 --> DB[(PostgreSQL)]
    S1 & S2 -->|publish + enqueue push| Redis[(Redis)]
    Redis -->|pub/sub| SSE
    Redis -->|dequeue| Asynq
    Asynq -->|VAPID-signed POST| PS[Push services]
    S1 <-->|checkout, webhook| Stripe
    Scheduler -->|refunds, checkout closings| Stripe
```

| | SSE (in-app) | Web Push |
|---|---|---|
| Reaches | open tabs | the browser even with the app closed |
| Through Redis as | pub/sub (fire and forget) | asynq queue (retried up to 5 times, within 20 min) |
| Missed? | client refetches over REST on reconnect | dropped; the state is still in the app |

Details: [API contract](backend/docs/api-contract.md) §11 (realtime) and §14 (push).

### Web Push in short

- **Subscribe:** the browser fetches our VAPID public key (`GET /push/vapid-public-key`),
  calls `pushManager.subscribe` with it, and posts the resulting endpoint plus its
  `p256dh`/`auth` keys to `POST /push-subscriptions`. Every signed-in page load re-posts it
  (idempotent); logout deletes it first.
- **One row per browser:** `push_subscriptions.endpoint` is unique, `user_id` is not, so a
  laptop and a phone get two rows. Re-registering an endpoint moves it to the caller, so a
  shared browser follows whoever turned notifications on last.
- **Send:** `Notify` (booking and chat, from either process) enqueues one `push:send` task
  per subscription, so a retry never re-sends to a browser that already got it. The
  worker's `ProcessPush` reloads the row (skipping it if it's gone or changed owner),
  signs a JWT with the VAPID private key, encrypts the payload to the browser's keys, and
  POSTs it to the endpoint.

  | Push service answers | What happens |
  |---|---|
  | 2xx | done |
  | 404 / 410 | subscription expired: row deleted |
  | 429 / 5xx / network | retried, up to 5 times, never past 20 min |
  | other 4xx | logged, not retried |

  Each push has `TTL` 20 min (an offline device only gets it if it returns in time),
  `Urgency: high`, and `Topic` = its tag (`booking-12`, `chat-12`), so only the latest
  undelivered push per booking or chat is kept.
- **Show:** `frontend/public/sw.js` displays it, except in a focused tab on Chromium or Firefox,
  which already shows the change live over SSE.
- **Security:** without our VAPID signature the push service rejects a send, so a leaked
  endpoint can't be used to spam anyone. The payload is encrypted, so the push service can't
  read it. Subscribe only accepts known push service hosts (FCM, Mozilla, Apple, WNS),
  because the worker POSTs to every stored endpoint (SSRF guard). **Replacing the VAPID
  key pair breaks every stored subscription** until each browser subscribes again.

## Booking lifecycle

```mermaid
stateDiagram-v2
    [*] --> awaiting_payment: owner books
    awaiting_payment --> pending: paid
    awaiting_payment --> payment_expired: unpaid in 30 min
    awaiting_payment --> cancelled: owner cancels
    pending --> confirmed: walker accepts
    pending --> rejected: walker rejects
    pending --> expired: no answer in 20 min
    pending --> cancelled: owner cancels
    confirmed --> in_progress: start code entered
    confirmed --> cancelled: either side cancels, or no-show
    in_progress --> completed: walker ends, or auto-end at 2x duration
```

The key rules for a walk at time T, with a flat price of Rp 50.000:

- **Owner cancels:** 100% back before T − 2h, then 50% (the walker earns the rest less the 10% fee).
  It's 100% again once the walk is late.
- **Late:** not started by T + 15m. If the walk still happens, 20% of the walker's earning goes
  back to the owner.
- **No-show:** walker hasn't started by the end of the slot, or the owner hasn't handed over the
  code after the walker reported "I'm here". Either way it's cancelled with a full refund.
- **After the walk:** both sides must review before booking or accepting again.

Every deadline is enforced by the API when someone acts, and by a worker job every minute
when nobody does. Full timelines, the money table, and where each constant lives:
[docs/booking-lifecycle.md](docs/booking-lifecycle.md).

## Scaling

| Piece | How it scales | Why that's safe |
|---|---|---|
| API | add replicas behind the gateway | stateless; Redis pub/sub reaches every replica (but see uploads below) |
| Worker: scheduler | extra copies are safe but add little | sweeps lock each booking with `SKIP LOCKED` and recheck its status; outbox claims tasks with `SKIP LOCKED` + a lease |
| Worker: push | raise asynq `Concurrency` (10 today), then split into its own process | asynq gives each task to exactly one consumer |
| Redis | one instance; managed later | transient data only (events, queued pushes) |
| PostgreSQL | bigger instance, then read replicas for search and lists | source of truth; writes stay on the primary |

### Known issues and fixes

1. **Sweeps don't scale with workers.** Each sweep lists the oldest 100 due bookings
   without locking, then locks them one by one. N workers split the *same* 100, so each job
   still handles at most 100 a minute, and a booking that keeps failing stays at the head of
   every batch. **Fix:** short term, keep paging within a run (keyset past the last id, so a failing
   booking can't pin the loop) until a page comes back short. At
   scale, enqueue one asynq task per deadline (`ProcessAt`, unique per booking) when the
   booking changes, and keep the sweep on a slow tick as a safety net (already noted as a
   `shortcut:` in `internal/booking/service.go`).
2. **Outbox polling: is 5 s OK?** Yes. Polling is the standard way to drain an outbox, and the
   query hits a partial index of pending rows only. The real limit is throughput: 20 tasks
   per tick, sent one after another (about 4/s per worker). **Fix:** drain until a claim
   returns fewer than 20, and send a batch in parallel. For lower latency, `NOTIFY` on insert
   to wake the job early, with the poll kept as the safety net. Extra workers already split
   tasks correctly.
3. **Scaling the worker means scaling everything in it.** Scheduler, outbox and push share
   one process. **Fix:** give each its own command (e.g. `cmd/pushworker`), so push
   senders scale to M copies without multiplying sweeps.
4. **Uploads live on the API's disk.** `LocalStore` writes to `UPLOAD_DIR` and the API serves
   `/uploads` itself, so with two replicas a file saved on one is a 404 on the other.
   **Fix:** an S3-compatible store (S3, R2, MinIO) behind the same consumer interfaces
   `LocalStore` satisfies (the `storage` package is built for this), served through a CDN
   or presigned URLs. A shared volume (NFS/EFS) is a stopgap.
5. **Login rate limit is per gateway.** nginx keeps its counter in memory, so N gateways
   allow N× the limit. **Fix:** move the limit to the load balancer/edge, or to a Redis
   counter in the API.
6. **DB connections grow with replicas.** Every API and worker copy has its own pool.
   **Fix:** PgBouncer (transaction mode) in front of Postgres before adding many replicas.

## Tech stack

| | |
|---|---|
| Database | PostgreSQL + PostGIS |
| Backend | Go (Gin), sqlx + pgx |
| Queue / realtime relay | Redis (go-redis, asynq) |
| Notifications | SSE (in-app), Web Push with VAPID (webpush-go) |
| Payments | Stripe (local emulator in dev) |
| Frontend | React 19, Vite, React Router, SWR, Tailwind |
| Auth | JWT in an HTTP-only cookie |

## Documentation

| Doc | What it explains |
|---|---|
| [backend/README.md](backend/README.md) | Running the backend locally, payments in dev (Stripe emulator), configuration |
| [backend/docs/architecture.md](backend/docs/architecture.md) | Backend layout, domains and how they connect, layering rules, response envelope and errors, auth, payments |
| [backend/docs/api-contract.md](backend/docs/api-contract.md) | Every endpoint: auth, profile, walker profile, dogs, search, bookings, earnings, reviews, chat, realtime events, push, webhook |
| [frontend/README.md](frontend/README.md) | Running the frontend (dev and Docker), npm scripts |
| [frontend/docs/architecture.md](frontend/docs/architecture.md) | Component tree, folder structure, import rules, state |
| [docs/booking-lifecycle.md](docs/booking-lifecycle.md) | Booking statuses, deadlines, cancellations and no-shows, who gets paid what, background jobs |
| [docs/schema.dbml](docs/schema.dbml) | Database schema for reading and diagrams (dbdiagram.io) |
| [db/migrations/README.md](db/migrations/README.md) | Migration conventions |
| [db/seeders/README.md](db/seeders/README.md) | Dev and perf seed data, switching between them, running the benchmark |
| [docs/screenshots/](docs/screenshots/) | App screenshots used at the top of this README |
