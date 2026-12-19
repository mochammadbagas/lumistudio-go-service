-- name: GetLandingSectionByKey :one
SELECT id, section_key, section_value, updated_by, created_at, updated_at
FROM landing_sections
WHERE section_key = ?
LIMIT 1;

-- name: ListLandingSections :many
SELECT id, section_key, section_value, updated_by, created_at, updated_at
FROM landing_sections
ORDER BY section_key ASC;

-- name: UpsertLandingSection :exec
INSERT INTO landing_sections (id, section_key, section_value, updated_by, created_at, updated_at)
VALUES (?, ?, ?, ?, ?, ?)
ON DUPLICATE KEY UPDATE
    section_value = VALUES(section_value),
    updated_by = VALUES(updated_by),
    updated_at = VALUES(updated_at);
