-- name: CreateSignup :exec
INSERT INTO signups (id, email, full_name, password_hash, code_hash, code_sent_at, expires_at)
VALUES ($1, $2, $3, $4, $5, $6, $7);

-- name: GetSignup :one
SELECT * FROM signups WHERE id = $1;

-- name: LockSignup :one
SELECT * FROM signups WHERE id = $1 FOR UPDATE;

-- name: ReplaceSignupCode :exec
UPDATE signups SET code_hash = $2, attempts = 0, code_sent_at = $3, expires_at = $4 WHERE id = $1;

-- name: CountSignupAttempt :one
-- Counts the attempt before the code is compared, so that parallel guesses cannot pass the limit.
UPDATE signups SET attempts = attempts + 1
WHERE id = @id AND attempts < @max_attempts AND expires_at > now()
RETURNING *;

-- name: DeleteSignup :execrows
DELETE FROM signups WHERE id = $1;

-- name: DeleteSignupsByEmail :exec
DELETE FROM signups WHERE lower(email) = lower(@email::text);

-- name: DeleteExpiredSignups :execrows
DELETE FROM signups WHERE expires_at < @expired_before;
