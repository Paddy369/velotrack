ALTER TABLE rides
    ADD COLUMN IF NOT EXISTS sensor_summary JSONB NOT NULL DEFAULT '{}'::jsonb;
