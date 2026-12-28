-- name: GetLastEvent :one
SELECT event_id
FROM csms.last_event
WHERE protocol = sqlc.arg(protocol);

-- name: SetLastEvent :exec
INSERT INTO csms.last_event (protocol, event_id)
VALUES (sqlc.arg(protocol), sqlc.arg(event_id))
ON CONFLICT (protocol) DO UPDATE
SET event_id = excluded.event_id;

-- UpdateSession adds what an event told. The same event twice changes nothing,
-- and an old reading that arrives late does not replace a newer one. The
-- reading at the end is the last one, whatever its time.
-- name: UpdateSession :exec
INSERT INTO csms.session AS known (
    protocol, station_id, transaction_id, evse_id, connector_id, token,
    started_at, ended_at, stop_reason, first_reading, first_reading_at,
    last_reading, last_reading_at
)
SELECT
    sqlc.arg(protocol), sqlc.arg(station_id), sqlc.arg(transaction_id),
    sqlc.narg(evse_id), sqlc.narg(connector_id), sqlc.narg(token),
    sqlc.narg(started_at), sqlc.narg(ended_at), sqlc.narg(stop_reason),
    sqlc.narg(first_reading), sqlc.narg(first_reading_at),
    sqlc.narg(last_reading), sqlc.narg(last_reading_at)
WHERE
    NOT sqlc.arg(only_existing)::boolean
    OR EXISTS (
        SELECT 1
        FROM csms.session
        WHERE
            protocol = sqlc.arg(protocol)
            AND station_id = sqlc.arg(station_id)
            AND transaction_id = sqlc.arg(transaction_id)
    )
ON CONFLICT (station_id, transaction_id, protocol) DO UPDATE
SET
    evse_id = coalesce(known.evse_id, excluded.evse_id),
    connector_id = coalesce(known.connector_id, excluded.connector_id),
    token = coalesce(known.token, excluded.token),
    started_at = coalesce(known.started_at, excluded.started_at),
    ended_at = coalesce(known.ended_at, excluded.ended_at),
    stop_reason = coalesce(known.stop_reason, excluded.stop_reason),
    (first_reading, first_reading_at) = (
        SELECT reading, at
        FROM (
            VALUES
                (known.first_reading, known.first_reading_at),
                (excluded.first_reading, excluded.first_reading_at)
        ) AS readings (reading, at)
        ORDER BY at ASC NULLS LAST
        LIMIT 1
    ),
    (last_reading, last_reading_at) = (
        SELECT reading, at
        FROM (
            VALUES
                (known.last_reading, known.last_reading_at, known.ended_at),
                (
                    excluded.last_reading, excluded.last_reading_at,
                    excluded.ended_at
                )
        ) AS readings (reading, at, ended_at)
        ORDER BY at IS NULL, ended_at IS NULL, at DESC
        LIMIT 1
    );

-- ListSessions returns each session with the site where its station is now. It
-- returns the ones of every site, or only of the sites in a list in JSON.
-- name: ListSessions :many
SELECT
    sqlc.embed(charge),
    coalesce(place.site_id, 0)::bigint AS site_id
FROM csms.session AS charge
LEFT JOIN csms.station_site AS place
    ON place.station_key = lower(charge.station_id)
WHERE
    charge.id < sqlc.arg(before)
    AND (
        sqlc.arg(every_site)::boolean
        OR place.site_id IN (
            SELECT value::bigint
            FROM jsonb_array_elements_text(sqlc.arg(sites)::jsonb)
        )
    )
    AND (
        sqlc.arg(station_id)::text = ''
        OR lower(charge.station_id) = lower(sqlc.arg(station_id)::text)
    )
    AND (NOT sqlc.arg(only_open)::boolean OR charge.ended_at IS NULL)
ORDER BY charge.id DESC
LIMIT sqlc.arg(maximum);
