-- Storefront listing: only the cities a visitor may pick from.
-- name: ListActiveCities :many
SELECT * FROM cities
WHERE is_active
ORDER BY sort_order, name_ru;

-- Admin listing: every city, including hidden ones.
-- name: ListAllCities :many
SELECT * FROM cities
ORDER BY sort_order, name_ru;

-- The panel's only write. Names and slugs come from the reference migration
-- and are not editable: what the shop decides is which cities it serves and
-- in what order they appear in the picker.
-- name: UpdateCityVisibility :one
UPDATE cities
SET sort_order = $2,
    is_active  = $3
WHERE id = $1
RETURNING *;
