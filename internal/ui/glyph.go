package ui

import (
	"os"
	"strings"
)

// utf8Locale reports whether LC_ALL, LC_CTYPE or LANG names a UTF-8 locale.
func utf8Locale() bool {
	for _, k := range []string{"LC_ALL", "LC_CTYPE", "LANG"} {
		if v := os.Getenv(k); v != "" {
			v = strings.ToLower(v)
			return strings.Contains(v, "utf-8") || strings.Contains(v, "utf8")
		}
	}
	return false
}

// glyph picks the Unicode or the ASCII form of a drawing mark.
func glyph(ascii bool, utf, plain string) string {
	if ascii {
		return plain
	}
	return utf
}
