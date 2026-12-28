// Package requests reads and validates what clients send.
package requests

import (
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"regexp"
	"strings"
	"unicode"
	"unicode/utf8"

	"authbridge/backend/internal/common/emailaddress"
	"authbridge/backend/internal/common/middleware"
	"authbridge/backend/internal/common/personname"
	"authbridge/backend/internal/entrypoints/client/api"
	"authbridge/backend/internal/entrypoints/client/cookies"
	"authbridge/backend/internal/modules/messages"
	"authbridge/backend/internal/modules/passwords"
	"authbridge/backend/internal/modules/sessions"
)

const (
	maxBodyBytes      = 16 << 10
	maxUserAgentBytes = 512

	maxFullNameLength    = 100
	minNewPasswordLength = 8
	maxPasswordLength    = 128
	maxResetTokenLength  = 128
)

var codePattern = regexp.MustCompile(`^[0-9]{6}$`)

var (
	ErrInvalid        = errors.New("invalid request")
	ErrCommonPassword = errors.New("password is too common")
)

// FieldError is an ErrInvalid that names the refused field.
type FieldError struct {
	Field  api.ErrorField
	Reason string
}

func (e *FieldError) Error() string { return e.Reason }

func (e *FieldError) Unwrap() error { return ErrInvalid }

func invalid(format string, args ...any) error {
	return fmt.Errorf("%w: %s", ErrInvalid, fmt.Sprintf(format, args...))
}

func invalidField(field api.ErrorField, format string, args ...any) error {
	return &FieldError{Field: field, Reason: fmt.Sprintf(format, args...)}
}

// Decode reads one JSON object without unknown fields.
func Decode(w http.ResponseWriter, r *http.Request, body any) error {
	decoder := json.NewDecoder(http.MaxBytesReader(w, r.Body, maxBodyBytes))
	decoder.DisallowUnknownFields()
	if err := decoder.Decode(body); err != nil {
		// The text of the decoder may repeat parts of the body, so it is not passed on.
		return invalid("body is not the expected JSON object")
	}
	if _, err := decoder.Token(); !errors.Is(err, io.EOF) {
		return invalid("unexpected data after the JSON object")
	}
	return nil
}

func Email(input string) (string, error) {
	email, ok := emailaddress.Parse(input)
	if !ok {
		return "", invalidField(api.ErrorFieldEmail, "email is not valid")
	}
	return email, nil
}

func FullName(input string) (string, error) {
	name := strings.TrimSpace(input)
	length := utf8.RuneCountInString(name)
	if length < 1 || length > maxFullNameLength {
		return "", invalidField(api.ErrorFieldFullName, "fullName must have 1 to %d characters", maxFullNameLength)
	}
	if strings.ContainsFunc(name, unicode.IsControl) {
		return "", invalidField(api.ErrorFieldFullName, "fullName has control characters")
	}
	if !personname.IsVisible(name) {
		return "", invalidField(api.ErrorFieldFullName, "fullName has no visible characters")
	}
	return name, nil
}

// NewPassword checks a password that is being set.
func NewPassword(password string) error {
	length := utf8.RuneCountInString(password)
	if length < minNewPasswordLength || length > maxPasswordLength {
		return invalidField(api.ErrorFieldPassword, "password must have %d to %d characters", minNewPasswordLength, maxPasswordLength)
	}
	if strings.TrimSpace(password) == "" {
		return invalidField(api.ErrorFieldPassword, "password must not be only spaces")
	}
	if passwords.IsCommon(password) {
		return ErrCommonPassword
	}
	return nil
}

// Password checks a password used to sign in: only its size, the rules for new ones may change.
func Password(password string) error {
	length := utf8.RuneCountInString(password)
	if length < 1 || length > maxPasswordLength {
		return invalidField(api.ErrorFieldPassword, "password must have 1 to %d characters", maxPasswordLength)
	}
	return nil
}

func Code(code string) error {
	if !codePattern.MatchString(code) {
		return invalidField(api.ErrorFieldCode, "code must have 6 digits")
	}
	return nil
}

func ResetToken(token string) error {
	if token == "" || len(token) > maxResetTokenLength {
		return invalid("token must have 1 to %d characters", maxResetTokenLength)
	}
	return nil
}

func Language(r *http.Request) messages.Language {
	return messages.ParseLanguage(r.Header.Get("Accept-Language"))
}

func Browser(r *http.Request, jar cookies.Jar) sessions.Browser {
	userAgent := r.UserAgent()
	userAgent = userAgent[:min(len(userAgent), maxUserAgentBytes)]
	return sessions.Browser{
		IP:               middleware.ClientIPFrom(r.Context()),
		UserAgent:        strings.ToValidUTF8(userAgent, ""),
		SessionToken:     jar.Session(r),
		PendingLinkToken: jar.PendingLink(r),
	}
}
