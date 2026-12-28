// Package emailaddress checks email addresses.
package emailaddress

import (
	"net/mail"
	"strings"
)

const maxLength = 254

// Parse trims the address and reports whether mail can be sent to it. Only ASCII is accepted: other
// letters have look-alikes and different rules for upper and lower case.
func Parse(input string) (string, bool) {
	address := strings.TrimSpace(input)
	if len(address) > maxLength {
		return "", false
	}
	for _, char := range address {
		if char <= ' ' || char > '~' {
			return "", false
		}
	}
	parsed, err := mail.ParseAddress(address)
	if err != nil || parsed.Address != address {
		return "", false
	}
	_, domain, _ := strings.Cut(address, "@")
	if !strings.Contains(domain, ".") || strings.HasPrefix(domain, "[") {
		return "", false
	}
	return address, true
}
