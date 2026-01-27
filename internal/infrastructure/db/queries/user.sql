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


-- name: CreateOAuthUser :one
INSERT INTO users (
    email,
    name,
    role,
    google_id,
    provider,
    is_oauth_user
) VALUES (
    $1, $2, $3, $4, $5, $6
)
RETURNING id, email, name, role, google_id, provider, is_oauth_user, created_at, updated_at;


-- name: GetUserByID :one
SELECT id, email, name, role, google_id, provider, is_oauth_user, created_at, updated_at
FROM users
WHERE id = $1;


-- name: GetUserByEmail :one
SELECT id, email, password_hash, name, role, google_id, provider, is_oauth_user, created_at, updated_at
FROM users
WHERE email = $1;


-- name: GetUserByGoogleId :one
SELECT id, email, name, role, google_id, provider, is_oauth_user, created_at, updated_at
FROM users
WHERE google_id = $1 AND provider = 'google';


-- name: UpdateUserGoogleId :exec
UPDATE users
SET google_id = $2,
    provider = $3,
    is_oauth_user = $4,
    updated_at = now()
WHERE id = $1;


-- name: ListUsers :many
SELECT id, email, name, role, google_id, provider, is_oauth_user, created_at, updated_at
FROM users
ORDER BY created_at DESC
LIMIT $1 OFFSET $2;