// Package passwords hashes passwords and knows the most common ones.
package passwords

import (
	"context"
	"crypto/rand"
	"crypto/subtle"
	_ "embed"
	"encoding/base64"
	"errors"
	"fmt"
	"strings"
	"time"

	"golang.org/x/crypto/argon2"
)

// Argon2id settings. New hashes use them, old ones keep the settings written in the hash.
const (
	argonMemoryKiB = 64 * 1024
	argonTime      = 2
	argonThreads   = 1
	saltLength     = 16
	keyLength      = 32
)

// MaxWait is how long a request waits for its turn to hash.
const MaxWait = 5 * time.Second

// ErrBusy means that too many passwords are being hashed; nothing was checked.
var ErrBusy = errors.New("too many passwords are being checked")

//go:embed common.txt
var commonList string

var common = readCommonList(commonList)

func readCommonList(list string) map[string]bool {
	passwords := make(map[string]bool)
	for line := range strings.Lines(list) {
		passwords[strings.ToLower(strings.TrimSpace(line))] = true
	}
	return passwords
}

func IsCommon(password string) bool { return common[strings.ToLower(password)] }

// Hasher limits how many hashes are computed at once: each one takes 64 MiB of memory.
type Hasher struct {
	slots     chan struct{}
	maxWait   time.Duration
	dummyHash string
}

func NewHasher(parallelCount int, maxWait time.Duration) *Hasher {
	return &Hasher{
		slots:     make(chan struct{}, parallelCount),
		maxWait:   maxWait,
		dummyHash: hash(rand.Text()),
	}
}

func (h *Hasher) Hash(ctx context.Context, password string) (string, error) {
	if err := h.acquire(ctx); err != nil {
		return "", err
	}
	defer h.release()
	return hash(password), nil
}

// Matches does the same amount of work when there is no hash to compare with, so that the time of
// the answer does not tell whether the account exists.
func (h *Hasher) Matches(ctx context.Context, password string, passwordHash *string) (bool, error) {
	if err := h.acquire(ctx); err != nil {
		return false, err
	}
	defer h.release()
	if passwordHash == nil {
		_, err := matches(password, h.dummyHash)
		return false, err
	}
	return matches(password, *passwordHash)
}

func (h *Hasher) acquire(ctx context.Context) error {
	timer := time.NewTimer(h.maxWait)
	defer timer.Stop()
	select {
	case h.slots <- struct{}{}:
		return nil
	case <-timer.C:
		return ErrBusy
	case <-ctx.Done():
		return fmt.Errorf("wait for password hashing: %w", ctx.Err())
	}
}

func (h *Hasher) release() { <-h.slots }

func hash(password string) string {
	salt := make([]byte, saltLength)
	rand.Read(salt)
	key := argon2.IDKey([]byte(password), salt, argonTime, argonMemoryKiB, argonThreads, keyLength)
	return fmt.Sprintf("$argon2id$v=%d$m=%d,t=%d,p=%d$%s$%s", argon2.Version, argonMemoryKiB, argonTime, argonThreads,
		base64.RawStdEncoding.EncodeToString(salt), base64.RawStdEncoding.EncodeToString(key))
}

func matches(password, encodedHash string) (bool, error) {
	fields := strings.Split(encodedHash, "$")
	if len(fields) != 6 || fields[1] != "argon2id" || fields[2] != fmt.Sprintf("v=%d", argon2.Version) {
		return false, errors.New("unknown password hash format")
	}
	var memory, passes uint32
	var threads uint8
	if _, err := fmt.Sscanf(fields[3], "m=%d,t=%d,p=%d", &memory, &passes, &threads); err != nil {
		return false, fmt.Errorf("read password hash settings: %w", err)
	}
	salt, err := base64.RawStdEncoding.DecodeString(fields[4])
	if err != nil {
		return false, fmt.Errorf("read password hash salt: %w", err)
	}
	expected, err := base64.RawStdEncoding.DecodeString(fields[5])
	if err != nil {
		return false, fmt.Errorf("read password hash: %w", err)
	}
	actual := argon2.IDKey([]byte(password), salt, passes, memory, threads, uint32(len(expected)))
	return subtle.ConstantTimeCompare(actual, expected) == 1, nil
}
