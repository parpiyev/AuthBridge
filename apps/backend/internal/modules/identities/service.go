// Package identities signs people in with Google, Facebook and Telegram and links these to accounts.
package identities

import (
	"context"
	"crypto/subtle"
	"errors"
	"fmt"
	"slices"
	"strings"
	"time"
	"unicode"

	"authbridge/backend/internal/common/emailaddress"
	"authbridge/backend/internal/common/personname"
	"authbridge/backend/internal/common/phonenumber"
	"authbridge/backend/internal/common/secrets"
	"authbridge/backend/internal/infrastructure/oauth"
	"authbridge/backend/internal/infrastructure/postgres"
	"authbridge/backend/internal/modules/events"
	"authbridge/backend/internal/modules/links"
	"authbridge/backend/internal/modules/sessions"

	"github.com/google/uuid"
)

const (
	// StateLifetime is how long a person may stay on the page of the provider.
	StateLifetime = 10 * time.Minute
	// PendingLinkLifetime is how long the owner of the existing account has to sign in.
	PendingLinkLifetime = 10 * time.Minute

	maxNameLength = 100
	defaultName   = "User"

	// A parallel request may take the email or the identity first; the next try then finds it.
	maxSignInTries = 3

	errorAccessDenied = "access_denied"
)

var (
	ErrUnavailable = errors.New("provider is not available")
	ErrDenied      = errors.New("the person refused access")
	ErrFailed      = errors.New("signing in with the provider failed")
	ErrNotLinked   = errors.New("the provider account is not linked to the expected account")
	ErrNotFound    = errors.New("not found")
	ErrLastMethod  = errors.New("the only way to sign in cannot be removed")
)

// Intent is why the person was sent to the provider. Every one but IntentSignIn is bound to one account.
type Intent string

const (
	IntentSignIn         Intent = "signin"
	IntentLink           Intent = "link"
	IntentReauthenticate Intent = "reauthenticate"
	IntentConfirmLink    Intent = "confirm-link"
)

// Provider is Google, Facebook or Telegram, or a fake in tests.
type Provider interface {
	AuthorizationURL(ctx context.Context, attempt oauth.Attempt) (string, error)
	FetchProfile(ctx context.Context, code string, attempt oauth.Attempt) (oauth.Profile, error)
}

type Service struct {
	store *postgres.Store
	// providers has only those with keys, by their name in the database.
	providers map[string]Provider
}

func NewService(store *postgres.Store, providers map[string]Provider) *Service {
	return &Service{store: store, providers: providers}
}

// Start returns the page of the provider and the state that has to come back from it.
// userID is the account the intent is bound to, nil for IntentSignIn.
func (s *Service) Start(ctx context.Context, provider string, intent Intent, userID *uuid.UUID) (url, state string, err error) {
	client, ok := s.providers[provider]
	if !ok {
		return "", "", ErrUnavailable
	}
	attempt := oauth.Attempt{State: secrets.NewToken(), CodeVerifier: secrets.NewToken(), Nonce: secrets.NewToken()}
	url, err = client.AuthorizationURL(ctx, attempt)
	if err != nil {
		return "", "", fmt.Errorf("%w: %w", ErrUnavailable, err)
	}
	err = s.store.CreateOauthState(ctx, postgres.CreateOauthStateParams{
		StateHash:    secrets.Hash(attempt.State),
		Provider:     provider,
		CodeVerifier: &attempt.CodeVerifier,
		Nonce:        &attempt.Nonce,
		Intent:       string(intent),
		UserID:       userID,
		ExpiresAt:    time.Now().Add(StateLifetime),
	})
	if err != nil {
		return "", "", fmt.Errorf("save oauth state: %w", err)
	}
	return url, attempt.State, nil
}

// Return is what the browser brings back from the provider.
type Return struct {
	Provider      string
	Code          string
	State         string
	Error         string
	BrowserStates []string // The states remembered by the browser itself.
	Browser       sessions.Browser
}

func (r Return) isFromSameBrowser() bool {
	return r.State != "" && slices.ContainsFunc(r.BrowserStates, func(state string) bool {
		return subtle.ConstantTimeCompare([]byte(r.State), []byte(state)) == 1
	})
}

// Outcome has either a new session or a pending link, or neither when a provider was linked to the
// account that is signed in.
type Outcome struct {
	Intent           Intent
	Session          *sessions.Opened
	PendingLinkToken string
	// LinkedProvider is set when a provider was linked, now or by completing a pending link.
	LinkedProvider string
	// LinkErr tells why IntentConfirmLink signed the person in without linking.
	LinkErr error
}

