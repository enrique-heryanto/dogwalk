-- There are no account roles: any account can book walks as a pet owner, and
-- is a walker if it has a walker_profiles row. users.role decided neither.
ALTER TABLE users DROP COLUMN role;
