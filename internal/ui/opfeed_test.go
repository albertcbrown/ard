package ui

import (
	"strings"
	"testing"
	"time"

	tea "charm.land/bubbletea/v2"
	"github.com/charmbracelet/x/ansi"

	"github.com/albertcbrown/ard/internal/timefmt"
)

type chanFeed chan FeedRecord

func (c chanFeed) Feed() <-chan FeedRecord { return c }

var feedT0 = time.Date(2026, 3, 4, 5, 6, 7, 0, time.UTC)

func feedModel(t *testing.T, persona bool) Model {
	t.Helper()
	old := timefmt.Current()
	timefmt.Set(timefmt.Zone{})
	t.Cleanup(func() { timefmt.Set(old) })
	m := model(80, 24, fixed()).WithOperator(persona).WithFeed(chanFeed(make(chan FeedRecord)))
	nm, _ := m.Update(tea.WindowSizeMsg{Width: 80, Height: 24})
	return nm.(Model)
}

func feed(m Model, issue int, sec int, text string) Model {
	nm, _ := m.Update(feedMsg{Time: feedT0.Add(time.Duration(sec) * time.Second), Issue: issue, Text: text})
	return nm.(Model)
}

func TestFeedBatching(t *testing.T) {
	m := feedModel(t, true)
	m = feed(m, 1342, 0, "closed out")
	if got := feedText(m.feed.lines[0], false); got != "closed out" {
		t.Fatalf("one record = %q", got)
	}
	m = feed(m, 1342, 5, "retried: x")
	m = feed(m, 1342, 10, "retried: x")
	m = feed(m, 1342, 11, "retried: x")
	m = feed(m, 1342, 12, "a")
	m = feed(m, 1342, 13, "b")
	m = feed(m, 1342, 14, "c")
	if len(m.feed.lines) != 1 {
		t.Fatalf("lines = %d", len(m.feed.lines))
	}
	l := m.feed.lines[0]
	if got, want := feedText(l, false), "7 events: closed out · retried: x ×3 · a · +2 more"; got != want {
		t.Fatalf("got %q, want %q", got, want)
	}
	if got, want := feedText(l, true), "7 events: closed out | retried: x x3 | a | +2 more"; got != want {
		t.Fatalf("ascii got %q, want %q", got, want)
	}
	// After 30 s from the first record, a new line; another issue, a new line; no issue joins no-issue.
	m = feed(m, 1342, 31, "late")
	m = feed(m, 7, 31, "other")
	m = feed(m, 0, 32, "n1")
	m = feed(m, 0, 40, "n2")
	if len(m.feed.lines) != 4 || m.feed.lines[3].records != 2 || m.feed.lines[0].records != 7 {
		t.Fatalf("lines = %+v", m.feed.lines)
	}
}

func TestFeedPaneRows(t *testing.T) {
	m := feedModel(t, true)
	m = feed(m, 1342, 0, "closed out")
	m = feed(m, 0, 60, "warn: disk\nlow")
	out := ansi.Strip(Render(m))
	if !strings.Contains(out, "05:06  #1342  closed out") || !strings.Contains(out, "05:07  warn: disk") {
		t.Fatalf("pane:\n%s", out)
	}
	// Without a persona the dock shows its hint instead.
	out = ansi.Strip(Render(feed(feedModel(t, false), 1, 0, "closed out")))
	if strings.Contains(out, "closed out") || !strings.Contains(out, "ard init") {
		t.Fatalf("pane without persona:\n%s", out)
	}
}

func TestFeedWrapsWithHangingIndent(t *testing.T) {
	m := feedModel(t, true)
	m = feed(m, 5, 0, strings.Repeat("word ", 30))
	rows := m.feedRows(40)
	if len(rows) < 2 {
		t.Fatalf("rows = %q", rows)
	}
	if got := ansi.Strip(rows[1]); !strings.HasPrefix(got, strings.Repeat(" ", len("05:06  #5  "))+"word") {
		t.Fatalf("no hanging indent: %q", got)
	}
}

func TestFeedJoinsEarlierRecord(t *testing.T) {
	m := feedModel(t, true)
	m = feed(m, 7, 10, "needs-human added")
	m = feed(m, 7, 8, "failed: x")
	if len(m.feed.lines) != 1 || m.feed.lines[0].records != 2 {
		t.Fatalf("lines = %+v", m.feed.lines)
	}
	if !m.feed.lines[0].first.Equal(feedT0.Add(8 * time.Second)) {
		t.Fatalf("first = %v", m.feed.lines[0].first)
	}
}
