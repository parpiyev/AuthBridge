package phonenumber

import "testing"

func TestParse(t *testing.T) {
	for input, want := range map[string]string{
		"998901234567": "+998901234567", "+998901234567": "+998901234567", "1234567": "+1234567", "123456789012345": "+123456789012345",
		"": "", "+": "", "123456": "", "1234567890123456": "", "++998901234567": "", "+998 90 123 45 67": "", "99890123456a": "",
		"998901234567\n": "", "٩٩٨٩٠١٢٣٤٥٦٧": "",
	} {
		if got, ok := Parse(input); got != want || ok != (want != "") {
			t.Errorf("%q: %q, %v", input, got, ok)
		}
	}
}
