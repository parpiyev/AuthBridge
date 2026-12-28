package sessions

import (
	"errors"
	"net/netip"
	"time"

	"github.com/google/uuid"
)

const (
	Lifetime = 30 * 24 * time.Hour
	// recentWindow is how long after signing in the sensitive actions stay open.
	recentWindow = 10 * time.Minute
)

// Ways to sign in, written to the log.
const (
	MethodSignup        = "signup"
	MethodPassword      = "password"
	MethodPasswordReset = "password_reset"
)

var (
	ErrInvalidCredentials       = errors.New("wrong email or password")
	ErrUnauthenticated          = errors.New("not signed in")
	ErrAccountChanged           = errors.New("another account is signed in")
	ErrReauthenticationRequired = errors.New("a recent sign-in is required")
)

// Browser is what the request tells about the browser it comes from. The tokens are empty when the
// browser has no such cookie.
type Browser struct {
	IP               netip.Addr
	UserAgent        string
	SessionToken     string
	PendingLinkToken string
}

// Opened is a new session; the token goes to the cookie and is stored nowhere else.
type Opened struct {
	Session
	Token string
}

type Session struct {
	ID              uuid.UUID
	UserID          uuid.UUID
	AuthenticatedAt time.Time
}

// RecentUntil is the moment the sensitive actions close.
func (s Session) RecentUntil() time.Time { return s.AuthenticatedAt.Add(recentWindow) }

func (s Session) RequireRecent() error {
	if time.Now().After(s.RecentUntil()) {
		return ErrReauthenticationRequired
	}
	return nil
}
