-- name: CreateUser :one
INSERT INTO users (email, hashed_password, role, first_name, last_name, locale)
VALUES ($1, $2, $3, $4, $5, $6)
RETURNING *;

-- name: GetUserByID :one
SELECT * FROM users WHERE id = $1;

-- name: GetUserByEmail :one
SELECT * FROM users WHERE email = $1;

-- name: UpdateUserProfile :one
UPDATE users
SET first_name = $2,
    last_name  = $3,
    updated_at = now()
WHERE id = $1 AND deleted_at IS NULL AND is_active
RETURNING *;

-- name: UpdateUserLocale :execrows
UPDATE users
SET locale     = $2,
    updated_at = now()
WHERE id = $1 AND deleted_at IS NULL AND is_active;

-- name: UpdateUserPassword :exec
UPDATE users
SET hashed_password = $2,
    updated_at      = now()
WHERE id = $1 AND deleted_at IS NULL;

-- name: IsUserActive :one
SELECT EXISTS (SELECT 1 FROM users WHERE id = $1 AND deleted_at IS NULL AND is_active);

-- name: GetUsersByIDs :many
SELECT * FROM users WHERE id = ANY(sqlc.arg(user_ids)::bigint[]);

-- name: LockUserForDeletion :one
SELECT * FROM users WHERE id = $1 FOR NO KEY UPDATE;

-- name: ShareActiveUser :one
SELECT id FROM users WHERE id = $1 AND deleted_at IS NULL AND is_active FOR SHARE;

-- name: AnonymizeUser :exec
UPDATE users SET
    email = 'deleted-' || id || '@deleted.invalid',
    first_name = '', last_name = '', hashed_password = '!',
    is_active = FALSE,
    deleted_at = now(), updated_at = now()
WHERE id = $1 AND deleted_at IS NULL;
