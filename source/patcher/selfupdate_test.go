package main

import "testing"

func TestNewer(t *testing.T) {
	cases := []struct {
		a, b string
		want bool
	}{
		{"v1.6.1", "1.6", true}, {"v1.6", "1.6", false}, {"1.6", "1.6.1", false},
		{"v1.10", "1.9", true}, {"v2.0", "1.9.9", true}, {"PandoraOS 1.7", "1.6", true},
		{"v1.6.1-rc2", "1.6", true}, {"", "1.6", false}, {"latest", "1.6", false},
	}
	for _, c := range cases {
		if got := newer(c.a, c.b); got != c.want {
			t.Errorf("newer(%q,%q)=%v want %v", c.a, c.b, got, c.want)
		}
	}
}
