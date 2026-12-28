-- name: GetUserByID :one
SELECT * FROM users WHERE id = $1 AND NOT is_deleted;

-- name: LockUser :one
SELECT * FROM users WHERE id = $1 AND NOT is_deleted FOR UPDATE;

-- name: GetUserByVerifiedEmail :one
SELECT * FROM users
WHERE lower(email) = lower(@email::text) AND email_verified_at IS NOT NULL AND NOT is_deleted;

-- name: CreateUser :one
INSERT INTO users (full_name, email, email_verified_at, password_hash)
VALUES (@full_name::text, sqlc.narg(email), sqlc.narg(email_verified_at), sqlc.narg(password_hash))
RETURNING *;

-- name: UpdateUserName :execrows
UPDATE users SET full_name = @full_name::text, updated_at = now() WHERE id = @id AND NOT is_deleted;

-- name: SetUserPassword :exec
UPDATE users SET password_hash = @password_hash::text, updated_at = now() WHERE id = @id AND NOT is_deleted;

-- name: ConfirmUserEmail :execrows
UPDATE users SET email = @email::text, email_verified_at = now(), updated_at = now()
WHERE id = @id AND email_verified_at IS NULL AND NOT is_deleted;

-- name: AnonymizeUser :exec
UPDATE users
SET full_name = NULL, email = NULL, email_verified_at = NULL, password_hash = NULL, is_deleted = true, updated_at = now()
WHERE id = $1;
