-- Columns are listed explicitly rather than using p.*, for two reasons:
-- search_vector is a generated tsvector that has no useful Go representation
-- and would land in the row struct as interface{}, and the LEFT JOIN LATERAL
-- image is nullable, so it is coalesced to '' — sqlc infers a plain string
-- from a lateral join and scanning NULL into it would fail at runtime for
-- every product that has no photo yet.

-- Catalog listing. Every filter is optional and collapses to a no-op when the
-- parameter is NULL, so one prepared statement serves every combination the
-- UI can produce. count(*) OVER () returns the unfiltered-by-paging total in
-- the same round trip, which keeps the filter logic in exactly one place
-- instead of duplicating the WHERE clause into a separate COUNT query.
-- name: ListProducts :many
SELECT
    p.id, p.slug, p.category_id, p.sku,
    p.name_ru, p.name_kk, p.description_ru, p.description_kk,
    p.price, p.old_price, p.stock_quantity,
    p.is_active, p.is_featured, p.attributes,
    p.rating_avg, p.review_count, p.created_at, p.updated_at,
    c.slug    AS category_slug,
    c.name_ru AS category_name_ru,
    c.name_kk AS category_name_kk,
    coalesce(img.path, '')::text AS primary_image,
    count(*) OVER () AS total_count
FROM products p
JOIN categories c ON c.id = p.category_id
LEFT JOIN LATERAL (
    SELECT pi.path
    FROM product_images pi
    WHERE pi.product_id = p.id
    ORDER BY pi.sort_order, pi.created_at
    LIMIT 1
) img ON true
WHERE
    -- Admin listings pass true to see drafts; the storefront never does.
    (sqlc.arg('include_inactive')::boolean OR p.is_active)

    -- Selecting a parent category also matches its children, so a top-level
    -- catalog page is not empty just because products sit one level down.
    AND (sqlc.narg('category_id')::uuid IS NULL
         OR p.category_id = sqlc.narg('category_id')::uuid
         OR c.parent_id   = sqlc.narg('category_id')::uuid)

    AND (sqlc.narg('min_price')::bigint IS NULL OR p.price >= sqlc.narg('min_price')::bigint)
    AND (sqlc.narg('max_price')::bigint IS NULL OR p.price <= sqlc.narg('max_price')::bigint)

    AND (sqlc.narg('in_stock')::boolean IS NULL
         OR (p.stock_quantity > 0) = sqlc.narg('in_stock')::boolean)

    AND (sqlc.narg('featured')::boolean IS NULL
         OR p.is_featured = sqlc.narg('featured')::boolean)

    -- Full-text first, then a trigram fallback so typos and partial words
    -- still find something. Both sides are index-backed.
    AND (sqlc.narg('search')::text IS NULL
         OR p.search_vector @@ plainto_tsquery('russian', sqlc.narg('search')::text)
         OR p.name_ru ILIKE '%' || sqlc.narg('search')::text || '%'
         OR p.name_kk ILIKE '%' || sqlc.narg('search')::text || '%')
ORDER BY
    -- Rows not matching the active sort key evaluate to NULL and tie, falling
    -- through to the created_at default. NULLS LAST is explicit because
    -- Postgres defaults DESC to NULLS FIRST.
    CASE WHEN sqlc.arg('sort')::text = 'price_asc'  THEN p.price        END ASC  NULLS LAST,
    CASE WHEN sqlc.arg('sort')::text = 'price_desc' THEN p.price        END DESC NULLS LAST,
    CASE WHEN sqlc.arg('sort')::text = 'rating'     THEN p.rating_avg   END DESC NULLS LAST,
    CASE WHEN sqlc.arg('sort')::text = 'popular'    THEN p.review_count END DESC NULLS LAST,
    CASE WHEN sqlc.arg('sort')::text = 'name'       THEN p.name_ru      END ASC  NULLS LAST,
    p.created_at DESC,
    -- Final tiebreaker: without it, equal sort keys can shuffle between
    -- pages and a product shows up twice or not at all.
    p.id
LIMIT sqlc.arg('lim') OFFSET sqlc.arg('off');

-- name: GetProductBySlug :one
SELECT
    p.id, p.slug, p.category_id, p.sku,
    p.name_ru, p.name_kk, p.description_ru, p.description_kk,
    p.price, p.old_price, p.stock_quantity,
    p.is_active, p.is_featured, p.attributes,
    p.rating_avg, p.review_count, p.created_at, p.updated_at,
    c.slug    AS category_slug,
    c.name_ru AS category_name_ru,
    c.name_kk AS category_name_kk
FROM products p
JOIN categories c ON c.id = p.category_id
WHERE p.slug = $1;

-- name: GetProductByID :one
SELECT
    p.id, p.slug, p.category_id, p.sku,
    p.name_ru, p.name_kk, p.description_ru, p.description_kk,
    p.price, p.old_price, p.stock_quantity,
    p.is_active, p.is_featured, p.attributes,
    p.rating_avg, p.review_count, p.created_at, p.updated_at,
    c.slug    AS category_slug,
    c.name_ru AS category_name_ru,
    c.name_kk AS category_name_kk
FROM products p
JOIN categories c ON c.id = p.category_id
WHERE p.id = $1;

