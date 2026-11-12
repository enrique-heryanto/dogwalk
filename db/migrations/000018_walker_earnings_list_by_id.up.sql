-- A walker's earnings page by id (the ledger is append-only, so id order is
-- insert order). amount is included so the ledger total is index-only.
DROP INDEX IF EXISTS walker_earnings_walker_idx;
CREATE INDEX walker_earnings_walker_idx ON walker_earnings (walker_id, id DESC) INCLUDE (amount);
