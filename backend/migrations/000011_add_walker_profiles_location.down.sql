-- The postgis extension is left installed: it may predate the up migration
-- (CREATE EXTENSION IF NOT EXISTS), and other extensions such as
-- postgis_topology can depend on it.
DROP INDEX walker_profiles_location_idx;
ALTER TABLE walker_profiles DROP COLUMN location;
