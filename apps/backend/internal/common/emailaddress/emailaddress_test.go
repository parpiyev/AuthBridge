package emailaddress

import (
	"strings"
	"testing"
)

func TestParse(t *testing.T) {
	for input, want := range map[string]string{
		"ism@misol.uz":        "ism@misol.uz",
		"  Ism+tag@Misol.uz ": "Ism+tag@Misol.uz",
	} {
		if got, ok := Parse(input); !ok || got != want {
			t.Errorf("%q: got %q, %v", input, got, ok)
		}
	}
	for _, input := range []string{
		"", "ism", "ism@", "@misol.uz", "ism@misol", "Ism <ism@misol.uz>", "a@misol.uz, b@misol.uz", "ism@misol.uz\r\nBcc: x@y.uz",
		"исм@misol.uz", "ism@мисол.уз", "i sm@misol.uz", "ism@[127.0.0.1]", strings.Repeat("a", 250) + "@a.uz",
	} {
		if got, ok := Parse(input); ok {
			t.Errorf("%q accepted as %q", input, got)
		}
	}
}
