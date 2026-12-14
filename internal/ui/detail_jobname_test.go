package ui

import (
	"testing"

	"github.com/albertcbrown/ard/internal/snapshot"
)

func TestJobName(t *testing.T) {
	if got := jobName(snapshot.TimelineEntry{Stage: "triage", Role: "engineer"}); got != "triage:engineer" {
		t.Errorf("got %q", got)
	}
	if got := jobName(snapshot.TimelineEntry{}); got != ":" {
		t.Errorf("got %q", got)
	}
}
