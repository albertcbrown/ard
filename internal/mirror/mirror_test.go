package mirror

import (
	"strings"
	"sync"
	"testing"
	"time"
	"unicode/utf8"

	"github.com/albertcbrown/ard/internal/github"
)

var t0 = time.Date(2026, 12, 1, 12, 0, 0, 0, time.UTC)

func issue(n int, state github.State, upd time.Time) github.Issue {
	return github.Issue{Number: n, Title: "t", State: state, UpdatedAt: upd, Labels: []string{"ard:waiting"}}
}

func TestCutBodyRuneBoundary(t *testing.T) {
	body := strings.Repeat("é", MaxBodyBytes) // 2 bytes each
	got := CutBody(body)
	if len(got) > MaxBodyBytes || !utf8.ValidString(got) {
		t.Fatalf("len=%d valid=%v", len(got), utf8.ValidString(got))
	}
	if short := CutBody("hi"); short != "hi" {
		t.Fatalf("short body changed: %q", short)
	}
	m := New(nil)
	m.Apply([]github.Issue{{Number: 1, Body: body, State: github.StateOpen}}, t0)
	if it, _ := m.Get(1); len(it.Body) > MaxBodyBytes {
		t.Fatalf("stored body %d bytes", len(it.Body))
	}
}

func TestClosedKeptSevenDays(t *testing.T) {
	m := New(nil)
	closed := t0
	is := issue(1, github.StateClosed, closed)
	is.ClosedAt = &closed
	m.Apply([]github.Issue{is}, t0)
	m.Apply(nil, t0.Add(ClosedKeep-time.Hour))
	if len(m.Closed()) != 1 {
		t.Fatal("closed item pruned at 6d23h")
	}
	m.Apply(nil, t0.Add(ClosedKeep+time.Minute))
	if len(m.Closed()) != 0 {
		t.Fatal("closed item kept past 7d")
	}
}

func TestReplaceDropsAbsent(t *testing.T) {
	m := New(nil)
	m.Apply([]github.Issue{issue(1, github.StateOpen, t0), issue(2, github.StateOpen, t0)}, t0)
	m.SetBlockers(1, []Edge{{Number: 5}})
	m.Replace([]github.Issue{issue(1, github.StateOpen, t0.Add(time.Minute))}, t0)
	if _, ok := m.Get(2); ok {
		t.Fatal("absent item kept")
	}
	if it, _ := m.Get(1); len(it.BlockedBy) != 1 {
		t.Fatal("blockers lost on upsert")
	}
}

func TestLoadedAndLastPoll(t *testing.T) {
	m := New(nil)
	if m.Loaded() || !m.LastPoll().IsZero() {
		t.Fatal("new mirror not empty")
	}
	m.MarkLoaded()
	m.MarkPoll(t0)
	if !m.Loaded() || !m.LastPoll().Equal(t0) {
		t.Fatal("marks not recorded")
	}
}

func TestReadersConcurrent(t *testing.T) {
	m := New(nil)
	var wg sync.WaitGroup
	for i := 0; i < 4; i++ {
		wg.Add(2)
		go func() {
			defer wg.Done()
			for j := 0; j < 200; j++ {
				m.Apply([]github.Issue{issue(j%10+1, github.StateOpen, t0)}, t0)
				m.SetBlockers(j%10+1, []Edge{{Number: j}})
			}
		}()
		go func() {
			defer wg.Done()
			for j := 0; j < 200; j++ {
				_ = m.Open()
				_, _ = m.Get(j%10 + 1)
				_ = m.LastPoll()
			}
		}()
	}
	wg.Wait()
}

func TestWriteThroughAPI(t *testing.T) {
	m := New(func() time.Time { return t0 })
	m.Apply([]github.Issue{issue(1, github.StateOpen, t0)}, t0)
	m.AddLabels(1, "ard:waiting", "ard:p0")
	m.AddLabels(99, "x") // absent: no-op
	m.RemoveLabel(1, "ard:waiting")
	m.RemoveLabel(1, "nope")
	if it, _ := m.Get(1); len(it.Labels) != 1 || it.Labels[0] != "ard:p0" {
		t.Fatalf("labels=%v", it.Labels)
	}
	m.SetState(1, "closed", "completed", time.Time{})
	if it, _ := m.Get(1); it.State != "closed" || it.StateReason != "completed" || !it.ClosedAt.Equal(t0) {
		t.Fatalf("closed=%+v", it)
	}
	m.SetState(1, "open", "", time.Time{})
	if it, _ := m.Get(1); it.State != "open" || it.StateReason != "" || !it.ClosedAt.IsZero() {
		t.Fatalf("reopened=%+v", it)
	}
	m.AddBlocker(1, Edge{Number: 5})
	m.AddBlocker(1, Edge{Number: 5})
	if it, _ := m.Get(1); len(it.BlockedBy) != 1 {
		t.Fatalf("edges=%v", it.BlockedBy)
	}
	m.SetUpdatedAt(1, t0.Add(-time.Hour))
	if it, _ := m.Get(1); !it.UpdatedAt.Equal(t0) {
		t.Fatal("updated_at moved back")
	}
	m.SetUpdatedAt(1, t0.Add(time.Hour))
	if it, _ := m.Get(1); !it.UpdatedAt.Equal(t0.Add(time.Hour)) {
		t.Fatal("updated_at did not move forward")
	}
}

func TestApplyIgnoresOlderOrEqual(t *testing.T) {
	m := New(nil)
	m.Apply([]github.Issue{issue(1, github.StateOpen, t0)}, t0)
	m.AddLabels(1, "ard:approved")
	m.Apply([]github.Issue{issue(1, github.StateOpen, t0)}, t0)
	m.Apply([]github.Issue{issue(1, github.StateOpen, t0.Add(-time.Minute))}, t0)
	if it, _ := m.Get(1); !hasString(it.Labels, "ard:approved") {
		t.Fatalf("write reverted: %v", it.Labels)
	}
	m.Replace([]github.Issue{issue(1, github.StateOpen, t0)}, t0)
	if it, ok := m.Get(1); !ok || !hasString(it.Labels, "ard:approved") {
		t.Fatalf("replace dropped or reverted: %v %v", ok, it.Labels)
	}
	m.Apply([]github.Issue{issue(1, github.StateOpen, t0.Add(time.Minute))}, t0)
	if it, _ := m.Get(1); hasString(it.Labels, "ard:approved") {
		t.Fatalf("newer data did not win: %v", it.Labels)
	}
}
