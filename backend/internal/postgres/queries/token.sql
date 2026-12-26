-- name: GetToken :one
SELECT id, group_id, holder, blocked, expires_at
FROM csms.token
WHERE id_key = lower(sqlc.arg(id)::text);

-- name: SetToken :exec
INSERT INTO csms.token (id, group_id, holder, blocked, expires_at)
VALUES (
    sqlc.arg(id), sqlc.arg(group_id), sqlc.arg(holder), sqlc.arg(blocked),
    sqlc.arg(expires_at)
)
ON CONFLICT (id_key) DO UPDATE
SET
    id = excluded.id,
    group_id = excluded.group_id,
    holder = excluded.holder,
    blocked = excluded.blocked,
    expires_at = excluded.expires_at;

-- name: RemoveToken :execrows
DELETE FROM csms.token
WHERE id_key = lower(sqlc.arg(id)::text);

-- name: ListTokens :many
SELECT id, group_id, holder, blocked, expires_at
FROM csms.token
WHERE id_key > lower(sqlc.arg(after)::text)
ORDER BY id_key
LIMIT sqlc.arg(maximum);
