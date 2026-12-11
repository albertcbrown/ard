package ui

import (
	"go/parser"
	"go/token"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"
	"time"

	"github.com/albertcbrown/ard/internal/timefmt"
)

// TestMain pins the display zone so goldens do not depend on the machine.
func TestMain(m *testing.M) {
	timefmt.Set(timefmt.Zone{Loc: time.FixedZone("PST", -8*3600), Source: timefmt.SourceEnv})
	os.Exit(m.Run())
}

// TestNoHardCodedUTC keeps user-facing times on the display zone: no .UTC()
// conversion, time.UTC or Z-suffixed layout in non-test UI code.
func TestNoHardCodedUTC(t *testing.T) {
	files, err := filepath.Glob("*.go")
	if err != nil {
		t.Fatal(err)
	}
	zLayout := regexp.MustCompile(`"[^"]*0?5Z"|"[^"]*15:04Z"`)
	for _, f := range files {
		if strings.HasSuffix(f, "_test.go") {
			continue
		}
		src, err := os.ReadFile(f)
		if err != nil {
			t.Fatal(err)
		}
		if _, err := parser.ParseFile(token.NewFileSet(), f, src, 0); err != nil {
			t.Fatal(err)
		}
		for i, line := range strings.Split(string(src), "\n") {
			if strings.HasPrefix(strings.TrimSpace(line), "//") {
				continue
			}
			if strings.Contains(line, ".UTC()") || strings.Contains(line, "time.UTC") || zLayout.MatchString(line) {
				t.Errorf("%s:%d: hard-coded UTC in user-facing code: %s", f, i+1, strings.TrimSpace(line))
			}
		}
	}
}
