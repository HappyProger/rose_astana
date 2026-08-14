-- name: CreateReview :one
INSERT INTO reviews (product_id, user_id, author_name, rating, body, is_approved)
VALUES ($1, $2, $3, $4, $5, $6)
RETURNING *;

-- name: GetReviewByID :one
SELECT * FROM reviews WHERE id = $1;

-- name: ListApprovedProductReviews :many
SELECT *, count(*) OVER () AS total_count
FROM reviews
WHERE is_approved AND product_id = sqlc.arg('product_id')
ORDER BY created_at DESC, id
LIMIT sqlc.arg('lim') OFFSET sqlc.arg('off');

-- Public /reviews page: shop-wide feedback plus product reviews, with the
-- product identified where there is one.
-- name: ListApprovedReviews :many
SELECT
    r.*,
    p.slug    AS product_slug,
    p.name_ru AS product_name_ru,
    p.name_kk AS product_name_kk,
    count(*) OVER () AS total_count
FROM reviews r
LEFT JOIN products p ON p.id = r.product_id
WHERE r.is_approved
  -- NULL or false: everything. true: shop-wide reviews only.
  AND (sqlc.narg('only_shop')::boolean IS NULL
       OR NOT sqlc.narg('only_shop')::boolean
       OR r.product_id IS NULL)
ORDER BY r.created_at DESC, r.id
LIMIT sqlc.arg('lim') OFFSET sqlc.arg('off');

-- Moderation queue. approved = NULL shows everything, false shows the
-- pending backlog the admin actually needs to act on.
-- name: ListReviewsAdmin :many
SELECT
    r.*,
    p.slug    AS product_slug,
    p.name_ru AS product_name_ru,
    p.name_kk AS product_name_kk,
    count(*) OVER () AS total_count
FROM reviews r
LEFT JOIN products p ON p.id = r.product_id
WHERE (sqlc.narg('approved')::boolean IS NULL OR r.is_approved = sqlc.narg('approved')::boolean)
  AND (sqlc.narg('product_id')::uuid IS NULL OR r.product_id = sqlc.narg('product_id')::uuid)
ORDER BY r.created_at DESC, r.id
LIMIT sqlc.arg('lim') OFFSET sqlc.arg('off');

-- name: SetReviewApproved :one
UPDATE reviews SET is_approved = $2 WHERE id = $1 RETURNING *;

-- name: DeleteReview :execrows
DELETE FROM reviews WHERE id = $1;

-- name: CountPendingReviews :one
SELECT count(*) FROM reviews WHERE NOT is_approved;

-- Rating histogram for a product page (how many 5s, 4s, ...).
-- name: GetProductRatingBreakdown :many
SELECT rating, count(*) AS total
FROM reviews
WHERE is_approved AND product_id = $1
GROUP BY rating
ORDER BY rating DESC;
