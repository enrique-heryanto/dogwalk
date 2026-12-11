-- Provider calls a payment owes after its transaction commits (outbox): a
-- refund to send, or a checkout to close. They're written in the same
-- transaction as the booking change that caused them and sent afterwards by
-- the worker's send_payment_tasks job, which retries with backoff. No provider
-- call ever runs inside a transaction.
--
-- No ON DELETE CASCADE: a refund owed is a financial record.
CREATE TABLE payment_tasks (
    id         BIGINT GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    payment_id BIGINT NOT NULL REFERENCES payments (id),
    kind       TEXT NOT NULL,    -- 'refund' | 'expire_checkout' (checked in app)
    amount     BIGINT,           -- refunds only, whole rupiah
    status     TEXT NOT NULL,    -- 'pending' | 'done' | 'failed' (checked in app)
    attempts   INT NOT NULL,
    last_error TEXT,
    run_at     TIMESTAMPTZ NOT NULL,  -- next try; a claimed task's lease
    created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT now()
);

-- The worker's claim: pending tasks that are due, oldest first.
CREATE INDEX payment_tasks_due_idx ON payment_tasks (run_at) WHERE status = 'pending';
