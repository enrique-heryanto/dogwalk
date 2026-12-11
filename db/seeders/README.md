# seeders

`seed.sql` (dev data, password `password123`), `seed_perf.sql` (large perf data set),
`seed_perf_bench.sql` (benchmark queries). Every command runs from the repo root and is
**DESTRUCTIVE**: seeding truncates everything first.

Volume names below (`dogwalk_pgdata`, `dogwalk-perf_pgdata`) assume the checkout folder is
named `dogwalk`; compose prefixes volumes with the folder name.

# First-time setup: seed each one once
## Dev data (dogwalk_pgdata)
```bash
docker compose --profile seed run --rm seed
docker compose down
```

## Perf data (dogwalk-perf_pgdata)
```bash
docker compose -p dogwalk-perf --profile seed run --rm seed \
  psql "postgres://dogwalk:dogwalk@db:5432/dogwalk?sslmode=disable" \
  -v ON_ERROR_STOP=1 -v users=15000000 -v bookings=25000000 -v walkers=0.66 -v accepting=0.85 -f /seeders/seed_perf.sql
docker compose -p dogwalk-perf down
```
For a quick smoke run of the perf seed, add -v users=20000 -v bookings=200000 before -f.
Walker density: -v walkers (share of located users with a walker profile, default 0.31)
and -v accepting (share of those accepting bookings, the ones search scans, default 0.85).
The perf command above overrides walkers to 0.66 for a denser search.

# Switching
## Use dev
```bash
docker compose -p dogwalk-perf down
docker compose up --build -d
```

## Use perf
```bash
docker compose down
docker compose -p dogwalk-perf up --build -d
```

# Run benchmark
```bash
docker exec -i dogwalk-perf-db-1 psql -U dogwalk -d dogwalk < db/seeders/seed_perf_bench.sql > output.log 2>&1
```