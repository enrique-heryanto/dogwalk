-- Ending a walk (ST07): the walker submits a photo, and says why if the walk
-- ran short (the app requires it then). Whether it counts as early isn't
-- stored - it's derived from started_at, ended_at and duration_minutes, so
-- the threshold (a product rule) can change without a migration.
ALTER TABLE bookings
    ADD COLUMN end_photo_path   TEXT,  -- relative to UPLOAD_DIR; set when the walk ends
    ADD COLUMN early_end_reason TEXT;  -- required (by the app) for a walk that ended early, else NULL
