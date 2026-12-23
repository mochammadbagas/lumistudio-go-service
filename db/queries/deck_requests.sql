-- name: CreateDeckRequest :exec
INSERT INTO deck_requests (
    id, name, email, company, timeline, email_status, ip_address, created_at
) VALUES (?, ?, ?, ?, ?, ?, ?, ?);

-- name: GetDeckRequestByID :one
SELECT
    id, name, email, company, timeline, email_status, ip_address, created_at
FROM deck_requests
WHERE id = ?
LIMIT 1;

-- name: UpdateDeckRequestEmailStatus :exec
UPDATE deck_requests
SET email_status = ?
WHERE id = ?;
