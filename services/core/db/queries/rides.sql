-- name: CreateRide :one
INSERT INTO rides (
    id,
    title,
    description,
    activity_type,
    device_name,
    bike_id,
    started_at,
    gpx_object_key,
    distance_km,
    moving_time_sec,
    elapsed_time_sec,
    elevation_gain_m,
    elevation_loss_m,
    avg_speed_kmh,
    max_speed_kmh,
    km_splits,
    simplified_route,
    climbs,
    sensor_summary
) VALUES (
    $1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, $12, $13, $14, $15, $16, $17, $18, $19
)
RETURNING *;

-- name: GetRide :one
SELECT * FROM rides
WHERE id = $1;

-- name: ListRides :many
SELECT
    id,
    title,
    description,
    activity_type,
    device_name,
    bike_id,
    started_at,
    gpx_object_key,
    distance_km,
    moving_time_sec,
    elapsed_time_sec,
    elevation_gain_m,
    elevation_loss_m,
    avg_speed_kmh,
    max_speed_kmh,
    created_at
FROM rides
WHERE
    (sqlc.narg('activity_type')::text IS NULL OR activity_type = sqlc.narg('activity_type'))
    AND (sqlc.narg('min_distance_km')::double precision IS NULL OR distance_km >= sqlc.narg('min_distance_km'))
    AND (sqlc.narg('search')::text IS NULL OR title ILIKE '%' || sqlc.narg('search') || '%')
    AND (sqlc.narg('bike_id')::uuid IS NULL OR bike_id = sqlc.narg('bike_id'))
ORDER BY started_at DESC
LIMIT $1 OFFSET $2;

-- name: DeleteRide :exec
DELETE FROM rides
WHERE id = $1;

-- name: ListHeatmapRoutes :many
SELECT
    id,
    title,
    activity_type,
    started_at,
    distance_km,
    simplified_route
FROM rides
WHERE (sqlc.narg('activity_type')::text IS NULL OR activity_type = sqlc.narg('activity_type'))
ORDER BY started_at DESC
LIMIT 200;
