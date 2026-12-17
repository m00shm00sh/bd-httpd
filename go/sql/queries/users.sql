-- name: CreateUser :one
INSERT INTO users (id, pass, email) VALUES (?, ?, ?) RETURNING *;

-- name: GetUserByEmail :one
SELECT * FROM users WHERE email = ?;

-- name: UpdateUser :one
UPDATE users SET email = ?, pass = ? WHERE id = ? RETURNING *;

-- name: UpgradeUser :one
UPDATE users SET is_chirpy_red = TRUE WHERE id = ? RETURNING *;

-- name: DeleteUsers :exec
DELETE FROM users;

-- name: UserExists :one
SELECT EXISTS(SELECT 1 FROM users WHERE id = ?);
