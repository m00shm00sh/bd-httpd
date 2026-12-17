-- name: CreateRefresh :exec
INSERT INTO refresh_tokens (token, user_id, expires_at) VALUES (?, ?, ?);

-- name: GetUserByRefresh :one
SELECT user_id FROM refresh_tokens WHERE token = ? AND expires_at > ? AND revoked_at IS NULL;

-- name: RevokeToken :exec
UPDATE refresh_tokens SET revoked_at = ? WHERE token = ?;
