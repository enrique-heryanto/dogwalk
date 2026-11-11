# First-time setup: seed each one once
# Dev data (dogwalk_pgdata)
docker compose --profile seed run --rm seed
docker compose down

# Perf data (dogwalk-perf_pgdata)
docker compose -p dogwalk-perf --profile seed run --rm seed \
  psql "postgres://dogwalk:dogwalk@db:5432/dogwalk?sslmode=disable" \
  -v ON_ERROR_STOP=1 -f /seeders/seed_perf.sql
docker compose -p dogwalk-perf down
For a quick smoke run of the perf seed, add -v users=20000 -v bookings=200000 before -f.

Switching
# Use dev
docker compose -p dogwalk-perf down
docker compose up --build -d

# Use perf
docker compose down
docker compose -p dogwalk-perf up --build -d