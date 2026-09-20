# dogwalk backend

Go + Gin JSON API and WebSocket server for the Dog Walker app. Consumed by the React client.

## Layout

```
cmd/api          HTTP + WebSocket process
cmd/worker       scheduler process (deadline/expiry jobs)
internal/config  env -> typed Config
internal/app     composition root: wires repos -> services -> handlers, routes, WS handlers, jobs
internal/server  gin.Engine, /api/v1, /ws, /healthz, graceful shutdown
internal/middleware  JWT auth, role guard, CORS, request-id, recovery, logger
internal/realtime    WebSocket hub + message envelope
internal/worker      scheduler + job registry
internal/platform    postgres (pgx pool, tx helper), storage (image files)
internal/<domain>    one package per bounded context (see below)
pkg/             reusable helpers with no dependency on internal/
migrations/      SQL migrations (golang-migrate)
```

## Domains

| Package | Tables | Stories |
|---|---|---|
| `auth` | users (credentials) | ST16 |
| `user` | users (profile) | ST13, ST14 |
| `dog` | dogs | ST13 |
| `matchmaking` | read-only: users, bookings, reviews | ST02 |
| `booking` | booking_requests, bookings, walker_penalties | ST01, ST03-ST08, ST17, ST18 |
| `payment` | payments | Should-have |
| `chat` | messages | ST09, ST10 |
| `review` | reviews | ST11, ST12 |
| `notification` | notifications | ST15 |

Every domain package uses the same files:

```
model.go       entities + enums (mirror documentation/db.dbml)
repository.go  Repository interface + pgx implementation; the only place SQL lives
service.go     Service interface + implementation; business rules and tx boundaries
handler.go     Gin handlers + RegisterRoutes(rg *gin.RouterGroup, ...)
dto.go         request/response structs with binding tags + mappers
errors.go      sentinel errors built on pkg/apperr
```

## Rules

1. `handler -> service -> repository -> postgres`. Never skip a layer.
2. Gin types only in `handler.go`/`dto.go`; pgx types only in `repository.go` and `internal/platform/postgres`.
3. Cross-domain calls are service -> service through an interface declared by the *consumer*
   (e.g. `booking.ReviewGate`, implemented by `review.Service`). `internal/app` wires it.
   Never import another domain's repository. This is also what prevents import cycles.
4. `realtime` and `worker` depend on domains; domains only depend on small interfaces
   (`realtime.Publisher`), never on the hub or scheduler concretely.
5. `pkg/` never imports `internal/`.
6. Worker jobs are thin: one job calls one service method. Deadline logic stays in the domain
   and reads time through `pkg/clock`.

## Running

```
cp .env.example .env
make migrate-up
make run-api     # :8080
make run-worker
```
