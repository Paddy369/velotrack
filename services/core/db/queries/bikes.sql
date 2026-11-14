-- name: CreateBike :one
INSERT INTO bikes (id, name, brand, model, bike_type, weight_kg)
VALUES ($1, $2, $3, $4, $5, $6)
RETURNING *;

-- name: ListBikes :many
SELECT * FROM bikes
ORDER BY created_at DESC;

-- name: GetBike :one
SELECT * FROM bikes
WHERE id = $1;

-- name: DeleteBike :exec
DELETE FROM bikes
WHERE id = $1;

-- name: AdjustBikeDistance :exec
UPDATE bikes
SET total_distance_km = GREATEST(0, total_distance_km + $2)
WHERE id = $1;

-- name: CreateBikeComponent :one
INSERT INTO bike_components (id, bike_id, name, component_type, distance_km, max_distance_km)
VALUES ($1, $2, $3, $4, $5, $6)
RETURNING *;

-- name: ListBikeComponents :many
SELECT * FROM bike_components
WHERE bike_id = $1
ORDER BY installed_at ASC;

-- name: ListAllBikeComponents :many
SELECT * FROM bike_components
ORDER BY installed_at ASC;

-- name: AdjustBikeComponentsDistance :exec
UPDATE bike_components
SET distance_km = GREATEST(0, distance_km + $2)
WHERE bike_id = $1;

-- name: ResetBikeComponent :one
UPDATE bike_components
SET distance_km = 0, installed_at = NOW()
WHERE id = $1 AND bike_id = $2
RETURNING *;

-- name: DeleteBikeComponent :exec
DELETE FROM bike_components
WHERE id = $1 AND bike_id = $2;
