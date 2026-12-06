-- Top drivers by number of completed trips.
SELECT
    d.user_id::text AS driver_id,
    COUNT(*) AS completed_trips
FROM trips t
JOIN drivers d ON d.user_id = t.driver_id
WHERE t.status = 'COMPLETED'
GROUP BY d.user_id
ORDER BY completed_trips DESC, driver_id;

-- Average completed-trip duration, grouped by hour requested.
SELECT
    DATE_TRUNC('hour', requested_at) AS hour_requested,
    AVG(EXTRACT(EPOCH FROM (completed_at - requested_at)) / 60.0)
        AS average_minutes
FROM trips
WHERE status = 'COMPLETED'
  AND completed_at IS NOT NULL
GROUP BY DATE_TRUNC('hour', requested_at)
ORDER BY hour_requested DESC;

-- Window-function ranking of each rider's trips newest-to-oldest.
SELECT
    rider_id::text,
    id::text AS trip_id,
    status,
    ROW_NUMBER() OVER (
        PARTITION BY rider_id
        ORDER BY requested_at DESC
    ) AS rider_trip_rank
FROM trips;

-- Double-assignment-safe driver claim example used by matching.
SELECT user_id::text
FROM drivers
WHERE status = 'online'
FOR UPDATE SKIP LOCKED
LIMIT 1;
