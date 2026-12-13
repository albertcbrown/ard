package ui

import "testing"

func TestUTF8Locale(t *testing.T) {
	cases := []struct {
		name             string
		all, ctype, lang string
		want             bool
	}{
		{"all unset", "", "", "", false},
		{"lang utf-8", "", "", "en_US.UTF-8", true},
		{"lang utf8 no hyphen", "", "", "en_US.utf8", true},
		{"lang C", "", "", "C", false},
		{"lang latin1", "", "", "en_US.ISO-8859-1", false},
		{"LC_ALL wins over LANG", "C", "", "en_US.UTF-8", false},
		{"LC_ALL utf-8 over LANG C", "en_US.UTF-8", "", "C", true},
		{"LC_CTYPE before LANG", "", "C.UTF-8", "C", true},
		{"LC_CTYPE POSIX stops search", "", "POSIX", "en_US.UTF-8", false},
		{"case-insensitive", "", "", "EN_US.UTF-8", true},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			t.Setenv("LC_ALL", c.all)
			t.Setenv("LC_CTYPE", c.ctype)
			t.Setenv("LANG", c.lang)
			if got := utf8Locale(); got != c.want {
				t.Fatalf("utf8Locale() = %v, want %v", got, c.want)
			}
		})
	}
}

func TestGlyph(t *testing.T) {
	if got := glyph(true, "→", "->"); got != "->" {
		t.Fatalf("ascii glyph = %q", got)
	}
	if got := glyph(false, "→", "->"); got != "→" {
		t.Fatalf("utf glyph = %q", got)
	}
}
