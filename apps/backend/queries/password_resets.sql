-- name: CreatePasswordReset :exec
INSERT INTO password_resets (user_id, token_hash, expires_at) VALUES ($1, $2, $3);

-- name: GetPasswordReset :one
SELECT * FROM password_resets WHERE token_hash = $1 AND expires_at > now();

-- name: TakePasswordReset :one
DELETE FROM password_resets WHERE token_hash = $1 AND expires_at > now() RETURNING *;

-- name: DeleteUserPasswordResets :exec
DELETE FROM password_resets WHERE user_id = $1;

-- name: DeleteExpiredPasswordResets :execrows
DELETE FROM password_resets WHERE expires_at < now();
