CREATE TABLE users (
    id            BIGINT GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    role          TEXT NOT NULL,        -- 'pet-owner' | 'walker' (checked in app)
    email         TEXT NOT NULL UNIQUE,
    password_hash TEXT NOT NULL,
    name          TEXT NOT NULL,
    phone         TEXT NOT NULL,
    avatar_path   TEXT,                 -- relative to UPLOAD_DIR, e.g. 'avatars/9f3c.jpg'
    address       TEXT,
    latitude      NUMERIC,
    longitude     NUMERIC,
    hourly_rate   NUMERIC,              -- walker's rate; unused for owners
    created_at    TIMESTAMPTZ NOT NULL DEFAULT now(),
    updated_at    TIMESTAMPTZ NOT NULL DEFAULT now()
);
