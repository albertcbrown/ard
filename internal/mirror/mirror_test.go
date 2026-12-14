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
