-- name: SetLogin :exec
INSERT INTO csms.login (
    key, subject, name, roles, refresh_token, id_token, checked_until,
    expires_at
)
VALUES (
    sqlc.arg(key), sqlc.arg(subject), sqlc.arg(name), sqlc.arg(roles),
    sqlc.arg(refresh_token), sqlc.arg(id_token), sqlc.arg(checked_until),
    sqlc.arg(expires_at)
)
ON CONFLICT (key) DO UPDATE
SET
    subject = excluded.subject,
    name = excluded.name,
    roles = excluded.roles,
    refresh_token = excluded.refresh_token,
    id_token = excluded.id_token,
    checked_until = excluded.checked_until,
    expires_at = excluded.expires_at;

-- name: GetLogin :one
SELECT * FROM csms.login
WHERE key = sqlc.arg(key);

-- name: LockLogin :one
SELECT * FROM csms.login
WHERE key = sqlc.arg(key)
FOR UPDATE;

-- name: RemoveLogin :one
DELETE FROM csms.login
WHERE key = sqlc.arg(key)
RETURNING *;

-- name: RemoveUnusedLogins :exec
DELETE FROM csms.login
WHERE checked_until < now() - interval '1 day';
