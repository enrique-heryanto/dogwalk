-- Web Push subscriptions (internal/notification, ST15): one row per browser or
-- device. endpoint is the push service URL the browser got from
-- pushManager.subscribe(); it's unique per browser and site, so re-registering
-- the same browser under another account moves the row to that account.
CREATE TABLE push_subscriptions (
    id         BIGINT GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    user_id    BIGINT NOT NULL REFERENCES users (id) ON DELETE CASCADE,
    endpoint   TEXT NOT NULL UNIQUE,
    p256dh     TEXT NOT NULL,
    auth       TEXT NOT NULL,
    created_at TIMESTAMPTZ NOT NULL DEFAULT now()
);

-- Every device of one user, for sending.
CREATE INDEX push_subscriptions_user_idx ON push_subscriptions (user_id);
