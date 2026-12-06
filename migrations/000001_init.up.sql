CREATE EXTENSION IF NOT EXISTS pgcrypto;

CREATE TABLE users (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    name TEXT NOT NULL,
    role TEXT NOT NULL CHECK (role IN ('rider', 'driver')),
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE TABLE drivers (
    user_id UUID PRIMARY KEY REFERENCES users(id),
    status TEXT NOT NULL DEFAULT 'offline' CHECK (status IN ('offline', 'online')),
    latitude DOUBLE PRECISION,
    longitude DOUBLE PRECISION,
    version BIGINT NOT NULL DEFAULT 0,
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    CONSTRAINT drivers_coordinates_complete CHECK (
        (latitude IS NULL AND longitude IS NULL)
        OR (latitude BETWEEN -90 AND 90 AND longitude BETWEEN -180 AND 180)
    )
);

CREATE TABLE trips (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    rider_id UUID NOT NULL REFERENCES users(id),
    driver_id UUID REFERENCES drivers(user_id),
    pickup_lat DOUBLE PRECISION NOT NULL CHECK (pickup_lat BETWEEN -90 AND 90),
    pickup_lng DOUBLE PRECISION NOT NULL CHECK (pickup_lng BETWEEN -180 AND 180),
    dropoff_lat DOUBLE PRECISION NOT NULL CHECK (dropoff_lat BETWEEN -90 AND 90),
    dropoff_lng DOUBLE PRECISION NOT NULL CHECK (dropoff_lng BETWEEN -180 AND 180),
    status TEXT NOT NULL CHECK (status IN (
        'REQUESTED', 'MATCHED', 'ACCEPTED', 'ONGOING', 'COMPLETED', 'CANCELLED'
    )),
    idempotency_key TEXT NOT NULL,
    version BIGINT NOT NULL DEFAULT 0,
    requested_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    completed_at TIMESTAMPTZ,
    UNIQUE (rider_id, idempotency_key)
);

CREATE TABLE trip_events (
    id BIGSERIAL PRIMARY KEY,
    trip_id UUID NOT NULL REFERENCES trips(id) ON DELETE CASCADE,
    from_status TEXT,
    to_status TEXT NOT NULL,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE TABLE fares (
    trip_id UUID PRIMARY KEY REFERENCES trips(id) ON DELETE CASCADE,
    estimated_fare NUMERIC(12, 2) NOT NULL CHECK (estimated_fare >= 0),
    final_fare NUMERIC(12, 2) CHECK (final_fare >= 0),
    currency TEXT NOT NULL DEFAULT 'IDR',
    surge_multiplier NUMERIC(5, 2) NOT NULL CHECK (surge_multiplier >= 1),
    calculated_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

-- Online-drivers lookup is bounded by status and kept ordered for recency.
CREATE INDEX idx_drivers_status_updated ON drivers(status, updated_at DESC);

-- Trip history scans use rider and newest-first ordering.
CREATE INDEX idx_trips_rider_requested ON trips(rider_id, requested_at DESC);

-- Driver history and workload aggregation filter by driver.
CREATE INDEX idx_trips_driver_requested ON trips(driver_id, requested_at DESC);

-- State filtering supports dispatch and analytics.
CREATE INDEX idx_trips_status ON trips(status);
