-- name: ListPrograms :many
SELECT id, name, roles, created_at, expires_at
FROM csms.program
WHERE name > sqlc.arg(after)
ORDER BY name
LIMIT sqlc.arg(maximum);

-- name: GetProgram :one
SELECT id, name, roles, created_at, expires_at
FROM csms.program
WHERE id = sqlc.arg(id);

-- name: FindProgram :one
SELECT id, name, roles
FROM csms.program
WHERE
    key = sqlc.arg(key)
    AND (expires_at IS NULL OR expires_at > now());

-- name: AddProgram :one
INSERT INTO csms.program (name, key, roles, expires_at)
VALUES (
    sqlc.arg(name), sqlc.arg(key), sqlc.arg(roles), sqlc.arg(expires_at)
)
RETURNING id, created_at;

-- name: RemoveProgram :execrows
DELETE FROM csms.program
WHERE id = sqlc.arg(id);
