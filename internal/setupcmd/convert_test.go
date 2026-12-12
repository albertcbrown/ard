package setupcmd

import (
	"fmt"
	"strings"
	"testing"
)

func TestConversionGoString(t *testing.T) {
	c := Conversion{ID: 7, Slug: "app", PEM: testPEM}
	want := "Conversion{id=7 slug=app pem=[redacted]}"
	if got := c.GoString(); got != want {
		t.Errorf("GoString = %q, want %q", got, want)
	}
	if got := fmt.Sprintf("%#v", c); got != c.String() || strings.Contains(got, "PRIVATE") {
		t.Errorf("%%#v = %q", got)
	}
}
