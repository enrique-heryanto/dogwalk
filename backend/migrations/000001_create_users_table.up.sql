CREATE TABLE users (
    id            BIGINT GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    role          TEXT NOT NULL,        -- 'owner' | 'walker' (checked in app)
    email         VARCHAR NOT NULL UNIQUE,
    password_hash VARCHAR NOT NULL,
    name          VARCHAR NOT NULL,
    phone         VARCHAR NOT NULL,
    address       VARCHAR,
    latitude      NUMERIC,
    longitude     NUMERIC,
    hourly_rate   NUMERIC,              -- walker's rate; unused for owners
    created_at    TIMESTAMPTZ NOT NULL DEFAULT now(),
    updated_at    TIMESTAMPTZ NOT NULL DEFAULT now()
);
