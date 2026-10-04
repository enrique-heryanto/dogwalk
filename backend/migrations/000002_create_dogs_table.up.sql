CREATE TABLE dogs (
    id                    BIGINT GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    owner_id              BIGINT NOT NULL REFERENCES users (id) ON DELETE CASCADE,
    name                  TEXT NOT NULL,
    age                   INT NOT NULL,
    breed                 TEXT NOT NULL,
    size_kg               DECIMAL NOT NULL,
    avg_walk_time_minutes INT NOT NULL,
    feeding_permissions   TEXT NOT NULL,
    special_needs         TEXT NOT NULL,
    vaccination_info      TEXT NOT NULL,
    avatar_path           TEXT,                 -- relative to UPLOAD_DIR, e.g. 'dog-avatars/9f3c.jpg'; NULL = no avatar
    created_at            TIMESTAMPTZ NOT NULL DEFAULT now(),
    updated_at            TIMESTAMPTZ NOT NULL DEFAULT now(),
    deleted_at            TIMESTAMPTZ           -- soft delete; row kept forever for walk history
);

-- Every active-dog query filters on the owner and skips soft-deleted rows.
CREATE INDEX dogs_owner_active_idx ON dogs (owner_id) WHERE deleted_at IS NULL;
