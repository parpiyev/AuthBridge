// Package cleanup removes technical rows that are no longer needed.
package cleanup

import (
	"context"
	"log/slog"
	"time"

	"authbridge/backend/internal/infrastructure/postgres"
	"authbridge/backend/internal/modules/limits"
)

const (
	interval           = time.Hour
	authEventRetention = 90 * 24 * time.Hour
	// An expired code can still be replaced by a new one for a while.
	expiredCodeRetention = time.Hour
)

// Run cleans at start and then every hour until ctx ends.
func Run(ctx context.Context, store *postgres.Store) {
	ticker := time.NewTicker(interval)
	defer ticker.Stop()
	for {
		Clean(ctx, store)
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
		}
	}
}

// Clean continues with the next table when one fails: the next run repeats the work.
func Clean(ctx context.Context, store *postgres.Store) {
	now := time.Now()
	before := func(retention time.Duration, remove func(context.Context, time.Time) (int64, error)) func(context.Context) (int64, error) {
		return func(ctx context.Context) (int64, error) { return remove(ctx, now.Add(-retention)) }
	}
	for _, table := range []struct {
		name   string
		remove func(context.Context) (int64, error)
	}{
		{"sessions", store.DeleteExpiredSessions},
		{"password_resets", store.DeleteExpiredPasswordResets},
		{"oauth_states", store.DeleteExpiredOauthStates},
		{"pending_links", store.DeleteExpiredPendingLinks},
		{"signups", before(expiredCodeRetention, store.DeleteExpiredSignups)},
		{"email_verifications", before(expiredCodeRetention, store.DeleteExpiredEmailVerifications)},
		{"rate_limit_hits", before(limits.MaxWindow, store.DeleteOldRateLimitHits)},
		{"auth_events", before(authEventRetention, store.DeleteOldAuthEvents)},
	} {
		removedCount, err := table.remove(ctx)
		if ctx.Err() != nil {
			return
		}
		if err != nil {
			slog.ErrorContext(ctx, "cleanup failed", "table", table.name, "error", err)
			continue
		}
		if removedCount > 0 {
			slog.InfoContext(ctx, "cleanup", "table", table.name, "removed", removedCount)
		}
	}
}
