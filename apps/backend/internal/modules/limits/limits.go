// Package limits counts attempts and refuses those above the limit.
package limits

import (
	"cmp"
	"context"
	"crypto/sha256"
	"encoding/binary"
	"errors"
	"fmt"
	"net/netip"
	"slices"
	"strings"
	"time"

	"authbridge/backend/internal/infrastructure/postgres"
	"authbridge/backend/internal/modules/codes"

	"github.com/google/uuid"
)

// Limit allows max attempts of one action for one key within the window.
type Limit struct {
	action string
	max    int64
	window time.Duration
	// runsFromLast keeps the lock for a whole window after the last counted attempt.
	runsFromLast bool
}

const (
	// One home gets a /64 network of IPv6, one organisation a /48.
	ipv6HomeBits         = 64
	ipv6OrganisationBits = 48
	organisationFactor   = 5
)

// MaxWindow is how long hits have to be kept.
const MaxWindow = 24 * time.Hour

var (
	// Only failed sign-ins stay counted.
	SignInByEmailAndIP = Limit{action: "signin.email_ip", max: 5, window: 15 * time.Minute, runsFromLast: true}
	SignInByIP         = Limit{action: "signin.ip", max: 50, window: 15 * time.Minute}

	SignupByIP        = Limit{action: "signup.ip", max: 20, window: time.Hour}
	SignupVerifyByIP  = Limit{action: "signup.verify.ip", max: 60, window: 15 * time.Minute}
	CodeByEmail       = Limit{action: "code.email", max: 10, window: time.Hour}
	CodeByIP          = Limit{action: "code.ip", max: 40, window: time.Hour}
	ResendByChallenge = Limit{action: "code.resend", max: 5, window: MaxWindow}

	// The pause between codes holds when the form is sent again too, not only for resending.
	SignupCodePause            = Limit{action: "signup.code_pause", max: 1, window: codes.ResendAfter}
	EmailVerificationCodePause = Limit{action: "email_verification.code_pause", max: 1, window: codes.ResendAfter}

	EmailVerificationByUser = Limit{action: "email_verification.user", max: 10, window: time.Hour}

	PasswordResetByEmail      = Limit{action: "password_reset.email", max: 5, window: time.Hour}
	PasswordResetByIP         = Limit{action: "password_reset.ip", max: 20, window: time.Hour}
	PasswordResetCompleteByIP = Limit{action: "password_reset.complete.ip", max: 30, window: 15 * time.Minute}
)

// ExceededError tells when the next attempt is possible.
type ExceededError struct{ RetryAfter time.Duration }

func (e *ExceededError) Error() string {
	return fmt.Sprintf("too many attempts, retry after %s", e.RetryAfter)
}

// Check is one limit applied to one key.
type Check struct {
	limit   Limit
	keyHash []byte
}

func (l Limit) For(keyParts ...string) Check {
	sum := sha256.Sum256([]byte(strings.Join(keyParts, "\n")))
	return Check{limit: l, keyHash: sum[:]}
}

func (c Check) lockKey() int64 {
	sum := sha256.Sum256(append([]byte(c.limit.action+"\n"), c.keyHash...))
	return int64(binary.BigEndian.Uint64(sum[:8]))
}

func EmailKey(email string) string { return strings.ToLower(email) }

// IPKey treats the /64 network of an IPv6 address as one address.
func IPKey(ip netip.Addr) string {
	if ip.Is4() {
		return ip.String()
	}
	return networkKey(ip, ipv6HomeBits)
}

func networkKey(ip netip.Addr, bits int) string { return netip.PrefixFrom(ip, bits).Masked().String() }

// ForIP counts IPv6 addresses by the wider network too, whose owner could otherwise change the /64.
func (l Limit) ForIP(ip netip.Addr, otherParts ...string) []Check {
	checks := []Check{l.For(append(slices.Clone(otherParts), IPKey(ip))...)}
	if ip.Is4() {
		return checks
	}
	wider := l
	wider.action += ".network"
	wider.max *= organisationFactor
	return append(checks, wider.For(append(slices.Clone(otherParts), networkKey(ip, ipv6OrganisationBits))...))
}

