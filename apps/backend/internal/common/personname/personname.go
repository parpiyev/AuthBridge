// Package personname knows which names can be seen.
package personname

import (
	"strings"
	"unicode"
)

const brailleBlank = '\u2800'

// IsVisible reports whether a name has at least one character that shows on the screen. Joiners inside
// a name are fine, a name made only of them is not.
func IsVisible(name string) bool { return strings.ContainsFunc(name, isVisibleCharacter) }

func isVisibleCharacter(char rune) bool {
	return unicode.In(char, unicode.L, unicode.N, unicode.P, unicode.S) &&
		!unicode.Is(unicode.Other_Default_Ignorable_Code_Point, char) && char != brailleBlank
}
