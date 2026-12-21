-- name: CreateProject :exec
INSERT INTO projects (
    id, slug, name, tagline, category, year, summary, challenge, solution,
    deliverables, metrics, banner_media_id, mobile_banner_media_id,
    is_featured, status, sort_order, created_at, updated_at
) VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?);

-- name: GetProjectByID :one
SELECT
    p.id, p.slug, p.name, p.tagline, p.category, p.year,
    p.summary, p.challenge, p.solution, p.deliverables, p.metrics,
    p.banner_media_id, bm.url AS banner_url,
    p.mobile_banner_media_id, mbm.url AS mobile_banner_url,
    p.is_featured, p.status, p.sort_order, p.created_at, p.updated_at
FROM projects p
LEFT JOIN media bm ON p.banner_media_id = bm.id
LEFT JOIN media mbm ON p.mobile_banner_media_id = mbm.id
WHERE p.id = ? AND p.deleted_at IS NULL
LIMIT 1;

-- name: GetProjectBySlug :one
SELECT
    p.id, p.slug, p.name, p.tagline, p.category, p.year,
    p.summary, p.challenge, p.solution, p.deliverables, p.metrics,
    p.banner_media_id, bm.url AS banner_url,
    p.mobile_banner_media_id, mbm.url AS mobile_banner_url,
    p.is_featured, p.status, p.sort_order, p.created_at, p.updated_at
FROM projects p
LEFT JOIN media bm ON p.banner_media_id = bm.id
LEFT JOIN media mbm ON p.mobile_banner_media_id = mbm.id
WHERE p.slug = ? AND p.deleted_at IS NULL
LIMIT 1;

-- name: GetPublishedProjectBySlug :one
SELECT
    p.id, p.slug, p.name, p.tagline, p.category, p.year,
    p.summary, p.challenge, p.solution, p.deliverables, p.metrics,
    p.banner_media_id, bm.url AS banner_url,
    p.mobile_banner_media_id, mbm.url AS mobile_banner_url,
    p.is_featured, p.status, p.sort_order, p.created_at, p.updated_at
FROM projects p
LEFT JOIN media bm ON p.banner_media_id = bm.id
LEFT JOIN media mbm ON p.mobile_banner_media_id = mbm.id
WHERE p.slug = ? AND p.status = 'published' AND p.deleted_at IS NULL
LIMIT 1;

-- name: UpdateProject :exec
UPDATE projects
SET slug = ?, name = ?, tagline = ?, category = ?, year = ?,
    summary = ?, challenge = ?, solution = ?, deliverables = ?, metrics = ?,
    banner_media_id = ?, mobile_banner_media_id = ?,
    is_featured = ?, status = ?, sort_order = ?, updated_at = ?
WHERE id = ? AND deleted_at IS NULL;

-- name: UpdateProjectSortOrder :exec
UPDATE projects
SET sort_order = ?, updated_at = ?
WHERE id = ? AND deleted_at IS NULL;

-- name: SoftDeleteProject :exec
UPDATE projects
SET deleted_at = ?, updated_at = ?, slug = ?
WHERE id = ? AND deleted_at IS NULL;
