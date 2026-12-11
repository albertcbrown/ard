package ui

import (
	"strings"
	"testing"
	"time"

	"github.com/albertcbrown/ard/internal/snapshot"
)

func reloadModel(calls *[]runCall, now *time.Time) Model {
	s := runNowSnap()
	s.Open = []snapshot.OpenIssue{{Number: 1}, {Number: 2}}
	m := dashModel(120, 40, s).WithRunNow(func(kind, name string) (string, error) {
		*calls = append(*calls, runCall{kind, name})
		return "woke " + name, nil
	})
	m.now = func() time.Time { return *now }
	m.view = 2 // R reloads on view 2 only
	return m
}

func issuesTick(end time.Time, err string) []snapshot.TickView {
	return []snapshot.TickView{{Loop: "issues", Start: end, End: end, Err: err}}
}

func TestReloadKey(t *testing.T) {
	now := time.Date(2026, 12, 10, 10, 0, 0, 0, time.UTC)
	var calls []runCall
	m := reloadModel(&calls, &now)
	m.view = 2
	m, cmd := press(m, "R")
	if cmd == nil || m.toast != "refreshing issues from GitHub…" {
		t.Fatalf("view 2: cmd %v toast %q", cmd != nil, m.toast)
	}
	runCmd(m, cmd)
	if len(calls) != 1 || calls[0] != (runCall{"loop", "issues"}) {
		t.Fatalf("view 2: calls %v", calls)
	}
}

// R reloads on view 2 only (view 6 joins in #780); elsewhere it is inert.
func TestReloadKeyOtherViewsInert(t *testing.T) {
	now := time.Date(2026, 12, 10, 10, 0, 0, 0, time.UTC)
	var calls []runCall
	for _, v := range []int{1, 3, 4, 5} {
		calls = nil
		m := reloadModel(&calls, &now)
		m.view = v
		m, cmd := press(m, "R")
		runCmd(m, cmd)
		if len(calls) != 0 || m.reload != nil || strings.Contains(m.toast, "refresh") {
			t.Fatalf("view %d: calls %v reload %v toast %q", v, calls, m.reload != nil, m.toast)
		}
	}
}

func TestReloadRepeatPressAndDone(t *testing.T) {
	now := time.Date(2026, 12, 10, 10, 0, 0, 0, time.UTC)
	var calls []runCall
	m := reloadModel(&calls, &now)
	m, cmd := press(m, "R")
	runCmd(m, cmd)
	now = now.Add(4 * time.Second)
	m, cmd = press(m, "R")
	if cmd != nil || !strings.Contains(m.toast, "already refreshing (started 4s ago)") || len(calls) != 1 {
		t.Fatalf("repeat: cmd %v toast %q calls %v", cmd != nil, m.toast, calls)
	}
	// A tick that ended before the press does not finish it.
	s := m.snap
	s.Ticks = issuesTick(now.Add(-time.Minute), "")
	m.reloadCheck(s)
	if m.reload == nil {
		t.Fatal("an old tick finished the reload")
	}
	// A tick after the press does: #1 stays, #2 leaves, #3 and #4 arrive.
	s.Open = []snapshot.OpenIssue{{Number: 1}, {Number: 3}, {Number: 4}}
	s.Ticks = issuesTick(now.Add(time.Second), "")
	m.reloadCheck(s)
	if m.reload != nil || m.toast != "issues refreshed: 3 open (+2 −1)" {
		t.Fatalf("done: pending %v toast %q", m.reload, m.toast)
	}
}

func TestReloadFailureAndTimeout(t *testing.T) {
	now := time.Date(2026, 12, 10, 10, 0, 0, 0, time.UTC)
	var calls []runCall
	m := reloadModel(&calls, &now)
	m, cmd := press(m, "R")
	runCmd(m, cmd)
	s := m.snap
	s.Ticks = issuesTick(now.Add(time.Second), "list open issues: boom")
	m.reloadCheck(s)
	if m.reload != nil || m.toast != "issue refresh failed: list open issues: boom" {
		t.Fatalf("failure: pending %v toast %q", m.reload, m.toast)
	}
	m, _ = press(m, "R")
	now = now.Add(reloadTimeout + time.Second)
	m, cmd = press(m, "R")
	if cmd == nil || !strings.HasPrefix(m.toast, "refreshing") {
		t.Errorf("a lost tick locked the key: toast %q", m.toast)
	}
}

func TestReloadInertWithoutRunNowAndRStillRedraws(t *testing.T) {
	m := dashModel(120, 40, runNowSnap())
	m, cmd := press(m, "R")
	if cmd != nil || m.reload != nil || m.toast != "" {
		t.Errorf("R without run-now did something: %v %v", cmd != nil, m.toast)
	}
	var calls []runCall
	now := time.Now()
	m = reloadModel(&calls, &now)
	if _, cmd := press(m, "r"); cmd == nil || len(calls) != 0 {
		t.Error("r must only redraw")
	}
}

func TestReloadIgnoresTickStartedBeforePress(t *testing.T) {
	now := time.Date(2026, 12, 10, 10, 0, 0, 0, time.UTC)
	var calls []runCall
	m := reloadModel(&calls, &now)
	m.reloadKey()
	if m.reload == nil {
		t.Fatal("no pending reload")
	}
	stale := []snapshot.TickView{{Loop: "issues", Start: now.Add(-time.Second), End: now.Add(time.Second)}}
	m.reloadCheck(snapshot.Snapshot{Ticks: stale})
	if m.reload == nil {
		t.Fatal("a tick that started before the press finished the reload")
	}
}
