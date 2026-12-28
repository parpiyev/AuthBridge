// Package codes holds the rules of the six-digit codes sent by email.
package codes

import (
	"crypto/hmac"
	"crypto/rand"
	"crypto/sha256"
	"errors"
	"fmt"
	"math/big"
	"time"

	"github.com/google/uuid"
)

const (
	Lifetime    = 10 * time.Minute
	ResendAfter = time.Minute
	MaxAttempts = 5

	codeCount = 1_000_000
)

var (
	ErrInvalid = errors.New("wrong code")
	ErrExpired = errors.New("code expired or tried too many times")
	ErrTooMany = errors.New("no codes left, start again")
)

// Challenge is a code sent to an email.
type Challenge struct {
	ID        uuid.UUID
	Email     string
	SentAt    time.Time
	ExpiresAt time.Time
}

func NewChallenge(id uuid.UUID, email string) Challenge {
	now := time.Now()
	return Challenge{ID: id, Email: email, SentAt: now, ExpiresAt: now.Add(Lifetime)}
}

func (c Challenge) ResendAt() time.Time { return c.SentAt.Add(ResendAfter) }

func New() (string, error) {
	number, err := rand.Int(rand.Reader, big.NewInt(codeCount))
	if err != nil {
		return "", fmt.Errorf("generate code: %w", err)
	}
	return fmt.Sprintf("%06d", number), nil
}

// Hasher hashes codes with a server key: a plain hash of six digits is guessed at once.
type Hasher struct{ key []byte }

func NewHasher(key []byte) Hasher { return Hasher{key} }

// Hash binds the code to its row, so that it fits no other one.
func (h Hasher) Hash(id uuid.UUID, code string) []byte {
	mac := hmac.New(sha256.New, h.key)
	mac.Write(id[:])
	mac.Write([]byte(code))
	return mac.Sum(nil)
}

// Check compares a code after its attempt was counted. codeHash is nil when no code fits.
func (h Hasher) Check(id uuid.UUID, code string, codeHash []byte, attempts int32) error {
	if hmac.Equal(h.Hash(id, code), codeHash) {
		return nil
	}
	if attempts >= MaxAttempts {
		return ErrExpired
	}
	return ErrInvalid
}