// Take counts one attempt against every check, or none of them when one is exceeded: tx must be
// rolled back on error. Parallel attempts with the same key wait for each other. The returned hits
// can be given back with Release.
func Take(ctx context.Context, tx *postgres.Tx, checks ...Check) ([]int64, error) {
	// One order for everybody, otherwise two requests could wait for each other.
	slices.SortFunc(checks, func(a, b Check) int { return cmp.Compare(a.lockKey(), b.lockKey()) })
	hits := make([]int64, 0, len(checks))
	var longestWait time.Duration
	for _, check := range checks {
		if err := tx.LockRateLimit(ctx, check.lockKey()); err != nil {
			return nil, fmt.Errorf("lock rate limit: %w", err)
		}
		now := time.Now()
		wait, err := check.wait(ctx, tx, now)
		if err != nil {
			return nil, err
		}
		if wait > 0 {
			longestWait = max(longestWait, wait)
			continue
		}
		hit, err := tx.CreateRateLimitHit(ctx, postgres.CreateRateLimitHitParams{
			Action: check.limit.action, KeyHash: check.keyHash, CreatedAt: now,
		})
		if err != nil {
			return nil, fmt.Errorf("count attempt: %w", err)
		}
		hits = append(hits, hit)
	}
	if longestWait > 0 {
		return nil, &ExceededError{RetryAfter: longestWait}
	}
	return hits, nil
}

// wait returns zero when one more attempt is allowed.
func (c Check) wait(ctx context.Context, tx *postgres.Tx, now time.Time) (time.Duration, error) {
	since := now.Add(-c.limit.window)
	var last time.Time
	if c.limit.runsFromLast {
		var err error
		last, err = tx.GetLastRateLimitHit(ctx, postgres.GetLastRateLimitHitParams{Action: c.limit.action, KeyHash: c.keyHash})
		if postgres.IsNotFound(err) || err == nil && !last.After(since) {
			return 0, nil
		}
		if err != nil {
			return 0, fmt.Errorf("find last rate limit hit: %w", err)
		}
		// Whether the last attempt closed the lock depends on the window that ended with it.
		since = last.Add(-c.limit.window)
	}
	counted, err := tx.CountRateLimitHits(ctx, postgres.CountRateLimitHitsParams{
		Action: c.limit.action, KeyHash: c.keyHash, Since: since,
	})
	if err != nil {
		return 0, fmt.Errorf("count rate limit hits: %w", err)
	}
	if counted.Hits < c.limit.max {
		return 0, nil
	}
	runsFrom := counted.OldestAt
	if c.limit.runsFromLast {
		runsFrom = last
	}
	return runsFrom.Add(c.limit.window).Sub(now), nil
}

func Release(ctx context.Context, queries *postgres.Queries, hits []int64) error {
	if err := queries.DeleteRateLimitHits(ctx, hits); err != nil {
		return fmt.Errorf("release rate limit hits: %w", err)
	}
	return nil
}

// TakeResend holds the rules of sending a code again, the same for every kind of code. pause is the check
// that also stops a new challenge right after this code.
func TakeResend(ctx context.Context, tx *postgres.Tx, challengeID uuid.UUID, codeSentAt time.Time,
	pause Check, email string, ip netip.Addr) error {
	// Without a limit per challenge, resending would multiply the attempts to guess a code.
	_, err := Take(ctx, tx, ResendByChallenge.For(challengeID.String()))
	var exceeded *ExceededError
	if errors.As(err, &exceeded) {
		return codes.ErrTooMany
	}
	if err != nil {
		return err
	}
	if wait := time.Until(codeSentAt.Add(codes.ResendAfter)); wait > 0 {
		return &ExceededError{RetryAfter: wait}
	}
	_, err = Take(ctx, tx, append(CodeByIP.ForIP(ip), pause, CodeByEmail.For(EmailKey(email)))...)
	return err
}
