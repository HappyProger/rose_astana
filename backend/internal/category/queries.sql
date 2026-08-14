-- Storefront listing: only active categories, with the number of products a
-- visitor would actually see, so the UI can hide empty ones.
-- name: ListActiveCategories :many
SELECT c.*,
       (SELECT count(*) FROM products p
        WHERE p.category_id = c.id AND p.is_active) AS product_count
FROM categories c
WHERE c.is_active
ORDER BY c.sort_order, c.name_ru;

-- name: ListAllCategories :many
SELECT c.*,
       (SELECT count(*) FROM products p WHERE p.category_id = c.id) AS product_count
FROM categories c
ORDER BY c.sort_order, c.name_ru;

-- name: GetCategoryBySlug :one
SELECT * FROM categories WHERE slug = $1;

-- name: GetCategoryByID :one
SELECT * FROM categories WHERE id = $1;

-- name: CreateCategory :one
INSERT INTO categories (
    slug, name_ru, name_kk, description_ru, description_kk,
    image_path, parent_id, sort_order, is_active
) VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9)
RETURNING *;

-- name: UpdateCategory :one
UPDATE categories
SET slug           = $2,
    name_ru        = $3,
    name_kk        = $4,
    description_ru = $5,
    description_kk = $6,
    image_path     = $7,
    parent_id      = $8,
    sort_order     = $9,
    is_active      = $10
WHERE id = $1
RETURNING *;

-- name: DeleteCategory :execrows
DELETE FROM categories WHERE id = $1;

-- Products reference categories with ON DELETE RESTRICT, so the service
-- checks this first to return a clear error instead of a constraint violation.
-- name: CountProductsInCategory :one
SELECT count(*) FROM products WHERE category_id = $1;

-- Pre-flight check so the admin form can report a taken slug on the field
-- itself. The unique index remains the actual guarantee. Pass a nil UUID as
-- exclude_id when creating; it matches no row, so nothing is excluded.
-- name: CategorySlugExists :one
SELECT EXISTS (
    SELECT 1 FROM categories
    WHERE slug = sqlc.arg('slug') AND id <> sqlc.arg('exclude_id')
);
