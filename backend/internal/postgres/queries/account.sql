-- name: ListAccounts :many
SELECT id, name, email, first_name, last_name, enabled, roles, created_at
FROM csms.account
WHERE
    name > sqlc.arg(after)
    AND strpos(
        lower(concat_ws(' ', name, email, first_name, last_name)),
        lower(sqlc.arg(search)::text)
    ) > 0
ORDER BY name
LIMIT sqlc.arg(maximum);

-- name: GetAccount :one
SELECT id, name, email, first_name, last_name, enabled, roles, created_at
FROM csms.account
WHERE id = sqlc.arg(id);

-- name: FindAccount :one
SELECT id FROM csms.account
WHERE name = sqlc.arg(name);

-- name: AddAccount :one
INSERT INTO csms.account (
    name, email, first_name, last_name, enabled, roles, password_hash
)
VALUES (
    sqlc.arg(name), sqlc.arg(email), sqlc.arg(first_name),
    sqlc.arg(last_name), sqlc.arg(enabled), sqlc.arg(roles),
    sqlc.arg(password_hash)
)
RETURNING id, created_at;

-- UpdateAccount has the next request of each browser read the user again.
-- name: UpdateAccount :execrows
WITH rechecked AS (
    UPDATE csms.login
    SET checked_until = now()
    WHERE subject = sqlc.arg(id) AND checked_until > now()
)

UPDATE csms.account
SET
    email = sqlc.arg(email),
    first_name = sqlc.arg(first_name),
    last_name = sqlc.arg(last_name),
    enabled = sqlc.arg(enabled),
    roles = sqlc.arg(roles)
WHERE id = sqlc.arg(id);

-- SetPassword signs the user out everywhere, and ends a lock.
-- name: SetPassword :execrows
WITH signed_out AS (
    DELETE FROM csms.login
    WHERE subject = sqlc.arg(id)
)

UPDATE csms.account
SET
    password_hash = sqlc.arg(password_hash),
    must_change = sqlc.arg(must_change),
    failures = 0,
    locked_until = NULL
WHERE id = sqlc.arg(id);

-- name: RemoveAccount :execrows
WITH signed_out AS (
    DELETE FROM csms.login
    WHERE subject = sqlc.arg(id)
)

DELETE FROM csms.account
WHERE id = sqlc.arg(id);

-- StartAttempt counts a wrong password before the program checks it, so many
-- guesses at once count too. The fifth one locks the user out for a minute,
-- and each later one for twice as long, up to 15 minutes.
-- name: StartAttempt :one
UPDATE csms.account
SET
    failures = failures + 1,
    locked_until = CASE
        WHEN failures >= 4
            THEN
                now() + interval '1 minute'
                * least(power(2, least(failures - 4, 4)), 15)
    END
WHERE
    name = sqlc.arg(name)
    AND enabled
    AND (locked_until IS NULL OR locked_until <= now())
RETURNING id, name, roles, password_hash, must_change;

-- name: EndAttempt :exec
UPDATE csms.account
SET failures = 0, locked_until = NULL
WHERE id = sqlc.arg(id);
