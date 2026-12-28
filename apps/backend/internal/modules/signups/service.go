// Package signups creates accounts by email and password. An account appears only after the email is
// confirmed with a code.
package signups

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
	"authbridge/backend/internal/modules/limits"
	"authbridge/backend/internal/modules/messages"
	"authbridge/backend/internal/modules/passwords"
	"authbridge/backend/internal/modules/sessions"

	"github.com/google/uuid"
)

var (
	ErrNotFound   = errors.New("sign-up not found")
	ErrEmailTaken = errors.New("email confirmed by another account")
)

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

type NewSignup struct {
	FullName string
	Email    string
	Password string
	Language messages.Language
	IP       netip.Addr
}

// Create does the same work and gives the same answer whether or not the email has an account. Only
// the email itself differs.
func (s *Service) Create(ctx context.Context, signup NewSignup) (codes.Challenge, error) {
	var hits []int64
	err := s.store.InTx(ctx, func(tx *postgres.Tx) error {
		checks := append(limits.SignupByIP.ForIP(signup.IP), limits.CodeByIP.ForIP(signup.IP)...)
		var err error
		hits, err = limits.Take(ctx, tx, append(checks,
			codePause(signup.Email, signup.IP), limits.CodeByEmail.For(limits.EmailKey(signup.Email)))...)
		return err
	})
	if err != nil {
		return codes.Challenge{}, err
	}
	passwordHash, err := s.hasher.Hash(ctx, signup.Password)
	if errors.Is(err, passwords.ErrBusy) {
		if err := limits.Release(ctx, s.store.Queries, hits); err != nil {
			return codes.Challenge{}, err
		}
	}
	if err != nil {
		return codes.Challenge{}, err
	}

	challenge := codes.NewChallenge(uuid.New(), signup.Email)
	code, codeHash, err := s.newCode(ctx, s.store.Queries, challenge)
	if err != nil {
		return codes.Challenge{}, err
	}
	err = s.store.CreateSignup(ctx, postgres.CreateSignupParams{
		ID:           challenge.ID,
		Email:        signup.Email,
		FullName:     signup.FullName,
		PasswordHash: passwordHash,
		CodeHash:     codeHash,
		CodeSentAt:   challenge.SentAt,
		ExpiresAt:    challenge.ExpiresAt,
	})
	if err != nil {
		return codes.Challenge{}, fmt.Errorf("save sign-up: %w", err)
	}
	s.sendCode(ctx, challenge, signup.Language, code, codeHash != nil)
	return challenge, nil
}

func (s *Service) ResendCode(ctx context.Context, id uuid.UUID, language messages.Language, ip netip.Addr) (codes.Challenge, error) {
	var challenge codes.Challenge
	var code string
	var isEmailFree bool
	err := s.store.InTx(ctx, func(tx *postgres.Tx) error {
		signup, err := tx.LockSignup(ctx, id)
		if postgres.IsNotFound(err) {
			return ErrNotFound
		}
		if err != nil {
			return fmt.Errorf("lock sign-up: %w", err)
		}
		if err := limits.TakeResend(ctx, tx, id, signup.CodeSentAt, codePause(signup.Email, ip), signup.Email, ip); err != nil {
			return err
		}

		challenge = codes.NewChallenge(id, signup.Email)
		var codeHash []byte
		code, codeHash, err = s.newCode(ctx, tx.Queries, challenge)
		if err != nil {
			return err
		}
		isEmailFree = codeHash != nil
		err = tx.ReplaceSignupCode(ctx, postgres.ReplaceSignupCodeParams{
			ID: id, CodeHash: codeHash, CodeSentAt: challenge.SentAt, ExpiresAt: challenge.ExpiresAt,
		})
		if err != nil {
			return fmt.Errorf("replace sign-up code: %w", err)
		}
		return nil
	})
	if err != nil {
		return codes.Challenge{}, err
	}
	s.sendCode(ctx, challenge, language, code, isEmailFree)
	return challenge, nil
}

// Verify creates the account and signs in when the code fits.
func (s *Service) Verify(ctx context.Context, id uuid.UUID, code string, browser sessions.Browser) (sessions.Opened, error) {
	err := s.store.InTx(ctx, func(tx *postgres.Tx) error {
		_, err := limits.Take(ctx, tx, limits.SignupVerifyByIP.ForIP(browser.IP)...)
		return err
	})
	if err != nil {
		return sessions.Opened{}, err
	}

	signup, err := s.store.CountSignupAttempt(ctx, postgres.CountSignupAttemptParams{ID: id, MaxAttempts: codes.MaxAttempts})
	if postgres.IsNotFound(err) {
		if _, err := s.store.GetSignup(ctx, id); postgres.IsNotFound(err) {
			return sessions.Opened{}, ErrNotFound
		} else if err != nil {
			return sessions.Opened{}, fmt.Errorf("find sign-up: %w", err)
		}
		return sessions.Opened{}, codes.ErrExpired
	}
	if err != nil {
		return sessions.Opened{}, fmt.Errorf("count sign-up attempt: %w", err)
	}
	if err := s.codes.Check(id, code, signup.CodeHash, signup.Attempts); err != nil {
		return sessions.Opened{}, err
	}

	var opened sessions.Opened
	err = s.store.InTx(ctx, func(tx *postgres.Tx) error {
		// Of two parallel requests with the right code only one finds the row.
		deletedCount, err := tx.DeleteSignup(ctx, id)
		if err != nil {
			return fmt.Errorf("delete sign-up: %w", err)
		}
		if deletedCount == 0 {
			return ErrNotFound
		}
		now := time.Now()
		user, err := tx.CreateUser(ctx, postgres.CreateUserParams{
			FullName:        signup.FullName,
			Email:           &signup.Email,
			EmailVerifiedAt: &now,
			PasswordHash:    &signup.PasswordHash,
		})
		if postgres.IsUniqueViolation(err) {
			return ErrEmailTaken
		}
		if err != nil {
			return fmt.Errorf("create user: %w", err)
		}
		if err := events.Record(ctx, tx, events.UserRegistered, &user.ID, browser.IP, "method", sessions.MethodSignup); err != nil {
			return err
		}
		opened, err = sessions.Open(ctx, tx, user.ID, browser, sessions.MethodSignup)
		return err
	})
	return opened, err
}

// codePause holds for one person at one address: a stranger cannot keep the owner of the email waiting.
func codePause(email string, ip netip.Addr) limits.Check {
	return limits.SignupCodePause.For(limits.EmailKey(email), limits.IPKey(ip))
}

// newCode returns no hash when the email already has an account: then no code fits the sign-up.
func (s *Service) newCode(ctx context.Context, queries *postgres.Queries, challenge codes.Challenge) (code string, codeHash []byte, err error) {
	code, err = codes.New()
	if err != nil {
		return "", nil, err
	}
	codeHash = s.codes.Hash(challenge.ID, code)
	_, err = queries.GetUserByVerifiedEmail(ctx, challenge.Email)
	switch {
	case postgres.IsNotFound(err):
		return code, codeHash, nil
	case err != nil:
		return "", nil, fmt.Errorf("find user: %w", err)
	default:
		return "", nil, nil
	}
}

func (s *Service) sendCode(ctx context.Context, challenge codes.Challenge, language messages.Language, code string, isEmailFree bool) {
	s.background.Submit(ctx, "send sign-up email", func(ctx context.Context) error {
		if isEmailFree {
			return s.sender.SendSignupCode(ctx, challenge.Email, language, code)
		}
		return s.sender.SendAccountExists(ctx, challenge.Email, language)
	})
}
