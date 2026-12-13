package state

import (
	"strings"
	"testing"
)

func TestValidModel(t *testing.T) {
	for _, tc := range []struct {
		in   string
		want bool
	}{
		{"claude-sonnet-5-5", true},
		{"a", true},
		{"vendor/model:1.2_x", true},
		{"m[1m]", true},
		{strings.Repeat("a", 100), true},
		{"", false},
		{strings.Repeat("a", 101), false},
		{"a b", false},
		{"a\nb", false},
		{"a;b", false},
		{"modèl", false},
	} {
		if got := ValidModel(tc.in); got != tc.want {
			t.Errorf("ValidModel(%q) = %v, want %v", tc.in, got, tc.want)
		}
	}
}
