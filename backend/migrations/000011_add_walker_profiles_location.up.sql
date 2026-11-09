-- A copy of the walker's users.latitude/longitude as a PostGIS point, so
-- matchmaking can search walker_profiles alone with a spatial index instead of
-- joining users. users stays the source of truth: the app writes both in one
-- transaction (internal/user), and nothing ever sets this column directly.
--
-- PostGIS isn't a trusted extension: creating it needs a superuser (or a
-- database where it's already installed).
CREATE EXTENSION IF NOT EXISTS postgis;

-- No column default (the app sets it on insert), so add it nullable, backfill
-- from users - every profile's user has a location, the app enforces that -
-- then make it NOT NULL. ST_MakePoint takes longitude first.
ALTER TABLE walker_profiles ADD COLUMN location geography(Point, 4326);

UPDATE walker_profiles AS wp
SET location = ST_SetSRID(ST_MakePoint(u.longitude::float8, u.latitude::float8), 4326)::geography
FROM users AS u
WHERE u.id = wp.user_id;

ALTER TABLE walker_profiles ALTER COLUMN location SET NOT NULL;

-- Nearest-first search over bookable walkers (ORDER BY location <-> point).
-- Partial: paused walkers are never searched, so they stay out of the index;
-- a query only uses it when its WHERE includes accepting_bookings.
CREATE INDEX walker_profiles_location_idx ON walker_profiles USING gist (location)
    WHERE accepting_bookings;
