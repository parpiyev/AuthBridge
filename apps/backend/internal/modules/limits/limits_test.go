package limits

import (
	"net/netip"
	"testing"
)

func TestIPKey(t *testing.T) {
	for address, want := range map[string]string{
		"198.51.100.7":         "198.51.100.7",
		"2001:db8:1:2:3:4:5:6": "2001:db8:1:2::/64",
		"2001:db8:1:2::1":      "2001:db8:1:2::/64",
	} {
		if got := IPKey(netip.MustParseAddr(address)); got != want {
			t.Errorf("%s: got %s, want %s", address, got, want)
		}
	}
}

func TestForIP(t *testing.T) {
	limit := Limit{action: "test", max: 3}
	if checks := limit.ForIP(netip.MustParseAddr("198.51.100.7")); len(checks) != 1 {
		t.Errorf("IPv4: %d checks", len(checks))
	}
	first := limit.ForIP(netip.MustParseAddr("2001:db8:1:2::1"), "email")
	second := limit.ForIP(netip.MustParseAddr("2001:db8:1:3::1"), "email")
	if first[0].lockKey() == second[0].lockKey() || first[1].lockKey() != second[1].lockKey() || first[1].limit.max != 15 {
		t.Errorf("IPv6: %+v, %+v", first, second)
	}
}
