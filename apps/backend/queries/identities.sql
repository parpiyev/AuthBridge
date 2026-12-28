-- name: GetIdentity :one
SELECT * FROM identities WHERE provider = $1 AND provider_user_id = $2;

-- name: ListIdentities :many
SELECT * FROM identities WHERE user_id = $1 ORDER BY created_at, provider;

-- name: CreateIdentity :exec
INSERT INTO identities (user_id, provider, provider_user_id, email, phone) VALUES ($1, $2, $3, $4, $5);

-- name: LinkIdentity :execrows
-- Adds nothing when the provider account is already linked or the user already has one of this provider.
INSERT INTO identities (user_id, provider, provider_user_id, email, phone) VALUES ($1, $2, $3, $4, $5)
ON CONFLICT DO NOTHING;

-- name: UpdateIdentityPhone :exec
UPDATE identities SET phone = @phone::text WHERE id = $1;

-- name: DeleteIdentity :execrows
DELETE FROM identities WHERE user_id = $1 AND provider = $2;

-- name: DeleteUserIdentities :exec
DELETE FROM identities WHERE user_id = $1;
