package web

import "testing"

func TestSafeHost(t *testing.T) {
	cases := map[string]string{
		"autos.cl":                "autos.cl",
		"192.168.1.10:8080":       "192.168.1.10:8080",
		"[::1]:8080":              "[::1]:8080",
		"":                        "localhost",
		"evil.com/<script>":       "localhost",
		"a.cl\r\nSet-Cookie: x=1": "localhost",
	}
	for in, want := range cases {
		if got := safeHost(in); got != want {
			t.Errorf("safeHost(%q) = %q, quiero %q", in, got, want)
		}
	}
}
