// Package accounts holds what people do with their own account.
package accounts

import (
	"context"
	"errors"
	"fmt"
	"net/netip"
	"time"

	"authbridge/backend/internal/common/background"
	"authbridge/backend/internal/infrastructure/postgres"
	"authbridge/backend/internal/modules/codes"
	"authbridge/backend/internal/modules/events"
	"authbridge/backend/internal/modules/messages"
	"authbridge/backend/internal/modules/passwords"
	"authbridge/backend/internal/modules/sessions"

	"github.com/google/uuid"
)

var (
	ErrNotFound             = errors.New("email verification not found")
	ErrEmailTaken           = errors.New("email confirmed by another account")
	ErrEmailNotVerified     = errors.New("a password needs a confirmed email")
	ErrEmailAlreadyVerified = errors.New("email is already confirmed")
)

type Account struct {
	ID              uuid.UUID
	FullName        string
	Email           *string
	IsEmailVerified bool
	HasPassword     bool
	Identities      []Identity
}

type Identity struct {
	Provider    string
	Email       *string
	Phone       *string
	ConnectedAt time.Time
}

type Service struct {
	store      *postgres.Store
	hasher     *passwords.Hasher
	codes      codes.Hasher
	sender     *messages.Sender
	background *background.Runner
}

func NewService(store *postgres.Store, hasher *passwords.Hasher, codeHasher codes.Hasher,
	sender *messages.Sender, runner *background.Runner) *Service {
	return &Service{store: store, hasher: hasher, codes: codeHasher, sender: sender, background: runner}
}

func (s *Service) Get(ctx context.Context, userID uuid.UUID) (Account, error) {
	user, err := s.store.GetUserByID(ctx, userID)
	if postgres.IsNotFound(err) {
		return Account{}, sessions.ErrUnauthenticated
	}
	if err != nil {
		return Account{}, fmt.Errorf("find user: %w", err)
	}
	rows, err := s.store.ListIdentities(ctx, userID)
	if err != nil {
		return Account{}, fmt.Errorf("list identities: %w", err)
	}
	account := Account{
		ID:              user.ID,
		FullName:        *user.FullName,
		Email:           user.Email,
		IsEmailVerified: user.EmailVerifiedAt != nil,
		HasPassword:     user.PasswordHash != nil,
	}
	for _, row := range rows {
		account.Identities = append(account.Identities, Identity{Provider: row.Provider, Email: row.Email, Phone: row.Phone, ConnectedAt: row.CreatedAt})
	}
	return account, nil
}

func (s *Service) Rename(ctx context.Context, userID uuid.UUID, fullName string) error {
	updatedCount, err := s.store.UpdateUserName(ctx, postgres.UpdateUserNameParams{ID: userID, FullName: fullName})
	if err != nil {
		return fmt.Errorf("update name: %w", err)
	}
	if updatedCount == 0 {
		return sessions.ErrUnauthenticated
	}
	return nil
}

// SetPassword closes the other sessions: whoever knew the old password must not stay signed in.
func (s *Service) SetPassword(ctx context.Context, session sessions.Session, password string, ip netip.Addr) error {
	if err := session.RequireRecent(); err != nil {
		return err
	}
	account, err := s.Get(ctx, session.UserID)
	if err != nil {
		return err
	}
	if !account.IsEmailVerified {
		return ErrEmailNotVerified
	}
	passwordHash, err := s.hasher.Hash(ctx, password)
	if err != nil {
		return err
	}

	return s.store.InTx(ctx, func(tx *postgres.Tx) error {
		if _, err := lockUser(ctx, tx, session.UserID); err != nil {
			return err
		}
		if err := tx.SetUserPassword(ctx, postgres.SetUserPasswordParams{ID: session.UserID, PasswordHash: passwordHash}); err != nil {
			return fmt.Errorf("save password: %w", err)
		}
		err := tx.DeleteOtherUserSessions(ctx, postgres.DeleteOtherUserSessionsParams{UserID: session.UserID, CurrentID: session.ID})
		if err != nil {
			return fmt.Errorf("delete other sessions: %w", err)
		}
		if err := tx.DeleteUserPasswordResets(ctx, session.UserID); err != nil {
			return fmt.Errorf("delete password resets: %w", err)
		}
		return events.Record(ctx, tx, events.PasswordChanged, &session.UserID, ip)
	})
}

// Delete clears the personal data at once. The row of the user stays without it.
func (s *Service) Delete(ctx context.Context, session sessions.Session, ip netip.Addr) error {
	if err := session.RequireRecent(); err != nil {
		return err
	}
	return s.store.InTx(ctx, func(tx *postgres.Tx) error {
		user, err := lockUser(ctx, tx, session.UserID)
		if err != nil {
			return err
		}
		// An unconfirmed email may belong to somebody else, whose sign-up has to stay.
		if user.EmailVerifiedAt != nil {
			if err := tx.DeleteSignupsByEmail(ctx, *user.Email); err != nil {
				return fmt.Errorf("delete sign-ups: %w", err)
			}
		}
		if _, err := tx.DeleteUserEmailVerifications(ctx, user.ID); err != nil {
			return fmt.Errorf("delete email verifications: %w", err)
		}
		for _, deleteRows := range []func(context.Context, uuid.UUID) error{
			tx.DeleteUserIdentities,
			tx.DeleteUserSessions,
			tx.DeleteUserPasswordResets,
			tx.DeleteUserOauthStates,
			tx.DeleteUserPendingLinks,
			tx.AnonymizeUser,
		} {
			if err := deleteRows(ctx, user.ID); err != nil {
				return fmt.Errorf("delete account data: %w", err)
			}
		}
		return events.Record(ctx, tx, events.UserDeleted, &user.ID, ip)
	})
}

func lockUser(ctx context.Context, tx *postgres.Tx, userID uuid.UUID) (postgres.User, error) {
	user, err := tx.LockUser(ctx, userID)
	if postgres.IsNotFound(err) {
		return postgres.User{}, sessions.ErrUnauthenticated
	}
	if err != nil {
		return postgres.User{}, fmt.Errorf("lock user: %w", err)
	}
	return user, nil
}
