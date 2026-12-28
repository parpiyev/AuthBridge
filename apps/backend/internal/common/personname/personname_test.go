package personname

import "testing"

func TestIsVisible(t *testing.T) {
	for name, want := range map[string]bool{
		"Ali": true, "Oʻktam": true, "李": true, "👩\u200d🚀": true, "\u200bAli": true, "7": true, "می\u200cخواهم": true,
		"": false, " ": false, "\u200b": false, "\u200d\u200c \ufeff": false, "\u3164": false, "\u2800": false,
		"\u00ad\u034f": false, "\ufe0f": false, "\u202e": false, "\u0301": false,
	} {
		if got := IsVisible(name); got != want {
			t.Errorf("%+q: %v", name, got)
		}
	}
}
