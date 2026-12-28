// Package events records what happens to accounts.
package events

import (
	"context"
	"fmt"
	"log/slog"
	"net/netip"

	"authbridge/backend/internal/infrastructure/postgres"

	"github.com/google/uuid"
)

const (
	UserRegistered         = "user.registered"
	UserDeleted            = "user.deleted"
	SessionCreated         = "session.created"
	SessionFailed          = "session.failed"
	SessionEnded           = "session.ended"
	IdentityLinked         = "identity.linked"
	IdentityUnlinked       = "identity.unlinked"
	PasswordChanged        = "password.changed"
	PasswordResetRequested = "password.reset_requested"
	EmailVerified          = "email.verified"
)

// Record writes the event with the transaction, and to the log once it is committed.
// userID is nil when no account is known. details never carry secrets or emails.
func Record(ctx context.Context, tx *postgres.Tx, event string, userID *uuid.UUID, ip netip.Addr, details ...any) error {
	err := tx.CreateAuthEvent(ctx, postgres.CreateAuthEventParams{UserID: userID, Type: event, Ip: ip})
	if err != nil {
		return fmt.Errorf("record %s: %w", event, err)
	}
	tx.AfterCommit(func() {
		slog.InfoContext(ctx, event, append([]any{"user_id", userID}, details...)...)
	})
	return nil
}
