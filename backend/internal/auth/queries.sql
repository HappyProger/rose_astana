-- name: CreateUser :one
INSERT INTO users (email, password_hash, role, full_name, phone)
VALUES ($1, $2, $3, $4, $5)
RETURNING *;

-- name: GetUserByEmail :one
SELECT * FROM users WHERE email = $1;

-- name: GetUserByID :one
SELECT * FROM users WHERE id = $1;

-- name: UpdateUserProfile :one
UPDATE users
SET full_name = $2,
    phone     = $3
WHERE id = $1
RETURNING *;

-- name: UpdateUserPassword :exec
UPDATE users SET password_hash = $2 WHERE id = $1;

-- name: CountAdmins :one
SELECT count(*) FROM users WHERE role = 'admin' AND is_active;

-- name: CreateRefreshToken :one
INSERT INTO refresh_tokens (user_id, token_hash, user_agent, ip_address, expires_at)
VALUES ($1, $2, $3, $4, $5)
RETURNING *;

-- Returns the token together with its owner so refresh needs a single
-- round trip, and filters out anything already revoked or expired.
-- name: GetActiveRefreshToken :one
SELECT sqlc.embed(rt), sqlc.embed(u)
FROM refresh_tokens rt
JOIN users u ON u.id = rt.user_id
WHERE rt.token_hash = $1
  AND rt.revoked_at IS NULL
  AND rt.expires_at > now()
  AND u.is_active;

-- name: RevokeRefreshToken :execrows
UPDATE refresh_tokens
SET revoked_at = now()
WHERE token_hash = $1 AND revoked_at IS NULL;

-- Used on password change and on sign-out-everywhere.
-- name: RevokeAllUserRefreshTokens :execrows
UPDATE refresh_tokens
SET revoked_at = now()
WHERE user_id = $1 AND revoked_at IS NULL;

-- name: DeleteStaleRefreshTokens :execrows
DELETE FROM refresh_tokens
WHERE expires_at < now()
   OR (revoked_at IS NOT NULL AND revoked_at < now() - interval '30 days');
