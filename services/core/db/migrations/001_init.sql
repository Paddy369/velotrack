CREATE TABLE IF NOT EXISTS rides (
    id UUID PRIMARY KEY,
    title TEXT NOT NULL,
    description TEXT NOT NULL DEFAULT '',
    activity_type TEXT NOT NULL DEFAULT 'cycling',
    device_name TEXT NOT NULL DEFAULT '',
    started_at TIMESTAMPTZ NOT NULL,
    gpx_object_key TEXT NOT NULL,
    distance_km DOUBLE PRECISION NOT NULL DEFAULT 0,
    moving_time_sec BIGINT NOT NULL DEFAULT 0,
    elapsed_time_sec BIGINT NOT NULL DEFAULT 0,
    elevation_gain_m DOUBLE PRECISION NOT NULL DEFAULT 0,
    elevation_loss_m DOUBLE PRECISION NOT NULL DEFAULT 0,
    avg_speed_kmh DOUBLE PRECISION NOT NULL DEFAULT 0,
    max_speed_kmh DOUBLE PRECISION NOT NULL DEFAULT 0,
    km_splits JSONB NOT NULL DEFAULT '[]'::jsonb,
    simplified_route JSONB NOT NULL DEFAULT '[]'::jsonb,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE INDEX IF NOT EXISTS idx_rides_started_at ON rides (started_at DESC);
CREATE INDEX IF NOT EXISTS idx_rides_activity_type ON rides (activity_type);
