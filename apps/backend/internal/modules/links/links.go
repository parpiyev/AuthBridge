// Package links connects provider accounts to existing accounts.
package links

import (
	"context"
	"errors"
	"fmt"
	"net/netip"
	"time"

	"authbridge/backend/internal/common/secrets"
	"authbridge/backend/internal/infrastructure/postgres"
	"authbridge/backend/internal/modules/events"

	"github.com/google/uuid"
)

// These errors leave the transaction usable: the caller may still sign the person in.
var (
	ErrExpired        = errors.New("no pending link for this account, or it is too old")
	ErrIdentityInUse  = errors.New("the provider account is linked to another account")
	ErrProviderFilled = errors.New("the account already has another one of this provider")
	ErrPhoneRequired  = errors.New("telegram gave no phone number")
)

const providerTelegram = "telegram"

type ProviderAccount struct {
	Provider       string
	ProviderUserID string
	Email          *string
	Phone          *string
}

// NeedsPhone tells that the account cannot be created or connected: Telegram comes with a phone number.
func (a ProviderAccount) NeedsPhone() bool { return a.Provider == providerTelegram && a.Phone == nil }

// Create links the provider account; linking it again to the same user only updates its phone number.
func Create(ctx context.Context, tx *postgres.Tx, userID uuid.UUID, account ProviderAccount, ip netip.Addr) error {
	isLinked, err := isLinkedTo(ctx, tx, userID, account)
	if isLinked || err != nil {
		return err
	}
	if account.NeedsPhone() {
		return ErrPhoneRequired
	}
	linkedCount, err := tx.LinkIdentity(ctx, postgres.LinkIdentityParams{
		UserID: userID, Provider: account.Provider, ProviderUserID: account.ProviderUserID,
		Email: account.Email, Phone: account.Phone,
	})
	if err != nil {
		return fmt.Errorf("link identity: %w", err)
	}
	if linkedCount == 1 {
		return events.Record(ctx, tx, events.IdentityLinked, &userID, ip, "provider", account.Provider)
	}
	// A parallel request has just linked it, or the user has another one of this provider.
	isLinked, err = isLinkedTo(ctx, tx, userID, account)
	if !isLinked && err == nil {
		return ErrProviderFilled
	}
	return err
}

func isLinkedTo(ctx context.Context, tx *postgres.Tx, userID uuid.UUID, account ProviderAccount) (bool, error) {
	identity, err := tx.GetIdentity(ctx, postgres.GetIdentityParams{
		Provider: account.Provider, ProviderUserID: account.ProviderUserID,
	})
	switch {
	case postgres.IsNotFound(err):
		return false, nil
	case err != nil:
		return false, fmt.Errorf("find identity: %w", err)
	case identity.UserID != userID:
		return false, ErrIdentityInUse
	default:
		return true, UpdatePhone(ctx, tx, identity.ID, account.Phone)
	}
}

// UpdatePhone keeps the stored number when the provider gave none this time.
func UpdatePhone(ctx context.Context, tx *postgres.Tx, identityID uuid.UUID, phone *string) error {
	if phone == nil {
		return nil
	}
	if err := tx.UpdateIdentityPhone(ctx, postgres.UpdateIdentityPhoneParams{ID: identityID, Phone: *phone}); err != nil {
		return fmt.Errorf("update phone: %w", err)
	}
	return nil
}

// CompletePending links the provider account that waits in this browser and returns its provider. Only a
// sign-in started for this purpose calls it: an ordinary one must not link anything silently.
func CompletePending(ctx context.Context, tx *postgres.Tx, userID uuid.UUID, pendingToken string, ip netip.Addr) (string, error) {
	pending, err := tx.TakePendingLink(ctx, secrets.Hash(pendingToken))
	if postgres.IsNotFound(err) {
		return "", ErrExpired
	}
	if err != nil {
		return "", fmt.Errorf("take pending link: %w", err)
	}
	if pending.UserID != userID || time.Now().After(pending.ExpiresAt) {
		return "", ErrExpired
	}
	err = Create(ctx, tx, userID, ProviderAccount{
		Provider: pending.Provider, ProviderUserID: pending.ProviderUserID, Email: &pending.Email,
	}, ip)
	return pending.Provider, err
}

// IsRefusal tells a refusal to link from a failure of the database.
func IsRefusal(err error) bool {
	return errors.Is(err, ErrExpired) || errors.Is(err, ErrIdentityInUse) || errors.Is(err, ErrProviderFilled)
}

// ForgetPending drops the pending link of the browser, if it has one.
func ForgetPending(ctx context.Context, queries *postgres.Queries, pendingToken string) error {
	if pendingToken == "" {
		return nil
	}
	if err := queries.DeletePendingLink(ctx, secrets.Hash(pendingToken)); err != nil {
		return fmt.Errorf("delete pending link: %w", err)
	}
	return nil
}
