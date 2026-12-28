// Package oauth holds the clients of Google, Facebook and Telegram.
package oauth

import (
	"context"
	"crypto/subtle"
	"errors"
	"fmt"
	"net/http"
	"time"

	"github.com/coreos/go-oidc/v3/oidc"
	"golang.org/x/oauth2"
)

const requestTimeout = 10 * time.Second

// ErrUnavailable means that the provider cannot be used now.
var ErrUnavailable = errors.New("oauth provider unavailable")

// Attempt is what ties an authorization request to its answer.
type Attempt struct {
	State        string
	CodeVerifier string
	Nonce        string
}

// Profile is what a provider says about a person. Email and Phone are empty when the provider gave none.
type Profile struct {
	ProviderUserID  string
	Name            string
	Email           string
	IsEmailVerified bool
	Phone           string
}

func newHTTPClient() *http.Client { return &http.Client{Timeout: requestTimeout} }

var errAnotherNonce = errors.New("id token has another nonce")

// verifyIDToken checks that the provider made the token for us and for this very attempt.
func verifyIDToken(ctx context.Context, verifier *oidc.IDTokenVerifier, token *oauth2.Token, attempt Attempt) (*oidc.IDToken, error) {
	idToken, err := parseIDToken(ctx, verifier, token)
	if err != nil {
		return nil, err
	}
	if idToken.Nonce == "" || !hasNonceOf(idToken, attempt) {
		return nil, errAnotherNonce
	}
	return idToken, nil
}

func hasNonceOf(idToken *oidc.IDToken, attempt Attempt) bool {
	return subtle.ConstantTimeCompare([]byte(idToken.Nonce), []byte(attempt.Nonce)) == 1
}

// parseIDToken checks everything but the nonce.
func parseIDToken(ctx context.Context, verifier *oidc.IDTokenVerifier, token *oauth2.Token) (*oidc.IDToken, error) {
	rawIDToken, ok := token.Extra("id_token").(string)
	if !ok {
		return nil, errors.New("answer without an id token")
	}
	idToken, err := verifier.Verify(ctx, rawIDToken)
	if err != nil {
		return nil, fmt.Errorf("verify id token: %w", err)
	}
	return idToken, nil
}

// exchangeError keeps the answer of the provider out of the logs, only its status and error code stay.
func exchangeError(err error) error {
	var retrieveErr *oauth2.RetrieveError
	if errors.As(err, &retrieveErr) && retrieveErr.Response != nil {
		return fmt.Errorf("exchange code: status %d, error %q", retrieveErr.Response.StatusCode, retrieveErr.ErrorCode)
	}
	return fmt.Errorf("exchange code: %w", err)
}
