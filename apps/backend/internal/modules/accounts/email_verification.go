package accounts

import (
	"context"
	"fmt"
	"net/netip"

	"authbridge/backend/internal/infrastructure/postgres"
	"authbridge/backend/internal/modules/codes"
	"authbridge/backend/internal/modules/events"
	"authbridge/backend/internal/modules/limits"
	"authbridge/backend/internal/modules/messages"
	"authbridge/backend/internal/modules/sessions"

	"github.com/google/uuid"
)

// StartEmailVerification gives the same answer whether or not another account owns the email. Only the
// email itself differs.
func (s *Service) StartEmailVerification(ctx context.Context, session sessions.Session, email string,
	language messages.Language, ip netip.Addr) (codes.Challenge, error) {
	if err := session.RequireRecent(); err != nil {
		return codes.Challenge{}, err
	}
	challenge := codes.NewChallenge(uuid.New(), email)
	var code string
	var codeHash []byte
	err := s.store.InTx(ctx, func(tx *postgres.Tx) error {
		user, err := lockUser(ctx, tx, session.UserID)
		if err != nil {
			return err
		}
		if user.EmailVerifiedAt != nil {
			return ErrEmailAlreadyVerified
		}
		_, err = limits.Take(ctx, tx, append(limits.CodeByIP.ForIP(ip),
			limits.EmailVerificationCodePause.For(session.UserID.String()),
			limits.EmailVerificationByUser.For(session.UserID.String()),
			limits.CodeByEmail.For(limits.EmailKey(email)))...)
		if err != nil {
			return err
		}
		if _, err := tx.DeleteUserEmailVerifications(ctx, session.UserID); err != nil {
			return fmt.Errorf("delete older email verification: %w", err)
		}
		code, codeHash, err = s.newCode(ctx, tx, challenge)
		if err != nil {
			return err
		}
		err = tx.CreateEmailVerification(ctx, postgres.CreateEmailVerificationParams{
			ID:         challenge.ID,
			UserID:     session.UserID,
			Email:      email,
			CodeHash:   codeHash,
			CodeSentAt: challenge.SentAt,
			ExpiresAt:  challenge.ExpiresAt,
		})
		if err != nil {
			return fmt.Errorf("save email verification: %w", err)
		}
		return nil
	})
	if err != nil {
		return codes.Challenge{}, err
	}
	s.sendCode(ctx, challenge, language, code, codeHash != nil)
	return challenge, nil
}

func (s *Service) ResendEmailVerificationCode(ctx context.Context, session sessions.Session, id uuid.UUID,
	language messages.Language, ip netip.Addr) (codes.Challenge, error) {
	var challenge codes.Challenge
	var code string
	var codeHash []byte
	err := s.store.InTx(ctx, func(tx *postgres.Tx) error {
		// Everything that changes verifications locks the user first, so two requests never wait for each other.
		if _, err := lockUser(ctx, tx, session.UserID); err != nil {
			return err
		}
		verification, err := tx.GetEmailVerification(ctx, postgres.GetEmailVerificationParams{ID: id, UserID: session.UserID})
		if postgres.IsNotFound(err) {
			return ErrNotFound
		}
		if err != nil {
			return fmt.Errorf("find email verification: %w", err)
		}
		pause := limits.EmailVerificationCodePause.For(session.UserID.String())
		if err := limits.TakeResend(ctx, tx, id, verification.CodeSentAt, pause, verification.Email, ip); err != nil {
			return err
		}
		challenge = codes.NewChallenge(id, verification.Email)
		code, codeHash, err = s.newCode(ctx, tx, challenge)
		if err != nil {
			return err
		}
		err = tx.ReplaceEmailVerificationCode(ctx, postgres.ReplaceEmailVerificationCodeParams{
			ID: id, CodeHash: codeHash, CodeSentAt: challenge.SentAt, ExpiresAt: challenge.ExpiresAt,
		})
		if err != nil {
			return fmt.Errorf("replace email verification code: %w", err)
		}
		return nil
	})
	if err != nil {
		return codes.Challenge{}, err
	}
	s.sendCode(ctx, challenge, language, code, codeHash != nil)
	return challenge, nil
}

func (s *Service) ConfirmEmail(ctx context.Context, session sessions.Session, id uuid.UUID, code string, ip netip.Addr) error {
	verification, err := s.store.CountEmailVerificationAttempt(ctx, postgres.CountEmailVerificationAttemptParams{
		ID: id, UserID: session.UserID, MaxAttempts: codes.MaxAttempts,
	})
	if postgres.IsNotFound(err) {
		_, err := s.store.GetEmailVerification(ctx, postgres.GetEmailVerificationParams{ID: id, UserID: session.UserID})
		if postgres.IsNotFound(err) {
			return ErrNotFound
		}
		if err != nil {
			return fmt.Errorf("find email verification: %w", err)
		}
		return codes.ErrExpired
	}
	if err != nil {
		return fmt.Errorf("count email verification attempt: %w", err)
	}
	if err := s.codes.Check(id, code, verification.CodeHash, verification.Attempts); err != nil {
		return err
	}

	return s.store.InTx(ctx, func(tx *postgres.Tx) error {
		if _, err := lockUser(ctx, tx, session.UserID); err != nil {
			return err
		}
		// Of two parallel requests with the right code only one finds the row.
		deletedCount, err := tx.DeleteUserEmailVerifications(ctx, session.UserID)
		if err != nil {
			return fmt.Errorf("delete email verification: %w", err)
		}
		if deletedCount == 0 {
			return ErrNotFound
		}
		_, err = tx.ConfirmUserEmail(ctx, postgres.ConfirmUserEmailParams{ID: session.UserID, Email: verification.Email})
		if postgres.IsUniqueViolation(err) {
			return ErrEmailTaken
		}
		if err != nil {
			return fmt.Errorf("confirm email: %w", err)
		}
		return events.Record(ctx, tx, events.EmailVerified, &session.UserID, ip)
	})
}

// newCode returns no hash when another account owns the email: then no code fits the verification.
func (s *Service) newCode(ctx context.Context, tx *postgres.Tx, challenge codes.Challenge) (code string, codeHash []byte, err error) {
	code, err = codes.New()
	if err != nil {
		return "", nil, err
	}
	codeHash = s.codes.Hash(challenge.ID, code)
	_, err = tx.GetUserByVerifiedEmail(ctx, challenge.Email)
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
	s.background.Submit(ctx, "send email verification", func(ctx context.Context) error {
		if isEmailFree {
			return s.sender.SendEmailVerificationCode(ctx, challenge.Email, language, code)
		}
		return s.sender.SendEmailBelongsToAccount(ctx, challenge.Email, language)
	})
}
