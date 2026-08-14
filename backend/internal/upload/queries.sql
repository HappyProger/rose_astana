-- name: CreateUpload :one
INSERT INTO uploads (path, original_name, mime_type, size_bytes, folder, uploaded_by)
VALUES ($1, $2, $3, $4, $5, $6)
RETURNING *;

-- name: GetUploadByID :one
SELECT * FROM uploads WHERE id = $1;

-- name: GetUploadByPath :one
SELECT * FROM uploads WHERE path = $1;

-- Named parameters so the optional folder filter is generated as a nullable
-- pointer rather than a positional non-null string.
-- name: ListUploads :many
SELECT *, count(*) OVER () AS total_count
FROM uploads
WHERE (sqlc.narg('folder')::text IS NULL OR folder = sqlc.narg('folder')::text)
ORDER BY created_at DESC
LIMIT sqlc.arg('lim') OFFSET sqlc.arg('off');

-- name: DeleteUpload :execrows
DELETE FROM uploads WHERE id = $1;
