DROP INDEX IF EXISTS walker_earnings_walker_idx;
CREATE INDEX walker_earnings_walker_idx ON walker_earnings (walker_id, created_at DESC);
