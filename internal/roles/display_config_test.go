package roles

import (
	"strings"
	"testing"
)

// The starter config documents display.timezone as a commented default.
func TestStarterConfigDocumentsDisplayTimezone(t *testing.T) {
	b, err := FS.ReadFile("config.yaml")
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(b), "# display:\n#   timezone: \"\"") {
		t.Error("starter config lacks the commented display.timezone block")
	}
}
