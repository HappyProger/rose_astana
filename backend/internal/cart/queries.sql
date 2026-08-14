-- name: GetCartByUserID :one
SELECT * FROM carts WHERE user_id = $1;

-- name: GetCartBySessionToken :one
SELECT * FROM carts WHERE session_token = $1;

-- name: CreateCart :one
INSERT INTO carts (user_id, session_token) VALUES ($1, $2) RETURNING *;

-- Cart lines carry live product data rather than a price snapshot: the cart
-- must reflect the current price, and only checkout freezes it.
-- name: ListCartItems :many
SELECT
    ci.*,
    p.slug           AS product_slug,
    p.name_ru        AS product_name_ru,
    p.name_kk        AS product_name_kk,
    p.price          AS product_price,
    p.old_price      AS product_old_price,
    p.stock_quantity AS product_stock,
    p.is_active      AS product_is_active,
    -- Coalesced because sqlc types a lateral-join column as non-nullable;
    -- a product with no photo yet would otherwise fail to scan.
    coalesce(img.path, '')::text AS product_image
FROM cart_items ci
JOIN products p ON p.id = ci.product_id
LEFT JOIN LATERAL (
    SELECT pi.path FROM product_images pi
    WHERE pi.product_id = p.id ORDER BY pi.sort_order, pi.created_at LIMIT 1
) img ON true
-- Bouquet lines carry no product and are listed by ListCartBouquets instead.
WHERE ci.cart_id = $1 AND ci.product_id IS NOT NULL
ORDER BY ci.created_at;

-- Assembled bouquets in the cart.
--
-- Deliberately a second query rather than a heterogeneous join: a single row
-- covering both kinds would carry fifteen nullable columns and force every
-- reader to work out which half is real. Two focused row types cost one extra
-- round trip on a handful of rows and are far easier to get right. The service
-- merges them by created_at.
-- name: ListCartBouquets :many
SELECT
    ci.id,
    ci.bouquet_id,
    ci.quantity,
    ci.created_at,
    b.flowers_total,
    b.wrapping_price,
    b.total,
    b.composition,
    -- LEFT JOIN and coalesce: wrapping is optional, and a bouquet assembled
    -- without one must still appear in the cart rather than being filtered
    -- out by the join.
    coalesce(w.name_ru, '')::text AS wrapping_name_ru,
    coalesce(w.name_kk, '')::text AS wrapping_name_kk,
    coalesce(w.image_path, '')::text AS wrapping_image
FROM cart_items ci
JOIN custom_bouquets b ON b.id = ci.bouquet_id
LEFT JOIN wrappings w ON w.id = b.wrapping_id
WHERE ci.cart_id = $1 AND ci.bouquet_id IS NOT NULL
ORDER BY ci.created_at;

-- Each assembled bouquet is its own line: two bouquets are different things
-- even when their composition happens to match, so there is no upsert here.
-- name: AddBouquetToCart :one
INSERT INTO cart_items (cart_id, bouquet_id, quantity)
VALUES ($1, $2, $3)
RETURNING *;

-- name: SetBouquetQuantity :one
UPDATE cart_items
SET quantity = $3
WHERE cart_id = $1 AND bouquet_id = $2
RETURNING *;

-- name: DeleteBouquetCartItem :execrows
DELETE FROM cart_items WHERE cart_id = $1 AND bouquet_id = $2;

-- Adding a product already in the cart bumps its quantity instead of
-- creating a duplicate line.
-- name: AddCartItem :one
INSERT INTO cart_items (cart_id, product_id, quantity)
VALUES ($1, $2, $3)
ON CONFLICT (cart_id, product_id)
DO UPDATE SET quantity = cart_items.quantity + EXCLUDED.quantity
RETURNING *;

-- name: SetCartItemQuantity :one
UPDATE cart_items
SET quantity = $3
WHERE cart_id = $1 AND product_id = $2
RETURNING *;

-- name: DeleteCartItem :execrows
DELETE FROM cart_items WHERE cart_id = $1 AND product_id = $2;

-- name: ClearCart :execrows
DELETE FROM cart_items WHERE cart_id = $1;

-- name: DeleteCart :execrows
DELETE FROM carts WHERE id = $1;

-- Sign-in merge: guest lines are folded into the user's existing cart,
-- summing quantities where the same product appears in both.
-- name: MergeCartItems :execrows
INSERT INTO cart_items (cart_id, product_id, bouquet_id, quantity)
-- The source is aliased because the insert target is the same table.
--
-- Bouquet lines come across too. They never hit the ON CONFLICT clause: the
-- unique index is on (cart_id, product_id), and NULLs are distinct in a unique
-- index, so each assembled bouquet is inserted as its own row.
SELECT sqlc.arg('target_cart_id'), src.product_id, src.bouquet_id, src.quantity
FROM cart_items src
WHERE src.cart_id = sqlc.arg('source_cart_id')
ON CONFLICT (cart_id, product_id)
DO UPDATE SET quantity = cart_items.quantity + EXCLUDED.quantity;

-- Bumps updated_at so the abandoned-cart sweep does not delete a live cart
-- whose lines changed without the cart row itself being written.
-- name: TouchCart :execrows
UPDATE carts SET updated_at = now() WHERE id = $1;

-- name: DeleteAbandonedGuestCarts :execrows
DELETE FROM carts
WHERE user_id IS NULL
  AND updated_at < now() - make_interval(days => sqlc.arg('older_than_days')::int);
