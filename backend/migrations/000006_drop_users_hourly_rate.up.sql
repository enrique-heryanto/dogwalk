-- Walk price is flat for now (see internal/booking); a walker rate, if it comes
-- back, belongs on walker_profiles as BIGINT whole rupiah, not a NUMERIC here.
ALTER TABLE users DROP COLUMN hourly_rate;
