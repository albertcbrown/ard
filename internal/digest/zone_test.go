package digest

import (
	"strings"
	"testing"
	"time"

	"github.com/albertcbrown/ard/internal/timefmt"
)

func TestRenderNamesDisplayZone(t *testing.T) {
	la, err := time.LoadLocation("America/Los_Angeles")
	if err != nil {
		t.Skip(err)
	}
	timefmt.Set(timefmt.Zone{Loc: la, Source: timefmt.SourceEnv})
	t.Cleanup(func() { timefmt.Set(timefmt.Zone{}) })
	if got := Render(Data{Day: "2026-03-09"}); !strings.Contains(got, "daily digest for 2026-03-09 (PDT)") {
		t.Errorf("heading lacks zone:\n%s", got)
	}
}
