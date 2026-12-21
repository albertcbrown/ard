package statussummary

import (
	"strings"
	"testing"
	"time"
)

var t0 = time.Date(2026, 12, 21, 9, 30, 0, 0, time.UTC)

func facts() Facts {
	return Facts{
		Version: "v1.2.3", Revision: "abc1234", Started: t0.Add(-2 * time.Hour), Checkpoint: t0, Refreshed: t0,
		Loops: []LoopRow{
			{Name: "triage", Last: t0, Outcome: "ok", Next: t0.Add(time.Minute)},
			{Name: "merger", Last: t0, Outcome: "skipped: paused"},
			{Name: "**bad**", Outcome: "ok"},
		},
		FailingScanners: []ScannerRow{{Name: "lint", Streak: 3}},
		JobsByStage:     map[string]int{"worker": 2, "triage": 1},
		SlotsUsed:       3, SlotsMax: 4, ClosedIssues: 5, ClosedPRs: 2,
	}
}

func TestRender(t *testing.T) {
	got := Render(facts())
	for _, w := range []string{
		Begin, End,
		"**ard is running** since 2026-12-21 07:30 UTC. Last refreshed 2026-12-21 09:30 UTC. Last checkpoint 2026-12-21 09:30 UTC.",
		"Version: v1.2.3 (abc1234)", "Paused: no",
		"| merger | 2026-12-21 09:30 UTC | skipped: paused | — |",
		"| triage | 2026-12-21 09:30 UTC | ok | 2026-12-21 09:31 UTC |",
		"Scanners failing: lint (3 in a row)",
		"Job slots: 3/4 in use (triage 1, worker 2)",
		"Closed in the last 24 hours: 5 issues, 2 PRs",
	} {
		if !strings.Contains(got, w) {
			t.Errorf("missing %q in:\n%s", w, got)
		}
	}
	if strings.Contains(got, "bad") {
		t.Error("unsanitised name rendered")
	}
	if Render(facts()) != got {
		t.Error("not deterministic")
	}
}

func TestRenderStaleRule(t *testing.T) {
	if got := Render(facts()); !strings.Contains(got, "older than 15 minutes, ard is stopped or stuck") {
		t.Errorf("no stale rule:\n%s", got)
	}
}

func TestRenderPauseCappedUnknown(t *testing.T) {
	f := facts()
	f.Paused, f.PauseSource, f.ClosedCapped = true, "pause label", true
	got := Render(f)
	if !strings.Contains(got, "Paused: yes, pause label") || !strings.Contains(got, "5+ issues, 2+ PRs") {
		t.Errorf("got:\n%s", got)
	}
	f.PauseSource, f.ClosedUnknown = "<b>x</b>", true
	got = Render(f)
	if !strings.Contains(got, "Paused: yes, unknown") || !strings.Contains(got, "last 24 hours: unknown") || strings.Contains(got, "<b>") {
		t.Errorf("got:\n%s", got)
	}
}

func TestRenderEmpty(t *testing.T) {
	got := Render(Facts{})
	if !strings.Contains(got, "Last checkpoint —") || !strings.Contains(got, "Scanners failing: none") {
		t.Errorf("got:\n%s", got)
	}
}

func TestSplice(t *testing.T) {
	sec := Render(facts())
	body := "hand text\n\n<!-- ard:costs:begin -->table<!-- ard:costs:end -->"
	once := Splice(body, sec)
	if !strings.HasPrefix(once, body+"\n\n"+Begin) {
		t.Fatalf("not appended: %q", once)
	}
	edited := "top edit\n" + once + "\nbottom edit"
	f := facts()
	f.SlotsUsed = 1
	next := Splice(edited, Render(f))
	if !strings.HasPrefix(next, "top edit\nhand text") || !strings.HasSuffix(next, "\nbottom edit") || !strings.Contains(next, "1/4 in use") || strings.Contains(next, "3/4") {
		t.Errorf("bad replace: %q", next)
	}
	if Splice(next, Render(f)) != next {
		t.Error("not idempotent")
	}
	if Splice("", sec) != sec {
		t.Error("empty body")
	}
}

func TestSpliceBrokenMarkers(t *testing.T) {
	sec := Render(facts())
	for _, body := range []string{"a " + Begin + " b", "a " + End + " b " + Begin} {
		got := Splice(body, sec)
		if !strings.HasPrefix(got, body+"\n\n") {
			t.Errorf("body %q lost text: %q", body, got)
		}
	}
}
