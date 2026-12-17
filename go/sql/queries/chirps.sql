-- name: CreateChirp :one
INSERT INTO chirps (id, body, user_id) VALUES (?, ?, ?) RETURNING *;

-- name: GetAllChirps :many
SELECT * FROM chirps;

-- name: GetChirp :one
SELECT * FROM chirps WHERE id = ?;

-- name: GetChirpsForUser :many
SELECT * FROM chirps WHERE user_id = ? ORDER BY created_at;

-- name: DeleteChirp :exec
DELETE FROM chirps WHERE id = ?;