// Finish always says in the outcome what the person came for, on errors too.
func (s *Service) Finish(ctx context.Context, answer Return) (Outcome, error) {
	if !answer.isFromSameBrowser() {
		return Outcome{Intent: IntentSignIn}, fmt.Errorf("%w: state does not belong to this browser", ErrFailed)
	}
	state, err := s.store.TakeOauthState(ctx, postgres.TakeOauthStateParams{
		StateHash: secrets.Hash(answer.State), Provider: answer.Provider,
	})
	if postgres.IsNotFound(err) {
		return Outcome{Intent: IntentSignIn}, fmt.Errorf("%w: unknown state", ErrFailed)
	}
	if err != nil {
		return Outcome{Intent: IntentSignIn}, fmt.Errorf("take oauth state: %w", err)
	}

	outcome := Outcome{Intent: Intent(state.Intent)}
	client, isAvailable := s.providers[answer.Provider]
	switch {
	case time.Now().After(state.ExpiresAt):
		return outcome, fmt.Errorf("%w: state expired", ErrFailed)
	case answer.Error == errorAccessDenied:
		return outcome, ErrDenied
	case answer.Error != "", answer.Code == "":
		return outcome, fmt.Errorf("%w: provider returned an error", ErrFailed)
	case !isAvailable:
		return outcome, fmt.Errorf("%w: provider is not available", ErrFailed)
	}

	profile, err := client.FetchProfile(ctx, answer.Code, oauth.Attempt{
		State: answer.State, CodeVerifier: *state.CodeVerifier, Nonce: *state.Nonce,
	})
	if err != nil {
		return outcome, fmt.Errorf("%w: %w", ErrFailed, err)
	}
	account := newProviderAccount(answer.Provider, profile)
	switch outcome.Intent {
	case IntentLink:
		outcome.LinkedProvider = answer.Provider
		err = s.link(ctx, *state.UserID, account, answer.Browser)
	case IntentReauthenticate, IntentConfirmLink:
		err = s.signInToExpected(ctx, &outcome, *state.UserID, account, answer.Browser)
	default:
		err = s.signIn(ctx, &outcome, account, answer.Browser)
	}
	return outcome, err
}

// providerAccount is a checked profile: its values fit the database.
type providerAccount struct {
	links.ProviderAccount
	name            string
	isEmailVerified bool
}

func (a providerAccount) identityKey() postgres.GetIdentityParams {
	return postgres.GetIdentityParams{Provider: a.Provider, ProviderUserID: a.ProviderUserID}
}

func newProviderAccount(provider string, profile oauth.Profile) providerAccount {
	account := providerAccount{ProviderAccount: links.ProviderAccount{
		Provider: provider, ProviderUserID: profile.ProviderUserID,
	}}
	fallbackName := defaultName
	if email, ok := emailaddress.Parse(profile.Email); ok {
		account.Email = &email
		account.isEmailVerified = profile.IsEmailVerified
		fallbackName, _, _ = strings.Cut(email, "@")
	}
	if phone, ok := phonenumber.Parse(profile.Phone); ok {
		account.Phone = &phone
	}
	account.name = cleanName(profile.Name)
	if !personname.IsVisible(account.name) {
		account.name = cleanName(fallbackName)
	}
	return account
}

func cleanName(name string) string {
	printable := strings.Map(func(char rune) rune {
		if unicode.IsControl(char) {
			return -1
		}
		return char
	}, strings.ToValidUTF8(name, ""))
	runes := []rune(strings.TrimSpace(printable))
	return strings.TrimSpace(string(runes[:min(len(runes), maxNameLength)]))
}

func (s *Service) signIn(ctx context.Context, outcome *Outcome, account providerAccount, browser sessions.Browser) error {
	var err error
	for range maxSignInTries {
		err = s.store.InTx(ctx, func(tx *postgres.Tx) error { return signInOnce(ctx, tx, outcome, account, browser) })
		if !postgres.IsUniqueViolation(err) && !errors.Is(err, errIdentityChanged) {
			break
		}
	}
	return err
}

var errIdentityChanged = errors.New("identity changed by a parallel request")

