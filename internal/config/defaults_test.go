package config

import (
	"strings"
	"testing"
)

func TestLabelRunes(t *testing.T) {
	cases := map[string]int{"": 0, "ard:triage": 10, "héllo": 5, "日本語": 3}
	for in, want := range cases {
		if got := LabelRunes(in); got != want {
			t.Errorf("LabelRunes(%q) = %d; want %d", in, got, want)
		}
	}
	if got := LabelRunes(strings.Repeat("é", MaxLabelRunes)); got != MaxLabelRunes {
		t.Errorf("50-rune string = %d; want %d", got, MaxLabelRunes)
	}
}
