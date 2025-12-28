-- name: CreateUser :one
INSERT INTO users (
    email,
    password_hash,
    name,
    role
) VALUES (
    $1, $2, $3, $4
)
RETURNING id, email, name, role, created_at, updated_at;


-- name: GetUserByID :one
SELECT id, email, name, role, created_at, updated_at
FROM users
WHERE id = $1;


-- name: GetUserByEmail :one
SELECT id, email, password_hash, name, role, created_at, updated_at
FROM users
WHERE email = $1;


-- name: ListUsers :many
SELECT id, email, name, role, created_at, updated_at
FROM users
ORDER BY created_at DESC
LIMIT $1 OFFSET $2;