package middleware

import (
	"net/http/httptest"
	"testing"
)

func TestReadClientIP(t *testing.T) {
	for name, test := range map[string]struct {
		remote         string
		forwarded      []string
		isProxyTrusted bool
		want           string
	}{
		"direct":                  {"198.51.100.7:1234", nil, false, "198.51.100.7"},
		"header is not trusted":   {"198.51.100.7:1234", []string{"1.2.3.4"}, false, "198.51.100.7"},
		"last entry":              {"10.0.0.1:1", []string{"1.2.3.4, 198.51.100.7"}, true, "198.51.100.7"},
		"last header":             {"10.0.0.1:1", []string{"1.2.3.4", "198.51.100.7"}, true, "198.51.100.7"},
		"proxy without header":    {"10.0.0.1:1", nil, true, "10.0.0.1"},
		"broken header":           {"10.0.0.1:1", []string{"unknown"}, true, "10.0.0.1"},
		"IPv4 written as IPv6":    {"[::ffff:198.51.100.7]:1", nil, false, "198.51.100.7"},
		"IPv6 with a zone":        {"[fe80::1%en0]:1", nil, false, "fe80::1"},
		"address without a value": {"", nil, false, "0.0.0.0"},
	} {
		request := httptest.NewRequest("GET", "/", nil)
		request.RemoteAddr = test.remote
		for _, value := range test.forwarded {
			request.Header.Add("X-Forwarded-For", value)
		}
		if got := readClientIP(request, test.isProxyTrusted).String(); got != test.want {
			t.Errorf("%s: got %s, want %s", name, got, test.want)
		}
	}
}
