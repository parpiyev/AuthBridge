-- name: CreateEmailVerification :exec
INSERT INTO email_verifications (id, user_id, email, code_hash, code_sent_at, expires_at)
VALUES ($1, $2, $3, $4, $5, $6);

-- name: GetEmailVerification :one
SELECT * FROM email_verifications WHERE id = $1 AND user_id = $2;

-- name: ReplaceEmailVerificationCode :exec
UPDATE email_verifications SET code_hash = $2, attempts = 0, code_sent_at = $3, expires_at = $4 WHERE id = $1;

-- name: CountEmailVerificationAttempt :one
-- Counts the attempt before the code is compared, so that parallel guesses cannot pass the limit.
UPDATE email_verifications SET attempts = attempts + 1
WHERE id = @id AND user_id = @user_id AND attempts < @max_attempts AND expires_at > now()
RETURNING *;

-- name: DeleteUserEmailVerifications :execrows
DELETE FROM email_verifications WHERE user_id = $1;

-- name: DeleteExpiredEmailVerifications :execrows
DELETE FROM email_verifications WHERE expires_at < @expired_before;