func signInOnce(ctx context.Context, tx *postgres.Tx, outcome *Outcome, account providerAccount, browser sessions.Browser) error {
	identity, err := tx.GetIdentity(ctx, account.identityKey())
	if err == nil {
		return signInToLinked(ctx, tx, outcome, identity, account, browser)
	}
	if !postgres.IsNotFound(err) {
		return fmt.Errorf("find identity: %w", err)
	}

	if account.NeedsPhone() {
		return links.ErrPhoneRequired
	}
	if account.Email != nil {
		// The emails match, but this proves nothing about the owner of the existing account.
		owner, err := tx.GetUserByVerifiedEmail(ctx, *account.Email)
		if err == nil {
			return askOwner(ctx, tx, outcome, owner.ID, account, browser)
		}
		if !postgres.IsNotFound(err) {
			return fmt.Errorf("find user by email: %w", err)
		}
	}
	return register(ctx, tx, outcome, account, browser)
}

func signInToLinked(ctx context.Context, tx *postgres.Tx, outcome *Outcome, identity postgres.Identity,
	account providerAccount, browser sessions.Browser) error {
	if _, err := tx.LockUser(ctx, identity.UserID); postgres.IsNotFound(err) {
		return errIdentityChanged
	} else if err != nil {
		return fmt.Errorf("lock user: %w", err)
	}
	// The identity may have been removed while waiting for the lock.
	current, err := tx.GetIdentity(ctx, account.identityKey())
	if postgres.IsNotFound(err) || err == nil && current.ID != identity.ID {
		return errIdentityChanged
	}
	if err != nil {
		return fmt.Errorf("find identity: %w", err)
	}
	if err := links.UpdatePhone(ctx, tx, identity.ID, account.Phone); err != nil {
		return err
	}
	return open(ctx, tx, outcome, identity.UserID, browser, account.Provider)
}

func open(ctx context.Context, tx *postgres.Tx, outcome *Outcome, userID uuid.UUID, browser sessions.Browser, provider string) error {
	opened, err := sessions.Open(ctx, tx, userID, browser, provider)
	if err != nil {
		return err
	}
	outcome.Session = &opened
	return nil
}

func askOwner(ctx context.Context, tx *postgres.Tx, outcome *Outcome, ownerID uuid.UUID, account providerAccount, browser sessions.Browser) error {
	// An account being deleted is waited for here: afterwards no link may point to it.
	if _, err := tx.LockUser(ctx, ownerID); postgres.IsNotFound(err) {
		return errIdentityChanged
	} else if err != nil {
		return fmt.Errorf("lock user: %w", err)
	}
	// A parallel first sign-in of the same person may have created this very account a moment ago.
	if _, err := tx.GetIdentity(ctx, account.identityKey()); err == nil {
		return errIdentityChanged
	} else if !postgres.IsNotFound(err) {
		return fmt.Errorf("find identity: %w", err)
	}
	if err := links.ForgetPending(ctx, tx.Queries, browser.PendingLinkToken); err != nil {
		return err
	}
	token := secrets.NewToken()
	err := tx.CreatePendingLink(ctx, postgres.CreatePendingLinkParams{
		TokenHash:      secrets.Hash(token),
		UserID:         ownerID,
		Provider:       account.Provider,
		ProviderUserID: account.ProviderUserID,
		Email:          *account.Email,
		ExpiresAt:      time.Now().Add(PendingLinkLifetime),
	})
	if err != nil {
		return fmt.Errorf("create pending link: %w", err)
	}
	outcome.PendingLinkToken = token
	return nil
}

func register(ctx context.Context, tx *postgres.Tx, outcome *Outcome, account providerAccount, browser sessions.Browser) error {
	newUser := postgres.CreateUserParams{FullName: account.name, Email: account.Email}
	if account.isEmailVerified {
		now := time.Now()
		newUser.EmailVerifiedAt = &now
	}
	user, err := tx.CreateUser(ctx, newUser)
	if err != nil {
		return fmt.Errorf("create user: %w", err)
	}
	err = tx.CreateIdentity(ctx, postgres.CreateIdentityParams{
		UserID: user.ID, Provider: account.Provider, ProviderUserID: account.ProviderUserID,
		Email: account.Email, Phone: account.Phone,
	})
	if err != nil {
		return fmt.Errorf("create identity: %w", err)
	}
	if err := events.Record(ctx, tx, events.UserRegistered, &user.ID, browser.IP, "method", account.Provider); err != nil {
		return err
	}
	return open(ctx, tx, outcome, user.ID, browser, account.Provider)
}

