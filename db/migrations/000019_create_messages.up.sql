-- Per-booking chat (internal/chat, ST09, ST10). A thread has exactly two
-- people, the booking's owner and walker, so a message's recipient is the
-- side that isn't sender_id; it isn't stored.
--
-- Expiry is computed, not stored: a chat closes a fixed time after
-- COALESCE(ended_at, cancelled_at) (a Go constant). Closed chats are
-- read-only and drop out of the chat list and the unread badge, which read
-- only the caller's recent bookings through bookings_owner_idx /
-- bookings_walker_idx.
CREATE TABLE messages (
    id         BIGINT GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    booking_id BIGINT NOT NULL REFERENCES bookings (id) ON DELETE CASCADE,
    sender_id  BIGINT NOT NULL REFERENCES users (id),
    body       TEXT,                 -- body and/or image_url; at least one, checked in app
    image_url  TEXT,
    sent_at    TIMESTAMPTZ NOT NULL DEFAULT now(),
    read_at    TIMESTAMPTZ           -- NULL = the recipient hasn't read it
);

-- A booking's thread, newest first (keyset on id), and its latest message
-- for the chat list.
CREATE INDEX messages_booking_idx ON messages (booking_id, id DESC);

-- Unread only, so it stays small: per-chat unread counts, the nav badge and
-- mark-as-read. sender_id is included to skip the caller's own messages
-- without visiting the table.
CREATE INDEX messages_unread_idx ON messages (booking_id) INCLUDE (sender_id) WHERE read_at IS NULL;
