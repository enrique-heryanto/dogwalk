CREATE TABLE dogs (
    id                    BIGINT GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    owner_id              BIGINT NOT NULL REFERENCES users (id) ON DELETE CASCADE,
    name                  TEXT NOT NULL,
    breed                 TEXT NOT NULL,
    sex                   TEXT NOT NULL,        -- 'male' | 'female' (checked in app)
    birth_date            DATE NOT NULL,        -- age group (young/adult/senior) is computed from this, never stored

    -- matchmaking attributes; allowed values are checked in app
    size                  TEXT NOT NULL,        -- 'toy' | 'small' | 'medium' | 'large' | 'giant'
    energy_level          TEXT NOT NULL,        -- 'low' | 'moderate' | 'high' | 'very_high'
    leash_behavior        TEXT NOT NULL,        -- 'calm' | 'pulls' | 'lunges' | 'reactive'
    temperament           TEXT NOT NULL,        -- 'independent' | 'stubborn' | 'aloof'
    is_reactive           BOOLEAN NOT NULL,
    is_escape_artist      BOOLEAN NOT NULL,

    avg_walk_time_minutes INT NOT NULL,         -- snapshotted into bookings.duration_minutes

    -- informational free text, shown to the walker; '' when there's nothing to say
    feeding_permissions   TEXT NOT NULL,
    special_needs         TEXT NOT NULL,
    vaccination_info      TEXT NOT NULL,
    other_notes           TEXT NOT NULL,

    avatar_path           TEXT,                 -- relative to UPLOAD_DIR, e.g. 'dog-avatars/9f3c.jpg'; NULL = no avatar
    created_at            TIMESTAMPTZ NOT NULL DEFAULT now(),
    updated_at            TIMESTAMPTZ NOT NULL DEFAULT now(),
    deleted_at            TIMESTAMPTZ           -- soft delete; row kept forever for walk history
);

-- Every active-dog query filters on the owner and skips soft-deleted rows.
CREATE INDEX dogs_owner_active_idx ON dogs (owner_id) WHERE deleted_at IS NULL;
