package digest

import (
	"strings"
	"testing"
)

func TestRenderWaitingDeps(t *testing.T) {
	if got := Render(Data{Day: "2026-01-01", WaitingDeps: 2}); !strings.Contains(got, "**Waiting on dependencies:** 2") {
		t.Errorf("line missing:\n%s", got)
	}
	if got := Render(Data{Day: "2026-01-01"}); strings.Contains(got, "Waiting on dependencies") {
		t.Errorf("line shown for zero:\n%s", got)
	}
}
