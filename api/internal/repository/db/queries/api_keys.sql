-- name: CreateAPIKey :one
INSERT INTO api_keys (
    id,
    user_id,
    name,
    token_hash,
    prefix,
    created_at,
    last_used_at,
    revoked_at
) VALUES (
    $1,
    $2,
    $3,
    $4,
    $5,
    $6,
    $7,
    $8
)
RETURNING id, user_id, name, token_hash, prefix, created_at, last_used_at, revoked_at;

-- name: ListActiveAPIKeysByUser :many
SELECT id, user_id, name, token_hash, prefix, created_at, last_used_at, revoked_at
FROM api_keys
WHERE user_id = $1
  AND revoked_at IS NULL
ORDER BY created_at DESC;

-- name: GetAPIKeyByTokenHash :one
SELECT id, user_id, name, token_hash, prefix, created_at, last_used_at, revoked_at
FROM api_keys
WHERE token_hash = $1;

-- name: TouchAPIKeyLastUsed :exec
-- Records use at most once per key per minute: a key used many times a minute
-- must not write a row on every request.
UPDATE api_keys
SET last_used_at = $2
WHERE id = $1
  AND (last_used_at IS NULL OR last_used_at <= $2::timestamptz - INTERVAL '1 minute');

-- name: RevokeAPIKey :one
UPDATE api_keys
SET revoked_at = $3
WHERE id = $1
  AND user_id = $2
  AND revoked_at IS NULL
RETURNING id, user_id, name, token_hash, prefix, created_at, last_used_at, revoked_at;

-- name: UpdateAPIKeyName :one
UPDATE api_keys
SET name = $3
WHERE id = $1
  AND user_id = $2
  AND revoked_at IS NULL
RETURNING id, user_id, name, token_hash, prefix, created_at, last_used_at, revoked_at;
