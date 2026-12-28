// Package sessions signs people in and out.
package sessions

import (
	"context"
	"errors"
	"fmt"
	"time"

	"authbridge/backend/internal/common/secrets"
	"authbridge/backend/internal/infrastructure/postgres"
	"authbridge/backend/internal/modules/events"
	"authbridge/backend/internal/modules/limits"
	"authbridge/backend/internal/modules/links"
	"authbridge/backend/internal/modules/passwords"

	"github.com/google/uuid"
)

type Service struct {
	store  *postgres.Store
	hasher *passwords.Hasher
}

func NewService(store *postgres.Store, hasher *passwords.Hasher) *Service {
	return &Service{store: store, hasher: hasher}
}

// AuthenticateAs also checks that the page of the person shows the account that is signed in: another
// tab may have changed it.
func (s *Service) AuthenticateAs(ctx context.Context, token string, accountID uuid.UUID) (Session, error) {
	session, err := s.Authenticate(ctx, token)
	if err != nil {
		return Session{}, err
	}
	if session.UserID != accountID {
		return Session{}, ErrAccountChanged
	}
	return session, nil
}

func (s *Service) Authenticate(ctx context.Context, token string) (Session, error) {
	if token == "" {
		return Session{}, ErrUnauthenticated
	}
	row, err := s.store.GetSession(ctx, secrets.Hash(token))
	if postgres.IsNotFound(err) {
		return Session{}, ErrUnauthenticated
	}
	if err != nil {
		return Session{}, fmt.Errorf("find session: %w", err)
	}
	return Session{ID: row.ID, UserID: row.UserID, AuthenticatedAt: row.AuthenticatedAt}, nil
}

type Credentials struct {
	Email    string
	Password string
	// CompletesPendingLink is set when the person signs in to link the provider account that waits.
	CompletesPendingLink bool
}

// SignIn does the same work for a wrong password, an unknown email and an account without a password.
func (s *Service) SignIn(ctx context.Context, credentials Credentials, browser Browser) (Opened, error) {
	// The attempt is counted before the password is checked and given back when it fits: parallel
	// guesses cannot pass the limit.
	var hits []int64
	err := s.store.InTx(ctx, func(tx *postgres.Tx) error {
		var err error
		hits, err = limits.Take(ctx, tx, append(limits.SignInByIP.ForIP(browser.IP),
			limits.SignInByEmailAndIP.ForIP(browser.IP, limits.EmailKey(credentials.Email))...)...)
		return err
	})
	if err != nil {
		return Opened{}, err
	}

	var userID *uuid.UUID
	var passwordHash *string
	user, err := s.store.GetUserByVerifiedEmail(ctx, credentials.Email)
	switch {
	case err == nil:
		userID, passwordHash = &user.ID, user.PasswordHash
	case !postgres.IsNotFound(err):
		return Opened{}, fmt.Errorf("find user: %w", err)
	}
	isMatch, err := s.hasher.Matches(ctx, credentials.Password, passwordHash)
	if errors.Is(err, passwords.ErrBusy) {
		if err := limits.Release(ctx, s.store.Queries, hits); err != nil {
			return Opened{}, err
		}
	}
	if err != nil {
		return Opened{}, fmt.Errorf("check password: %w", err)
	}
	if !isMatch {
		return Opened{}, s.recordFailure(ctx, userID, browser)
	}

	var opened Opened
	err = s.store.InTx(ctx, func(tx *postgres.Tx) error {
		// The password may have been changed or the account deleted while the hash was computed.
		current, err := tx.LockUser(ctx, user.ID)
		if postgres.IsNotFound(err) || err == nil && (current.PasswordHash == nil || *current.PasswordHash != *passwordHash) {
			return ErrInvalidCredentials
		}
		if err != nil {
			return fmt.Errorf("lock user: %w", err)
		}
		if err := limits.Release(ctx, tx.Queries, hits); err != nil {
			return err
		}
		if credentials.CompletesPendingLink {
			// Without a link the person is still signed in, and sees that the provider is not connected.
			_, err := links.CompletePending(ctx, tx, user.ID, browser.PendingLinkToken, browser.IP)
			if err != nil && !links.IsRefusal(err) {
				return err
			}
		}
		opened, err = Open(ctx, tx, user.ID, browser, MethodPassword)
		return err
	})
	if errors.Is(err, ErrInvalidCredentials) {
		return Opened{}, s.recordFailure(ctx, userID, browser)
	}
	return opened, err
}

func (s *Service) recordFailure(ctx context.Context, userID *uuid.UUID, browser Browser) error {
	err := s.store.InTx(ctx, func(tx *postgres.Tx) error {
		return events.Record(ctx, tx, events.SessionFailed, userID, browser.IP)
	})
	if err != nil {
		return err
	}
	return ErrInvalidCredentials
}

// SignOut succeeds without a session too.
func (s *Service) SignOut(ctx context.Context, browser Browser) error {
	if browser.SessionToken == "" {
		return nil
	}
	return s.store.InTx(ctx, func(tx *postgres.Tx) error {
		userID, err := tx.DeleteSession(ctx, secrets.Hash(browser.SessionToken))
		if postgres.IsNotFound(err) {
			return nil
		}
		if err != nil {
			return fmt.Errorf("delete session: %w", err)
		}
		return events.Record(ctx, tx, events.SessionEnded, &userID, browser.IP)
	})
}

// Open starts a new session for a user who has just proved who they are, ends the one the browser had
// and forgets its pending link. The caller holds the lock on the user or has created it in tx.
func Open(ctx context.Context, tx *postgres.Tx, userID uuid.UUID, browser Browser, method string) (Opened, error) {
	if browser.SessionToken != "" {
		if _, err := tx.DeleteSession(ctx, secrets.Hash(browser.SessionToken)); err != nil && !postgres.IsNotFound(err) {
			return Opened{}, fmt.Errorf("delete previous session: %w", err)
		}
	}

	token := secrets.NewToken()
	now := time.Now().Truncate(time.Microsecond) // As precise as the database.
	sessionID, err := tx.CreateSession(ctx, postgres.CreateSessionParams{
		UserID:          userID,
		TokenHash:       secrets.Hash(token),
		UserAgent:       browser.UserAgent,
		Ip:              browser.IP,
		AuthenticatedAt: now,
		ExpiresAt:       now.Add(Lifetime),
	})
	if err != nil {
		return Opened{}, fmt.Errorf("create session: %w", err)
	}
	if err := events.Record(ctx, tx, events.SessionCreated, &userID, browser.IP, "method", method); err != nil {
		return Opened{}, err
	}
	if err := links.ForgetPending(ctx, tx.Queries, browser.PendingLinkToken); err != nil {
		return Opened{}, err
	}
	return Opened{Session: Session{ID: sessionID, UserID: userID, AuthenticatedAt: now}, Token: token}, nil
}
