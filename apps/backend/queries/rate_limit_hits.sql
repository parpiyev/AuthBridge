-- name: LockRateLimit :exec
SELECT pg_advisory_xact_lock(@lock_key::bigint);

-- name: CountRateLimitHits :one
SELECT count(*) AS hits, coalesce(min(created_at), now())::timestamptz AS oldest_at
FROM rate_limit_hits
WHERE action = $1 AND key_hash = $2 AND created_at > @since;

-- name: GetLastRateLimitHit :one
SELECT created_at FROM rate_limit_hits WHERE action = $1 AND key_hash = $2 ORDER BY created_at DESC LIMIT 1;

-- name: CreateRateLimitHit :one
INSERT INTO rate_limit_hits (action, key_hash, created_at) VALUES ($1, $2, $3) RETURNING id;

-- name: DeleteRateLimitHits :exec
DELETE FROM rate_limit_hits WHERE id = ANY(@ids::bigint[]);

-- name: DeleteOldRateLimitHits :execrows
DELETE FROM rate_limit_hits WHERE created_at < @created_before;
