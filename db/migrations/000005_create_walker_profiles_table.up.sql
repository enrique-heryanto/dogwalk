-- One optional row per user: the walker side of an account. The service area is
-- a service_radius_km circle around users.latitude/longitude; there is no separate
-- walker location.
CREATE TABLE walker_profiles (
    user_id                 BIGINT PRIMARY KEY REFERENCES users (id) ON DELETE CASCADE,
    service_radius_km       INT NOT NULL,          -- 1-50, checked in app

    -- matchmaking: a dog matches when its value is in the list (values checked in app)
    accepted_sizes          TEXT[] NOT NULL,       -- dogs.size
    accepted_energy_levels  TEXT[] NOT NULL,       -- dogs.energy_level
    handled_leash_behaviors TEXT[] NOT NULL,       -- dogs.leash_behavior
    handled_temperaments    TEXT[] NOT NULL,       -- dogs.temperament; ranking only, may be empty
    accepted_age_groups     TEXT[] NOT NULL,       -- computed from dogs.birth_date
    handles_reactive_dogs   BOOLEAN NOT NULL,
    handles_escape_artists  BOOLEAN NOT NULL,

    created_at              TIMESTAMPTZ NOT NULL DEFAULT now(),
    updated_at              TIMESTAMPTZ NOT NULL DEFAULT now()
);
