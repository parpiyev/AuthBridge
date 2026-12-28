package passwords

import (
	"errors"
	"strings"
	"testing"
	"testing/synctest"
	"time"
	"unicode/utf8"
)

func TestHasher(t *testing.T) {
	hasher := NewHasher(2, MaxWait)
	first, err := hasher.Hash(t.Context(), " parol so'z ")
	if err != nil {
		t.Fatal(err)
	}
	second, err := hasher.Hash(t.Context(), " parol so'z ")
	if err != nil || first == second || !strings.HasPrefix(first, "$argon2id$v=19$m=65536,t=2,p=1$") {
		t.Errorf("hashes %s and %s, %v", first, second, err)
	}
	for password, want := range map[string]bool{" parol so'z ": true, "parol so'z": false, "": false} {
		if got, err := hasher.Matches(t.Context(), password, &first); err != nil || got != want {
			t.Errorf("%q: %v, %v", password, got, err)
		}
	}
	if got, err := hasher.Matches(t.Context(), "anything", nil); err != nil || got {
		t.Errorf("without a hash: %v, %v", got, err)
	}
	for _, broken := range []string{"", "$argon2i$v=19$m=1,t=1,p=1$AA$AA", "$argon2id$v=19$m=x$AA$AA"} {
		if _, err := hasher.Matches(t.Context(), "x", &broken); err == nil {
			t.Errorf("accepted the hash %q", broken)
		}
	}
}

func TestHasherIsBusy(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		hasher := NewHasher(1, MaxWait)
		if err := hasher.acquire(t.Context()); err != nil {
			t.Fatal(err)
		}
		startedAt := time.Now()
		passwordHash := "$argon2id$v=19$m=8,t=1,p=1$AAAA$AAAA"
		for name, attempt := range map[string]func() error{
			"hash":          func() error { _, err := hasher.Hash(t.Context(), "x"); return err },
			"known email":   func() error { _, err := hasher.Matches(t.Context(), "x", &passwordHash); return err },
			"unknown email": func() error { _, err := hasher.Matches(t.Context(), "x", nil); return err },
		} {
			if err := attempt(); !errors.Is(err, ErrBusy) {
				t.Errorf("%s: %v", name, err)
			}
		}
		if waited := time.Since(startedAt); waited != 3*MaxWait {
			t.Errorf("waited %s", waited)
		}
		hasher.release()
		if err := hasher.acquire(t.Context()); err != nil {
			t.Error(err)
		}
	})
}

func TestIsCommon(t *testing.T) {
	if len(common) < 300 {
		t.Errorf("only %d common passwords", len(common))
	}
	for password := range common {
		if utf8.RuneCountInString(password) < 8 {
			t.Errorf("%q is refused by its length already", password)
		}
	}
	for password, want := range map[string]bool{"password": true, "PassWord123": true, "toshkent123": true, "correct horse battery": false} {
		if IsCommon(password) != want {
			t.Errorf("%q: %v", password, !want)
		}
	}
}