-- name: ListFeaturedProducts :many
SELECT
    p.id, p.slug, p.category_id, p.sku,
    p.name_ru, p.name_kk, p.description_ru, p.description_kk,
    p.price, p.old_price, p.stock_quantity,
    p.is_active, p.is_featured, p.attributes,
    p.rating_avg, p.review_count, p.created_at, p.updated_at,
    c.slug    AS category_slug,
    c.name_ru AS category_name_ru,
    c.name_kk AS category_name_kk,
    coalesce(img.path, '')::text AS primary_image
FROM products p
JOIN categories c ON c.id = p.category_id
LEFT JOIN LATERAL (
    SELECT pi.path FROM product_images pi
    WHERE pi.product_id = p.id ORDER BY pi.sort_order, pi.created_at LIMIT 1
) img ON true
WHERE p.is_active AND p.is_featured
ORDER BY p.created_at DESC, p.id
LIMIT $1;

-- Same category, excluding the product being viewed. In-stock items first so
-- the block does not fill up with things that cannot be bought.
-- name: ListRelatedProducts :many
SELECT
    p.id, p.slug, p.category_id, p.sku,
    p.name_ru, p.name_kk, p.description_ru, p.description_kk,
    p.price, p.old_price, p.stock_quantity,
    p.is_active, p.is_featured, p.attributes,
    p.rating_avg, p.review_count, p.created_at, p.updated_at,
    c.slug    AS category_slug,
    c.name_ru AS category_name_ru,
    c.name_kk AS category_name_kk,
    coalesce(img.path, '')::text AS primary_image
FROM products p
JOIN categories c ON c.id = p.category_id
LEFT JOIN LATERAL (
    SELECT pi.path FROM product_images pi
    WHERE pi.product_id = p.id ORDER BY pi.sort_order, pi.created_at LIMIT 1
) img ON true
WHERE p.is_active
  AND p.category_id = sqlc.arg('category_id')
  AND p.id <> sqlc.arg('exclude_id')
ORDER BY (p.stock_quantity > 0) DESC, p.rating_avg DESC, p.created_at DESC, p.id
LIMIT sqlc.arg('lim');

-- Bulk fetch used when validating a cart or building an order, so the service
-- never issues one query per line item.
-- name: GetProductsByIDs :many
SELECT
    p.id, p.slug, p.name_ru, p.name_kk,
    p.price, p.stock_quantity, p.is_active,
    coalesce(img.path, '')::text AS primary_image
FROM products p
LEFT JOIN LATERAL (
    SELECT pi.path FROM product_images pi
    WHERE pi.product_id = p.id ORDER BY pi.sort_order, pi.created_at LIMIT 1
) img ON true
WHERE p.id = ANY($1::uuid[]);

-- Pass a nil UUID as exclude_id when creating; it matches no row.
-- name: ProductSlugExists :one
SELECT EXISTS (
    SELECT 1 FROM products
    WHERE slug = sqlc.arg('slug') AND id <> sqlc.arg('exclude_id')
);

-- Bounds for the catalog's price filter slider.
-- name: GetPriceRange :one
SELECT
    coalesce(min(price), 0)::bigint AS min_price,
    coalesce(max(price), 0)::bigint AS max_price
FROM products
WHERE is_active;

-- name: CreateProduct :one
INSERT INTO products (
    slug, category_id, sku, name_ru, name_kk,
    description_ru, description_kk, price, old_price,
    stock_quantity, is_active, is_featured, attributes
) VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, $12, $13)
RETURNING id;

-- name: UpdateProduct :one
UPDATE products
SET slug           = $2,
    category_id    = $3,
    sku            = $4,
    name_ru        = $5,
    name_kk        = $6,
    description_ru = $7,
    description_kk = $8,
    price          = $9,
    old_price      = $10,
    stock_quantity = $11,
    is_active      = $12,
    is_featured    = $13,
    attributes     = $14
WHERE id = $1
RETURNING id;

-- name: DeleteProduct :execrows
DELETE FROM products WHERE id = $1;

-- Conditional decrement: the WHERE guard makes overselling impossible even if
-- two checkouts race for the last item, since the row lock is taken here.
-- name: DecrementStock :execrows
UPDATE products
SET stock_quantity = stock_quantity - sqlc.arg('quantity')::int
WHERE id = sqlc.arg('id') AND stock_quantity >= sqlc.arg('quantity')::int;

-- name: ListProductImages :many
SELECT * FROM product_images
WHERE product_id = $1
ORDER BY sort_order, created_at;

-- name: ListImagesForProducts :many
SELECT * FROM product_images
WHERE product_id = ANY($1::uuid[])
ORDER BY product_id, sort_order, created_at;

-- name: AddProductImage :one
INSERT INTO product_images (product_id, path, alt_ru, alt_kk, sort_order)
VALUES ($1, $2, $3, $4, $5)
RETURNING *;

-- name: GetProductImage :one
SELECT * FROM product_images WHERE id = $1;

-- name: DeleteProductImage :execrows
DELETE FROM product_images WHERE id = $1;

-- name: DeleteProductImages :execrows
DELETE FROM product_images WHERE product_id = $1;

-- name: UpdateProductImageOrder :execrows
UPDATE product_images SET sort_order = $2 WHERE id = $1;
