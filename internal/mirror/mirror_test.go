package mirror

import (
	"reflect"
	"slices"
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
	m.RemoveBlocker(1, Edge{Number: 6}) // absent: nothing
	m.RemoveBlocker(9, Edge{Number: 5}) // unknown item: nothing
	if it, _ := m.Get(1); len(it.BlockedBy) != 1 {
		t.Fatalf("edges = %+v", it.BlockedBy)
	}
	m.RemoveBlocker(1, Edge{Number: 5})
	if it, _ := m.Get(1); len(it.BlockedBy) != 0 {
		t.Fatalf("edges after remove = %+v", it.BlockedBy)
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

func TestCandidates(t *testing.T) {
	mk := func(n int, pr bool, lbls ...string) github.Issue {
		return github.Issue{Number: n, IsPR: pr, State: github.StateOpen, UpdatedAt: t0, Labels: lbls}
	}
	items := []github.Issue{
		mk(1, false, "req"),
		mk(2, false, "req", "ard:p3"),
		mk(3, false, "req", "ard:p0"),
		mk(4, false, "req", "ard:hold"),
		mk(5, true, "req"),
		mk(6, false, "req", "ard:p1"),
		mk(7, false, "other"),
		mk(8, false, "req", "ard:p0"),
	}
	closed := mk(9, false, "req", "ard:p0")
	closed.State = github.StateClosed
	items = append(items, closed)
	m := New(nil)
	m.Apply(items, t0)
	f := Filter{Has: []string{"req"}, Without: []string{"ard:hold"}}
	if got := m.Candidates(f); len(got) != 0 {
		t.Fatalf("a mirror that has not loaded returned %d items", len(got))
	}
	m.MarkLoaded()
	var got []int
	for _, it := range m.Candidates(f) {
		got = append(got, it.Number)
	}
	if want := []int{3, 8, 6, 1, 2}; !slices.Equal(got, want) {
		t.Errorf("issues = %v, want %v (P0, P1, P2, P3; oldest first; no PR, hold or closed)", got, want)
	}
	f.PR = true
	if got := m.Candidates(f); len(got) != 1 || got[0].Number != 5 {
		t.Errorf("PRs = %v, want [5]", got)
	}
}

func TestDrop(t *testing.T) {
	m := New(nil)
	m.Apply([]github.Issue{issue(1, github.StateOpen, t0), issue(2, github.StateOpen, t0)}, t0)
	m.Drop(1)
	if _, ok := m.Get(1); ok {
		t.Fatal("dropped item still present")
	}
	if _, ok := m.Get(2); !ok {
		t.Fatal("other item lost")
	}
	if open := m.Open(); len(open) != 1 || open[0].Number != 2 {
		t.Fatalf("open=%+v", open)
	}
	m.Drop(99) // absent: no-op
	if open := m.Open(); len(open) != 1 {
		t.Fatalf("open after absent drop=%+v", open)
	}
}

func TestItemIssueRoundTrip(t *testing.T) {
	closed := t0.Add(2 * time.Hour)
	in := github.Issue{
		Number: 4, Title: "t", Author: "a", Body: "b", State: github.StateClosed,
		StateReason: github.ReasonCompleted, Labels: []string{"x"}, Assignees: []string{"y"},
		CreatedAt: t0, UpdatedAt: t0.Add(time.Hour), ClosedAt: &closed,
	}
	m := New(nil)
	m.Apply([]github.Issue{in, issue(5, github.StateOpen, t0)}, t0)
	it, _ := m.Get(4)
	if got := it.Issue(); !reflect.DeepEqual(got, in) {
		t.Errorf("round trip = %+v, want %+v", got, in)
	}
	it5, _ := m.Get(5)
	if it5.Issue().ClosedAt != nil {
		t.Error("ClosedAt set for an open item")
	}
}

func TestAll(t *testing.T) {
	m := New(nil)
	m.Apply([]github.Issue{
		issue(3, github.StateOpen, t0), issue(1, github.StateClosed, t0),
		{Number: 2, IsPR: true, State: github.StateOpen, UpdatedAt: t0},
	}, t0)
	got := m.All()
	if len(got) != 2 || got[0].Number != 1 || got[1].Number != 3 {
		t.Fatalf("All = %+v", got)
	}
	got[0].Labels[0] = "changed"
	if it, _ := m.Get(1); it.Labels[0] == "changed" {
		t.Error("All returned a shared slice")
	}
}
