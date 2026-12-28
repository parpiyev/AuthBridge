// Package secrets makes random tokens and their hashes.
package secrets

import (
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
)

const tokenLength = 32

// NewToken returns 32 random bytes in base64url.
func NewToken() string {
	token := make([]byte, tokenLength)
	rand.Read(token) // Never returns an error: the program stops when the system has no randomness.
	return base64.RawURLEncoding.EncodeToString(token)
}

// Hash is how a token is stored. A plain hash is enough only because the token cannot be guessed.
func Hash(token string) []byte {
	sum := sha256.Sum256([]byte(token))
	return sum[:]
}
