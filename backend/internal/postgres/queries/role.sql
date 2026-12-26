-- name: ListRoles :many
SELECT * FROM csms.role
ORDER BY name;

-- name: SetRole :exec
INSERT INTO csms.role (name, description, permissions)
VALUES (sqlc.arg(name), sqlc.arg(description), sqlc.arg(permissions))
ON CONFLICT (name) DO UPDATE
SET
    description = excluded.description,
    permissions = excluded.permissions;

-- name: RemoveRole :execrows
DELETE FROM csms.role
WHERE name = sqlc.arg(name);
