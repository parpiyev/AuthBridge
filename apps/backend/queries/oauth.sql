-- name: CreateOauthState :exec
INSERT INTO oauth_states (state_hash, provider, code_verifier, nonce, intent, user_id, expires_at)
VALUES ($1, $2, $3, $4, $5, $6, $7);

-- name: TakeOauthState :one
DELETE FROM oauth_states WHERE state_hash = $1 AND provider = $2 RETURNING *;

-- name: DeleteUserOauthStates :exec
DELETE FROM oauth_states WHERE user_id = @user_id::uuid;

-- name: DeleteExpiredOauthStates :execrows
DELETE FROM oauth_states WHERE expires_at < now();

-- name: CreatePendingLink :exec
INSERT INTO pending_links (token_hash, user_id, provider, provider_user_id, email, expires_at)
VALUES ($1, $2, $3, $4, $5, $6);

-- name: GetPendingLink :one
SELECT * FROM pending_links WHERE token_hash = $1 AND expires_at > now();

-- name: TakePendingLink :one
DELETE FROM pending_links WHERE token_hash = $1 RETURNING *;

-- name: DeletePendingLink :exec
DELETE FROM pending_links WHERE token_hash = $1;

-- name: DeleteUserPendingLinks :exec
DELETE FROM pending_links WHERE user_id = $1;

-- name: DeleteExpiredPendingLinks :execrows
DELETE FROM pending_links WHERE expires_at < now();
