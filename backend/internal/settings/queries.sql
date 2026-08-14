-- name: ListSettings :many
SELECT * FROM settings ORDER BY key;

-- name: GetSetting :one
SELECT * FROM settings WHERE key = $1;

-- name: GetSettingsByKeys :many
SELECT * FROM settings WHERE key = ANY($1::text[]) ORDER BY key;

-- Admin edits are upserts: a key that has never been written yet still needs
-- to save without a separate create step.
-- name: UpsertSetting :one
INSERT INTO settings (key, value)
VALUES ($1, $2)
ON CONFLICT (key) DO UPDATE SET value = EXCLUDED.value
RETURNING *;

-- name: DeleteSetting :execrows
DELETE FROM settings WHERE key = $1;
