-- No column default (the app sets it on insert), so add it nullable, backfill
-- existing profiles as accepting - they were all bookable before the flag -
-- then make it NOT NULL.
ALTER TABLE walker_profiles ADD COLUMN accepting_bookings BOOLEAN;
UPDATE walker_profiles SET accepting_bookings = true;
ALTER TABLE walker_profiles ALTER COLUMN accepting_bookings SET NOT NULL;