// signInToExpected opens a session of one account only, through a provider already linked to it.
func (s *Service) signInToExpected(ctx context.Context, outcome *Outcome, userID uuid.UUID, account providerAccount, browser sessions.Browser) error {
	return s.store.InTx(ctx, func(tx *postgres.Tx) error {
		if outcome.Intent == IntentReauthenticate {
			if err := lockSignedIn(ctx, tx, userID, browser); err != nil {
				return err
			}
		} else if _, err := tx.LockUser(ctx, userID); postgres.IsNotFound(err) {
			return fmt.Errorf("%w: account deleted", ErrFailed)
		} else if err != nil {
			return fmt.Errorf("lock user: %w", err)
		}
		identity, err := tx.GetIdentity(ctx, account.identityKey())
		if postgres.IsNotFound(err) || err == nil && identity.UserID != userID {
			return ErrNotLinked
		}
		if err != nil {
			return fmt.Errorf("find identity: %w", err)
		}
		if err := links.UpdatePhone(ctx, tx, identity.ID, account.Phone); err != nil {
			return err
		}
		if outcome.Intent == IntentConfirmLink {
			linkedProvider, err := links.CompletePending(ctx, tx, userID, browser.PendingLinkToken, browser.IP)
			switch {
			case links.IsRefusal(err):
				outcome.LinkErr = err
			case err != nil:
				return err
			default:
				outcome.LinkedProvider = linkedProvider
			}
		}
		return open(ctx, tx, outcome, userID, browser, account.Provider)
	})
}

// link connects the provider to the account that started linking and is still signed in.
func (s *Service) link(ctx context.Context, userID uuid.UUID, account providerAccount, browser sessions.Browser) error {
	return s.store.InTx(ctx, func(tx *postgres.Tx) error {
		if err := lockSignedIn(ctx, tx, userID, browser); err != nil {
			return err
		}
		if err := links.Create(ctx, tx, userID, account.ProviderAccount, browser.IP); err != nil {
			return err
		}
		return links.ForgetPending(ctx, tx.Queries, browser.PendingLinkToken)
	})
}

// lockSignedIn refuses when the account that started is no longer the one signed in.
func lockSignedIn(ctx context.Context, tx *postgres.Tx, userID uuid.UUID, browser sessions.Browser) error {
	if _, err := tx.LockUser(ctx, userID); postgres.IsNotFound(err) {
		return fmt.Errorf("%w: account deleted", ErrFailed)
	} else if err != nil {
		return fmt.Errorf("lock user: %w", err)
	}
	session, err := tx.GetSession(ctx, secrets.Hash(browser.SessionToken))
	if postgres.IsNotFound(err) || err == nil && session.UserID != userID {
		return fmt.Errorf("%w: another account is signed in", ErrFailed)
	}
	if err != nil {
		return fmt.Errorf("find session: %w", err)
	}
	return nil
}

// Unlink removes a provider unless it is the only way to sign in.
func (s *Service) Unlink(ctx context.Context, session sessions.Session, provider string, browser sessions.Browser) error {
	if err := session.RequireRecent(); err != nil {
		return err
	}
	return s.store.InTx(ctx, func(tx *postgres.Tx) error {
		user, err := tx.LockUser(ctx, session.UserID)
		if postgres.IsNotFound(err) {
			return sessions.ErrUnauthenticated
		}
		if err != nil {
			return fmt.Errorf("lock user: %w", err)
		}
		deletedCount, err := tx.DeleteIdentity(ctx, postgres.DeleteIdentityParams{UserID: user.ID, Provider: provider})
		if err != nil {
			return fmt.Errorf("delete identity: %w", err)
		}
		if deletedCount == 0 {
			return ErrNotFound
		}
		remaining, err := tx.ListIdentities(ctx, user.ID)
		if err != nil {
			return fmt.Errorf("list identities: %w", err)
		}
		if len(remaining) == 0 && user.PasswordHash == nil {
			return ErrLastMethod
		}
		return events.Record(ctx, tx, events.IdentityUnlinked, &user.ID, browser.IP, "provider", provider)
	})
}

// PendingLink is a provider account that waits for the owner of UserID to sign in.
type PendingLink struct {
	UserID   uuid.UUID
	Provider string
	Email    string
}

// GetPendingLink finds the provider account that waits in the browser, if it is not too old.
func (s *Service) GetPendingLink(ctx context.Context, token string) (PendingLink, error) {
	if token == "" {
		return PendingLink{}, ErrNotFound
	}
	pending, err := s.store.GetPendingLink(ctx, secrets.Hash(token))
	if postgres.IsNotFound(err) {
		return PendingLink{}, ErrNotFound
	}
	if err != nil {
		return PendingLink{}, fmt.Errorf("find pending link: %w", err)
	}
	return PendingLink{UserID: pending.UserID, Provider: pending.Provider, Email: pending.Email}, nil
}

func (s *Service) CancelPendingLink(ctx context.Context, token string) error {
	return links.ForgetPending(ctx, s.store.Queries, token)
}
