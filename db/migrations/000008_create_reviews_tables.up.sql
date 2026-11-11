-- Mandatory post-walk reviews (ST11, ST12). The owner reviews the walker; the
-- walker reviews the owner and, in the same submission, the dog. Which side
-- has reviewed is tracked on bookings (000009), not derived from these rows.
CREATE TABLE reviews (
    id            BIGINT GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    booking_id    BIGINT NOT NULL REFERENCES bookings (id) ON DELETE CASCADE,
    reviewer_id   BIGINT NOT NULL REFERENCES users (id),
    reviewee_id   BIGINT NOT NULL REFERENCES users (id),
    reviewee_role TEXT NOT NULL,              -- 'walker' | 'pet-owner': the side the reviewee was on (checked in app)
    rating        INT NOT NULL,               -- 1-5, checked in app
    comment       TEXT,
    created_at    TIMESTAMPTZ NOT NULL DEFAULT now(),
    UNIQUE (booking_id, reviewer_id)          -- backstop; the app checks the booking's flag under a row lock
);

-- A user's reviews as a walker or as an owner, newest first (keyset on id),
-- and their average/count for that role, both served from the index alone. An
-- account can be both, so the two are never mixed.
CREATE INDEX reviews_reviewee_idx ON reviews (reviewee_id, reviewee_role, id DESC) INCLUDE (rating);

-- The walker's review of the booking's dog, written in the same transaction as
-- their review of the owner. A booking has one dog, so one row per booking.
CREATE TABLE dog_reviews (
    id          BIGINT GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    booking_id  BIGINT NOT NULL UNIQUE REFERENCES bookings (id) ON DELETE CASCADE,
    reviewer_id BIGINT NOT NULL REFERENCES users (id),
    dog_id      BIGINT NOT NULL REFERENCES dogs (id),  -- dogs are soft-deleted, so history survives
    rating      INT NOT NULL,                 -- 1-5, checked in app
    comment     TEXT,
    created_at  TIMESTAMPTZ NOT NULL DEFAULT now()
);

CREATE INDEX dog_reviews_dog_idx ON dog_reviews (dog_id, id DESC) INCLUDE (rating);
