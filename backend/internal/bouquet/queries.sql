-- --- flowers ----------------------------------------------------------------

-- Storefront palette. Stock is returned so the constructor can show "12 left"
-- and cap the stepper, rather than accepting an order it cannot fill.
-- name: ListActiveFlowers :many
SELECT * FROM flowers
WHERE is_active
ORDER BY sort_order, name_ru;

-- name: ListAllFlowers :many
SELECT * FROM flowers
ORDER BY sort_order, name_ru;

-- name: GetFlowerByID :one
SELECT * FROM flowers WHERE id = $1;

-- Bulk fetch for validating an assembled bouquet, so the service never issues
-- one query per stem type.
-- name: GetFlowersByIDs :many
SELECT * FROM flowers WHERE id = ANY($1::uuid[]);

-- name: FlowerSlugExists :one
SELECT EXISTS (
    SELECT 1 FROM flowers
    WHERE slug = sqlc.arg('slug') AND id <> sqlc.arg('exclude_id')
);

-- name: CreateFlower :one
INSERT INTO flowers (
    slug, name_ru, name_kk, price, stock_quantity, image_path,
    color_hex, min_per_bouquet, max_per_bouquet, is_active, sort_order
) VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11)
RETURNING *;

-- name: UpdateFlower :one
UPDATE flowers
SET slug            = $2,
    name_ru         = $3,
    name_kk         = $4,
    price           = $5,
    stock_quantity  = $6,
    image_path      = $7,
    color_hex       = $8,
    min_per_bouquet = $9,
    max_per_bouquet = $10,
    is_active       = $11,
    sort_order      = $12
WHERE id = $1
RETURNING *;

-- name: DeleteFlower :execrows
DELETE FROM flowers WHERE id = $1;

-- Conditional decrement, the same guard the catalog uses: two checkouts
-- racing for the last stems cannot both succeed.
-- name: DecrementFlowerStock :execrows
UPDATE flowers
SET stock_quantity = stock_quantity - sqlc.arg('quantity')::int
WHERE id = sqlc.arg('id') AND stock_quantity >= sqlc.arg('quantity')::int;

-- --- wrappings --------------------------------------------------------------

-- name: ListActiveWrappings :many
SELECT * FROM wrappings
WHERE is_active
ORDER BY sort_order, price;

-- name: ListAllWrappings :many
SELECT * FROM wrappings
ORDER BY sort_order, price;

-- name: GetWrappingByID :one
SELECT * FROM wrappings WHERE id = $1;

-- name: WrappingSlugExists :one
SELECT EXISTS (
    SELECT 1 FROM wrappings
    WHERE slug = sqlc.arg('slug') AND id <> sqlc.arg('exclude_id')
);

-- name: CreateWrapping :one
INSERT INTO wrappings (
    slug, name_ru, name_kk, description_ru, description_kk,
    price, image_path, is_active, sort_order
) VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9)
RETURNING *;

-- name: UpdateWrapping :one
UPDATE wrappings
SET slug           = $2,
    name_ru        = $3,
    name_kk        = $4,
    description_ru = $5,
    description_kk = $6,
    price          = $7,
    image_path     = $8,
    is_active      = $9,
    sort_order     = $10
WHERE id = $1
RETURNING *;

-- name: DeleteWrapping :execrows
DELETE FROM wrappings WHERE id = $1;

-- Wrappings are referenced by assembled bouquets with ON DELETE RESTRICT, so
-- the service checks this first and reports how many are in the way instead
-- of surfacing a constraint violation as a 500.
-- The cast keeps the parameter a plain uuid: the column became nullable when
-- wrapping was made optional, and without it the generated signature would ask
-- callers for a pointer to look up a wrapping they already hold by id.
-- name: CountBouquetsWithWrapping :one
SELECT count(*) FROM custom_bouquets WHERE wrapping_id = sqlc.arg('wrapping_id')::uuid;

-- name: CountBouquetsWithFlower :one
SELECT count(*) FROM custom_bouquet_items WHERE flower_id = $1;

-- --- assembled bouquets -----------------------------------------------------

-- name: CreateCustomBouquet :one
INSERT INTO custom_bouquets (
    wrapping_id, flowers_total, wrapping_price, total, composition
) VALUES ($1, $2, $3, $4, $5)
RETURNING *;

-- name: CreateCustomBouquetItem :one
INSERT INTO custom_bouquet_items (bouquet_id, flower_id, quantity, unit_price)
VALUES ($1, $2, $3, $4)
RETURNING *;

-- name: GetCustomBouquet :one
SELECT * FROM custom_bouquets WHERE id = $1;

-- Used at checkout to decrement each flower's stock.
-- name: ListCustomBouquetItems :many
SELECT * FROM custom_bouquet_items WHERE bouquet_id = $1;

-- name: ListItemsForBouquets :many
SELECT * FROM custom_bouquet_items
WHERE bouquet_id = ANY($1::uuid[]);
