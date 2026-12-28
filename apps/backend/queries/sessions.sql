-- name: CreateSession :one
INSERT INTO sessions (user_id, token_hash, user_agent, ip, authenticated_at, expires_at)
VALUES ($1, $2, $3, $4, $5, $6)
RETURNING id;

-- name: GetSession :one
SELECT sessions.* FROM sessions
JOIN users ON users.id = sessions.user_id AND NOT users.is_deleted
WHERE sessions.token_hash = $1 AND sessions.expires_at > now();

-- name: DeleteSession :one
DELETE FROM sessions WHERE token_hash = $1 RETURNING user_id;

-- name: DeleteUserSessions :exec
DELETE FROM sessions WHERE user_id = $1;

-- name: DeleteOtherUserSessions :exec
DELETE FROM sessions WHERE user_id = $1 AND id <> @current_id;

-- name: DeleteExpiredSessions :execrows
DELETE FROM sessions WHERE expires_at < now();
