-- ListRoles returns the sites of each role as a list in JSON.
-- name: ListRoles :many
SELECT
    role.name,
    role.description,
    role.permissions,
    role.every_site,
    (
        SELECT coalesce(jsonb_agg(site_id ORDER BY site_id), '[]')
        FROM csms.role_site
        WHERE role_name = role.name
    )::jsonb AS sites
FROM csms.role
ORDER BY role.name;

-- SetRole also replaces the sites of the role.
-- name: SetRole :exec
WITH changed AS (
    INSERT INTO csms.role (name, description, permissions, every_site)
    VALUES (
        sqlc.arg(name), sqlc.arg(description), sqlc.arg(permissions),
        sqlc.arg(every_site)
    )
    ON CONFLICT (name) DO UPDATE
    SET
        description = excluded.description,
        permissions = excluded.permissions,
        every_site = excluded.every_site
),

wanted AS (
    SELECT value::bigint AS site_id
    FROM jsonb_array_elements_text(sqlc.arg(sites)::jsonb)
),

removed AS (
    DELETE FROM csms.role_site
    WHERE
        role_name = sqlc.arg(name)
        AND site_id NOT IN (SELECT wanted.site_id FROM wanted)
)

INSERT INTO csms.role_site (role_name, site_id)
SELECT
    sqlc.arg(name),
    wanted.site_id
FROM wanted
ON CONFLICT DO NOTHING;

-- name: RemoveRole :execrows
DELETE FROM csms.role
WHERE name = sqlc.arg(name);
