-- name: CreatePOI :one
INSERT INTO poi (
    name,
    description,
    latitude,
    longitude,
    "user",
    tenant
) VALUES (
    $1, $2, $3, $4, $5, $6
)
RETURNING *;

-- name: CreatePOIs :many
INSERT INTO poi (
    name,
    description,
    latitude,
    longitude,
    "user",
    tenant
)
SELECT
    unnest(sqlc.arg(names)::text[]),
    unnest(sqlc.narg(descriptions)::text[]),
    unnest(sqlc.arg(latitudes)::double precision[]),
    unnest(sqlc.arg(longitudes)::double precision[]),
    unnest(sqlc.arg(users)::text[]),
    unnest(sqlc.arg(tenants)::text[])
RETURNING *;


-- name: GetPOI :one
SELECT *
FROM poi
WHERE id = $1 AND tenant = $2;

-- name: ListPOIs :many
SELECT *
FROM poi
WHERE tenant = $1
ORDER BY id
LIMIT $2 OFFSET $3;

-- name: UpdatePOI :one
UPDATE poi
SET
    name = $2,
    description = COALESCE($3, description),
    latitude = $4,
    longitude = $5,
    updated_at = CURRENT_TIMESTAMP
WHERE id = $1 AND "user" = $6 AND tenant = $7
RETURNING *;

-- name: DeletePOI :exec
DELETE FROM poi
WHERE id = $1 AND "user" = $2 AND tenant = $3;

-- name: ListPOIsGeoJSONByBBox :one
SELECT jsonb_build_object(
    'type', 'FeatureCollection',
    'features', jsonb_agg(
        jsonb_build_object(
            'type', 'Feature',
            'geometry', jsonb_build_object(
                'type', 'Point',
                'coordinates', jsonb_build_array(longitude, latitude)
            ),
            'properties', jsonb_build_object(
                'id', id,
                'name', name,
                'description', description
            )
        )
    )
) AS geojson
FROM poi
WHERE latitude  >= sqlc.arg(min_lat) AND latitude  <= sqlc.arg(max_lat)
  AND longitude >= sqlc.arg(min_lon) AND longitude <= sqlc.arg(max_lon)
  AND tenant    =  sqlc.arg(tenant);