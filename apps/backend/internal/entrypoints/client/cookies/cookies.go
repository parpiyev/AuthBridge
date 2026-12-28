// Package cookies sets and reads the cookies of the API.
package cookies

import (
	"net/http"
	"strings"
	"time"

	"authbridge/backend/internal/modules/identities"
	"authbridge/backend/internal/modules/sessions"
)

const (
	session     = "session"
	pendingLink = "pending_link"
	oauthState  = "oauth_state"

	// Browsers accept this prefix only from the very host that set the cookie, so a subdomain cannot plant one.
	hostPrefix = "__Host-"

	// One cookie holds the states of several attempts: people start signing in from more than one tab.
	maxOAuthStates      = 5
	oauthStateSeparator = "."
)

// Jar reads and writes cookies; IsSecure is false only on a developer's machine without https.
type Jar struct{ IsSecure bool }

func (j Jar) Session(r *http.Request) string { return j.read(r, session) }

func (j Jar) SetSession(w http.ResponseWriter, token string) {
	j.set(w, session, token, sessions.Lifetime)
}

func (j Jar) ClearSession(w http.ResponseWriter) { j.clear(w, session) }

func (j Jar) PendingLink(r *http.Request) string { return j.read(r, pendingLink) }

func (j Jar) SetPendingLink(w http.ResponseWriter, token string) {
	j.set(w, pendingLink, token, identities.PendingLinkLifetime)
}

// ForgetPendingLink clears the cookie only when the browser has it.
func (j Jar) ForgetPendingLink(w http.ResponseWriter, r *http.Request) {
	if j.PendingLink(r) != "" {
		j.clear(w, pendingLink)
	}
}

// OAuthStates returns the unfinished attempts of the browser, the oldest first.
func (j Jar) OAuthStates(r *http.Request) []string {
	value := j.read(r, oauthState)
	if value == "" {
		return nil
	}
	states := strings.Split(value, oauthStateSeparator)
	return states[max(0, len(states)-maxOAuthStates):]
}

func (j Jar) AddOAuthState(w http.ResponseWriter, r *http.Request, state string) {
	states := append(j.OAuthStates(r), state)
	j.setOAuthStates(w, states[max(0, len(states)-maxOAuthStates):])
}

// RemoveOAuthState leaves the other attempts of the browser alone.
func (j Jar) RemoveOAuthState(w http.ResponseWriter, r *http.Request, finished string) {
	states := j.OAuthStates(r)
	var remaining []string
	for _, state := range states {
		if state != finished {
			remaining = append(remaining, state)
		}
	}
	switch {
	case len(remaining) == len(states):
	case len(remaining) == 0:
		j.clear(w, oauthState)
	default:
		j.setOAuthStates(w, remaining)
	}
}

func (j Jar) setOAuthStates(w http.ResponseWriter, states []string) {
	j.set(w, oauthState, strings.Join(states, oauthStateSeparator), identities.StateLifetime)
}

func (j Jar) name(name string) string {
	if j.IsSecure {
		return hostPrefix + name
	}
	return name
}

func (j Jar) read(r *http.Request, name string) string {
	cookie, err := r.Cookie(j.name(name))
	if err != nil {
		return ""
	}
	return cookie.Value
}

func (j Jar) set(w http.ResponseWriter, name, value string, lifetime time.Duration) {
	j.write(w, name, value, int(lifetime.Seconds()))
}

func (j Jar) clear(w http.ResponseWriter, name string) { j.write(w, name, "", -1) }

func (j Jar) write(w http.ResponseWriter, name, value string, maxAge int) {
	http.SetCookie(w, &http.Cookie{
		Name:     j.name(name),
		Value:    value,
		Path:     "/",
		MaxAge:   maxAge,
		Secure:   j.IsSecure,
		HttpOnly: true,
		SameSite: http.SameSiteLaxMode,
	})
}
