// Package phonenumber reads phone numbers.
package phonenumber

import (
	"regexp"
	"strings"
)

var digits = regexp.MustCompile(`^[0-9]{7,15}$`)

// Parse returns the number in E.164. Providers write it with or without the plus.
func Parse(input string) (string, bool) {
	number := strings.TrimPrefix(input, "+")
	if !digits.MatchString(number) {
		return "", false
	}
	return "+" + number, true
}
