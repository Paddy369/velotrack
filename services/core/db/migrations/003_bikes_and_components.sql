CREATE TABLE IF NOT EXISTS bikes (
    id UUID PRIMARY KEY,
    name TEXT NOT NULL,
    brand TEXT NOT NULL DEFAULT '',
    model TEXT NOT NULL DEFAULT '',
    bike_type TEXT NOT NULL DEFAULT 'road',
    weight_kg DOUBLE PRECISION NOT NULL DEFAULT 0,
    total_distance_km DOUBLE PRECISION NOT NULL DEFAULT 0,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE TABLE IF NOT EXISTS bike_components (
    id UUID PRIMARY KEY,
    bike_id UUID NOT NULL REFERENCES bikes(id) ON DELETE CASCADE,
    name TEXT NOT NULL,
    component_type TEXT NOT NULL,
    distance_km DOUBLE PRECISION NOT NULL DEFAULT 0,
    max_distance_km DOUBLE PRECISION NOT NULL DEFAULT 3000,
    installed_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE INDEX IF NOT EXISTS idx_bike_components_bike_id ON bike_components (bike_id);

ALTER TABLE rides
    ADD COLUMN IF NOT EXISTS bike_id UUID REFERENCES bikes(id) ON DELETE SET NULL;

CREATE INDEX IF NOT EXISTS idx_rides_bike_id ON rides (bike_id);
