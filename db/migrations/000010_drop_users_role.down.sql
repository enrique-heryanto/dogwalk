-- Restores users.role, inferring it from what the column used to mean:
-- 'walker' for accounts with a walker profile, 'pet-owner' for the rest.
ALTER TABLE users ADD COLUMN role TEXT;

UPDATE users AS u
SET role = CASE
    WHEN EXISTS (SELECT 1 FROM walker_profiles AS wp WHERE wp.user_id = u.id) THEN 'walker'
    ELSE 'pet-owner'
END;

ALTER TABLE users ALTER COLUMN role SET NOT NULL;
