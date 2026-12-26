-- name: AddAudit :one
INSERT INTO csms.audit (user_subject, user_name, operation, target)
VALUES (
    sqlc.arg(user_subject), sqlc.arg(user_name), sqlc.arg(operation),
    sqlc.arg(target)
)
RETURNING id;

-- name: FinishAudit :exec
UPDATE csms.audit
SET target = sqlc.arg(target), status = sqlc.arg(status)
WHERE id = sqlc.arg(id);

-- name: ListAudit :many
SELECT * FROM csms.audit
WHERE id < sqlc.arg(before)
ORDER BY id DESC
LIMIT sqlc.arg(maximum);
