-- name: AddSite :one
INSERT INTO csms.site (
    name, address, postal_code, city, country, latitude, longitude, time_zone
)
VALUES (
    sqlc.arg(name), sqlc.arg(address), sqlc.arg(postal_code), sqlc.arg(city),
    sqlc.arg(country), sqlc.arg(latitude), sqlc.arg(longitude),
    sqlc.arg(time_zone)
)
RETURNING id;

-- name: SetSite :execrows
UPDATE csms.site
SET
    name = sqlc.arg(name),
    address = sqlc.arg(address),
    postal_code = sqlc.arg(postal_code),
    city = sqlc.arg(city),
    country = sqlc.arg(country),
    latitude = sqlc.arg(latitude),
    longitude = sqlc.arg(longitude),
    time_zone = sqlc.arg(time_zone)
WHERE id = sqlc.arg(id);

-- name: GetSite :one
SELECT * FROM csms.site
WHERE id = sqlc.arg(id);

-- name: ListSites :many
SELECT * FROM csms.site
WHERE id > sqlc.arg(after)
ORDER BY id
LIMIT sqlc.arg(maximum);

-- name: RemoveSite :execrows
DELETE FROM csms.site
WHERE id = sqlc.arg(id);

-- name: SetStationSite :exec
INSERT INTO csms.station_site (station_key, site_id)
VALUES (lower(sqlc.arg(station_id)::text), sqlc.arg(site_id))
ON CONFLICT (station_key) DO UPDATE
SET site_id = excluded.site_id;

-- name: RemoveStationSite :exec
DELETE FROM csms.station_site
WHERE station_key = lower(sqlc.arg(station_id)::text);

-- name: GetStationSite :one
SELECT site_id FROM csms.station_site
WHERE station_key = lower(sqlc.arg(station_id)::text);
