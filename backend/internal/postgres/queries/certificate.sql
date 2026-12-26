-- name: SetCertificate :exec
INSERT INTO csms.certificate (station_key, protocol, expires_at)
VALUES (
    lower(sqlc.arg(station_id)::text), sqlc.arg(protocol),
    sqlc.arg(expires_at)
)
ON CONFLICT (station_key) DO UPDATE
SET protocol = excluded.protocol, expires_at = excluded.expires_at;

-- name: GetCertificateExpiry :one
SELECT expires_at FROM csms.certificate
WHERE station_key = lower(sqlc.arg(station_id)::text);

-- name: ListEndingCertificates :many
SELECT * FROM csms.certificate
WHERE expires_at < sqlc.arg(before)
ORDER BY expires_at;

-- name: RemoveCertificate :exec
DELETE FROM csms.certificate
WHERE station_key = lower(sqlc.arg(station_id)::text);
