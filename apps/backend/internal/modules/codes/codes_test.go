package codes

import (
	"errors"
	"regexp"
	"testing"

	"github.com/google/uuid"
)

func TestNew(t *testing.T) {
	format := regexp.MustCompile(`^[0-9]{6}$`)
	for range 1000 {
		if code, err := New(); err != nil || !format.MatchString(code) {
			t.Fatalf("code %q, %v", code, err)
		}
	}
}

func TestCheck(t *testing.T) {
	hasher := NewHasher([]byte("key"))
	id := uuid.New()
	hash := hasher.Hash(id, "012345")
	for name, test := range map[string]struct {
		hasher   Hasher
		id       uuid.UUID
		code     string
		hash     []byte
		attempts int32
		want     error
	}{
		"right":             {hasher, id, "012345", hash, 1, nil},
		"right at the last": {hasher, id, "012345", hash, MaxAttempts, nil},
		"wrong":             {hasher, id, "012346", hash, 1, ErrInvalid},
		"wrong at the last": {hasher, id, "012346", hash, MaxAttempts, ErrExpired},
		"another row":       {hasher, uuid.New(), "012345", hash, 1, ErrInvalid},
		"another key":       {NewHasher([]byte("other")), id, "012345", hash, 1, ErrInvalid},
		"no code fits":      {hasher, id, "012345", nil, 1, ErrInvalid},
	} {
		if err := test.hasher.Check(test.id, test.code, test.hash, test.attempts); !errors.Is(err, test.want) {
			t.Errorf("%s: %v", name, err)
		}
	}
}
