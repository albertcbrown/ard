package ui

import (
	"strings"
	"testing"
	"time"

	"github.com/charmbracelet/x/ansi"

	"github.com/albertcbrown/ard/internal/snapshot"
)

func TestRefreshLabel(t *testing.T) {
	now := time.Date(2026, 12, 13, 12, 0, 0, 0, time.UTC)
	iv := 5 * time.Minute
	ago := func(d time.Duration) time.Time { return now.Add(-d) }
	cases := []struct {
		name     string
		iv       time.Duration
		last     time.Time
		active   bool
		w        int
		ascii    bool
		want     string
		contains string
	}{
		{name: "fresh", iv: iv, last: ago(2 * time.Minute), w: 40, want: "issues ↻ 5m · 2m ago"},
		{name: "mid-tick", iv: iv, last: ago(time.Minute), active: true, w: 40, want: "issues ↻ 5m · refreshing…"},
		{name: "never", iv: iv, w: 40, want: "issues ↻ 5m · not yet"},
		{name: "stale", iv: iv, last: ago(10*time.Minute + 30*time.Second), w: 40, contains: "stale"},
		{name: "exactly 2x", iv: iv, last: ago(10 * time.Minute), w: 40, want: "issues ↻ 5m · 10m ago"},
		{name: "w20", iv: iv, last: ago(2 * time.Minute), w: 20, want: "issues ↻ 5m · 2m ago"},
		{name: "w19", iv: iv, last: ago(2 * time.Minute), w: 19, want: "↻5m · 2m"},
		{name: "w8", iv: iv, last: ago(2 * time.Minute), w: 8, want: "↻5m · 2m"},
		{name: "w7", iv: iv, last: ago(2 * time.Minute), w: 7, want: "2m"},
		{name: "w2", iv: iv, last: ago(2 * time.Minute), w: 2, want: "2m"},
		{name: "w1", iv: iv, last: ago(2 * time.Minute), w: 1, want: ""},
		{name: "w0", iv: iv, last: ago(2 * time.Minute), w: 0, want: ""},
		{name: "ascii", iv: iv, last: ago(2 * time.Minute), w: 40, ascii: true, want: "issues ~ 5m · 2m ago"},
		{name: "ascii refreshing", iv: iv, active: true, w: 40, ascii: true, want: "issues ~ 5m · refreshing..."},
		{name: "unwired", iv: 0, last: ago(2 * time.Minute), w: 40, want: "issues · 2m ago"},
		{name: "unwired short", iv: 0, last: ago(2 * time.Minute), w: 10, want: "2m"},
		{name: "hours", iv: iv, last: ago(65 * time.Minute), w: 40, contains: "1h5m ago"},
	}
	for _, c := range cases {
		got := refreshLabel(c.iv, c.last, c.active, now, c.w, c.ascii)
		if c.contains != "" {
			if !strings.Contains(got, c.contains) {
				t.Errorf("%s: %q lacks %q", c.name, got, c.contains)
			}
		} else if got != c.want {
			t.Errorf("%s: got %q want %q", c.name, got, c.want)
		}
		if c.ascii {
			for _, r := range got {
				if r > 127 && r != '·' {
					t.Errorf("%s: non-ASCII %q in %q", c.name, r, got)
				}
			}
		}
		if ansi.StringWidth(got) > c.w {
			t.Errorf("%s: %q wider than %d", c.name, got, c.w)
		}
		if c.iv == 0 && (strings.Contains(got, "↻") || strings.Contains(got, "~")) {
			t.Errorf("%s: unwired claims a refresh: %q", c.name, got)
		}
	}
}

func TestAgeText(t *testing.T) {
	for d, want := range map[time.Duration]string{12 * time.Second: "12s", 2 * time.Minute: "2m", 65 * time.Minute: "1h5m", -time.Second: "0s"} {
		if got := ageText(d); got != want {
			t.Errorf("%v: %q want %q", d, got, want)
		}
	}
}

func refreshModel(w int, v int) Model {
	s := fixed()
	s.TakenAt = time.Date(2026, 12, 13, 12, 0, 0, 0, time.UTC)
	s.OpenAsOf = s.TakenAt.Add(-2 * time.Minute)
	s.Config.Intervals = []snapshot.NamedDuration{{Name: "issues", D: 5 * time.Minute}}
	m := model(w, 30, s)
	m.view = v
	return m
}

func TestRefreshHeader(t *testing.T) {
	for _, w := range []int{80, 120, 160} {
		m := refreshModel(w, 6)
		rows := headerRows(m, w)
		if !strings.Contains(rows[1], "issues ↻ 5m · 2m ago") {
			t.Errorf("w=%d: %q", w, rows[1])
		}
		for _, r := range frameTop(m, w) {
			if ansi.StringWidth(r) != w {
				t.Errorf("w=%d: width %d", w, ansi.StringWidth(r))
			}
		}
	}
	if r := headerRows(refreshModel(50, 6), 50)[1]; !strings.Contains(r, "↻5m · 2m") {
		t.Errorf("50: %q", r)
	}
	if r := headerRows(refreshModel(39, 6), 39)[1]; strings.Contains(r, "↻") || strings.Contains(r, "2m") {
		t.Errorf("39: %q", r)
	}
	for v := 1; v <= 5; v++ {
		if r := headerRows(refreshModel(120, v), 120)[1]; strings.Contains(r, "↻") {
			t.Errorf("view %d: %q", v, r)
		}
	}
}

func TestRefreshInputs(t *testing.T) {
	m := refreshModel(120, 6)
	end := m.snap.TakenAt.Add(-30 * time.Second)
	m.snap.Ticks = []snapshot.TickView{{Loop: "issues", End: end}}
	if _, last, _ := refreshInputs(m); !last.Equal(end) {
		t.Errorf("tick end should win: %v", last)
	}
	m.snap.Ticks[0].Err = "boom"
	if _, last, _ := refreshInputs(m); !last.Equal(m.snap.OpenAsOf) {
		t.Errorf("error tick should fall back: %v", last)
	}
	m.snap.Ticks = nil
	m.snap.OpenAsOf = time.Time{}
	m.snap.Config.Intervals = nil
	if iv, last, _ := refreshInputs(m); iv != 0 || !last.IsZero() {
		t.Errorf("empty: %v %v", iv, last)
	}
	if r := headerRows(m, 120)[1]; !strings.Contains(r, "issues · not yet") {
		t.Errorf("not yet: %q", r)
	}
}
