ALTER TABLE drivers DROP CONSTRAINT drivers_status_check;
ALTER TABLE drivers ADD CONSTRAINT drivers_status_check
    CHECK (status IN ('offline', 'online', 'busy'));
