// Package resets lets people set a new password by a link sent to their confirmed email.
package resets

import (
	"context"
	"errors"
	"fmt"
	"net/netip"
	"time"

	"authbridge/backend/internal/common/background"
	"authbridge/backend/internal/common/secrets"
	"authbridge/backend/internal/infrastructure/postgres"
	"authbridge/backend/internal/modules/events"
	"authbridge/backend/internal/modules/limits"
	"authbridge/backend/internal/modules/messages"
	"authbridge/backend/internal/modules/passwords"
	"authbridge/backend/internal/modules/sessions"
)

const tokenLifetime = 30 * time.Minute

var ErrInvalidToken = errors.New("reset token is unknown, used or expired")

type Service struct {
	store      *postgres.Store
	hasher     *passwords.Hasher
	sender     *messages.Sender
	background *background.Runner
}

func NewService(store *postgres.Store, hasher *passwords.Hasher, sender *messages.Sender, runner *background.Runner) *Service {
	return &Service{store: store, hasher: hasher, sender: sender, background: runner}
}

// Request looks for the account only after the answer is sent, so that its time says nothing.
func (s *Service) Request(ctx context.Context, email string, language messages.Language, ip netip.Addr) error {
	err := s.store.InTx(ctx, func(tx *postgres.Tx) error {
		_, err := limits.Take(ctx, tx,
			append(limits.PasswordResetByIP.ForIP(ip), limits.PasswordResetByEmail.For(limits.EmailKey(email)))...)
		return err
	})
	if err != nil {
		return err
	}
	s.background.Submit(ctx, "send password reset email", func(ctx context.Context) error {
		return s.sendLink(ctx, email, language, ip)
	})
	return nil
}

func (s *Service) sendLink(ctx context.Context, email string, language messages.Language, ip netip.Addr) error {
	user, err := s.store.GetUserByVerifiedEmail(ctx, email)
	if postgres.IsNotFound(err) {
		return nil
	}
	if err != nil {
		return fmt.Errorf("find user: %w", err)
	}

	token := secrets.NewToken()
	err = s.store.InTx(ctx, func(tx *postgres.Tx) error {
		if _, err := tx.LockUser(ctx, user.ID); err != nil {
			return fmt.Errorf("lock user: %w", err)
		}
		if err := tx.DeleteUserPasswordResets(ctx, user.ID); err != nil {
			return fmt.Errorf("delete older reset: %w", err)
		}
		err := tx.CreatePasswordReset(ctx, postgres.CreatePasswordResetParams{
			UserID: user.ID, TokenHash: secrets.Hash(token), ExpiresAt: time.Now().Add(tokenLifetime),
		})
		if err != nil {
			return fmt.Errorf("create reset: %w", err)
		}
		return events.Record(ctx, tx, events.PasswordResetRequested, &user.ID, ip)
	})
	if err != nil {
		return err
	}
	return s.sender.SendPasswordReset(ctx, *user.Email, language, token)
}

// Complete saves the password, closes all sessions of the user and signs in.
func (s *Service) Complete(ctx context.Context, token, password string, browser sessions.Browser) (sessions.Opened, error) {
	var hits []int64
	err := s.store.InTx(ctx, func(tx *postgres.Tx) error {
		var err error
		hits, err = limits.Take(ctx, tx, limits.PasswordResetCompleteByIP.ForIP(browser.IP)...)
		return err
	})
	if err != nil {
		return sessions.Opened{}, err
	}

	// Hashing is expensive, so it is done only for a real token.
	tokenHash := secrets.Hash(token)
	if _, err := s.store.GetPasswordReset(ctx, tokenHash); postgres.IsNotFound(err) {
		return sessions.Opened{}, ErrInvalidToken
	} else if err != nil {
		return sessions.Opened{}, fmt.Errorf("find reset: %w", err)
	}
	passwordHash, err := s.hasher.Hash(ctx, password)
	if errors.Is(err, passwords.ErrBusy) {
		if err := limits.Release(ctx, s.store.Queries, hits); err != nil {
			return sessions.Opened{}, err
		}
	}
	if err != nil {
		return sessions.Opened{}, err
	}

	var opened sessions.Opened
	err = s.store.InTx(ctx, func(tx *postgres.Tx) error {
		// Users are always locked before their other rows, here too.
		reset, err := tx.GetPasswordReset(ctx, tokenHash)
		if postgres.IsNotFound(err) {
			return ErrInvalidToken
		}
		if err != nil {
			return fmt.Errorf("find reset: %w", err)
		}
		if _, err := tx.LockUser(ctx, reset.UserID); postgres.IsNotFound(err) {
			return ErrInvalidToken
		} else if err != nil {
			return fmt.Errorf("lock user: %w", err)
		}
		if _, err := tx.TakePasswordReset(ctx, tokenHash); postgres.IsNotFound(err) {
			return ErrInvalidToken
		} else if err != nil {
			return fmt.Errorf("take reset: %w", err)
		}

		if err := tx.SetUserPassword(ctx, postgres.SetUserPasswordParams{ID: reset.UserID, PasswordHash: passwordHash}); err != nil {
			return fmt.Errorf("save password: %w", err)
		}
		if err := tx.DeleteUserSessions(ctx, reset.UserID); err != nil {
			return fmt.Errorf("delete sessions: %w", err)
		}
		if err := events.Record(ctx, tx, events.PasswordChanged, &reset.UserID, browser.IP); err != nil {
			return err
		}
		opened, err = sessions.Open(ctx, tx, reset.UserID, browser, sessions.MethodPasswordReset)
		return err
	})
	return opened, err
}
