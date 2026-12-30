-- name: CreateRefreshToken :one
INSERT INTO refresh_tokens (
 user_id, token, family_id, family_started_at, expires_at   
)
VALUES ($1, $2, $3, $4,$5)
RETURNING id, user_id, token,
family_id, family_started_at, expires_at, created_at;

-- name: GetByToken :one
SELECT id, user_id, token, family_id, family_started_at, 
expires_at, revoked_at, created_at
FROM refresh_tokens 
WHERE token = $1
FOR UPDATE;


-- name: RevokeFamily :exec
UPDATE refresh_tokens
SET revoked_at = CURRENT_TIMESTAMP
WHERE family_id = $1 AND revoked_at IS NULL;


-- name: RevokeAllForUser :exec
UPDATE refresh_tokens
SET revoked_at = CURRENT_TIMESTAMP
WHERE user_id = $1 AND revoked_at IS NULL;

-- name: Revoke :execrows
UPDATE refresh_tokens
SET revoked_at = CURRENT_TIMESTAMP
WHERE id = $1 AND revoked_at IS NULL;