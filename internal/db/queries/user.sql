-- name: GetUser :one
SELECT * FROM users WHERE user_id = $1;

-- name: CreateUser :one
INSERT INTO users(name, email) VALUES ($1, $2) RETURNING *;

-- name: UpdateUser :one
UPDATE users SET name = $1, email = $2 WHERE user_id = $3 RETURNING *;

-- name: DeleteUser :one
DELETE FROM users WHERE user_id = $1 RETURNING user_id;