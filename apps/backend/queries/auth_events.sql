-- name: CreateAuthEvent :exec
INSERT INTO auth_events (user_id, type, ip) VALUES ($1, $2, $3);

-- name: DeleteOldAuthEvents :execrows
DELETE FROM auth_events WHERE created_at < @created_before;
