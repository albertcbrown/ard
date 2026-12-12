package ui

import (
	"fmt"
	"strings"
	"testing"
	"time"

	"github.com/charmbracelet/x/ansi"

	"github.com/albertcbrown/ard/internal/budget"
	"github.com/albertcbrown/ard/internal/snapshot"
)

func limFixture(f func(s *snapshot.Snapshot)) Model {
	s := dashIdle()
	s.Limits.Windows[0].ResetsAt = s.TakenAt.Add(2*time.Hour + 5*time.Minute)
	f(&s)
	m := dashModel(120, 40, s)
	m.now = func() time.Time { return s.TakenAt }
	return m
}

func limText(m Model, w, h int) string {
	rows, _ := limitRows(m, glyphSet(false), w, h)
	return ansi.Strip(strings.Join(rows, "\n"))
}

func TestLimitRowsFit(t *testing.T) {
	fixtures := map[string]func(s *snapshot.Snapshot){
		"oauth": func(s *snapshot.Snapshot) {},
		"four windows": func(s *snapshot.Snapshot) {
			s.Limits.Windows = append(s.Limits.Windows,
				snapshot.WindowView{Window: "seven_day_opus", Utilization: 0.62, Status: "allowed_warning", ResetsAt: s.TakenAt.Add(72 * time.Hour)},
				snapshot.WindowView{Window: "some_very_long_window_name", Utilization: 0.1, Status: "weird_status_word"})
		},
		"api key": func(s *snapshot.Snapshot) {
			s.Limits.Windows = nil
			s.Config.AuthInUse = "ANTHROPIC_API_KEY"
		},
		"no reading": func(s *snapshot.Snapshot) { s.Limits.Windows = nil },
		"unpriced partial": func(s *snapshot.Snapshot) {
			s.Spend.Last24h = snapshot.SpendPeriod{USD: 4, Unpriced: 2, Any: true}
			s.Spend.Since30d = time.Date(2026, 1, 2, 12, 0, 0, 0, time.UTC) // Jan 2 in the pinned PST zone too
		},
		"capped": func(s *snapshot.Snapshot) { s.Spend.CappedNow = []budget.Cap{{Scope: "repo"}} },
		"paused": func(s *snapshot.Snapshot) {
			s.Paused = []snapshot.PausedETA{
				{Kind: snapshot.PausedLimit, Family: "opus", At: s.TakenAt.Add(time.Hour)},
				{Kind: snapshot.PausedBudget, Role: "engineer", At: s.TakenAt.Add(2 * time.Hour)}}
		},
	}
	for name, f := range fixtures {
		for _, w := range []int{26, 41, 52} {
			for _, h := range []int{6, 10, 16, 23} {
				t.Run(fmt.Sprintf("%s/%dx%d", name, w, h), func(t *testing.T) {
					m := limFixture(f)
					rows, _ := limitRows(m, glyphSet(false), w, h)
					if len(rows) > h {
						t.Errorf("%d rows for height %d", len(rows), h)
					}
					for _, r := range rows {
						if n := ansi.StringWidth(r); n > w {
							t.Errorf("row %q is %d wide, box %d", ansi.Strip(r), n, w)
						}
					}
				})
			}
		}
	}
}

func TestLimitRowsContent(t *testing.T) {
	has := func(name string, m Model, w, h int, wants ...string) {
		t.Helper()
		got := limText(m, w, h)
		for _, want := range wants {
			if !strings.Contains(got, want) {
				t.Errorf("%s: missing %q in\n%s", name, want, got)
			}
		}
	}
	base := limFixture(func(s *snapshot.Snapshot) {})
	has("oauth S", base, 26, 6, "5h", "2h 5m", "wk", "8h 0m", "sess", "24h", "$4.10", "7d", "$61.75")
	has("oauth M", base, 41, 16, "5-hour", "weekly", "last 24h", "last 30d", "$61.75")
	has("oauth L", base, 52, 10, "5-hour", "ok", "session", "$18.20")
	has("api key", limFixture(func(s *snapshot.Snapshot) { s.Limits.Windows = nil; s.Config.AuthMode = "apikey" }), 26, 6, "n/a (API key)")
	has("no reading", limFixture(func(s *snapshot.Snapshot) { s.Limits.Windows = nil }), 26, 6, "no reading yet")
	has("past", limFixture(func(s *snapshot.Snapshot) { s.Limits.Windows[0].ResetsAt = s.TakenAt.Add(-time.Hour) }), 26, 6, "reset")
	has("zero reset", limFixture(func(s *snapshot.Snapshot) { s.Limits.Windows[1].ResetsAt = time.Time{} }), 41, 16, "weekly")
	has("no spend", limFixture(func(s *snapshot.Snapshot) { s.Spend.Last30d = snapshot.SpendPeriod{} }), 41, 16, "last 30d")
	has("unpriced", limFixture(func(s *snapshot.Snapshot) {
		s.Spend.Last24h = snapshot.SpendPeriod{USD: 4, Unpriced: 2, Any: true}
		s.Spend.Since30d = time.Date(2026, 1, 2, 12, 0, 0, 0, time.UTC) // Jan 2 in the pinned PST zone too
	}), 52, 23, "$4.00+", "2 steps unpriced (not in totals)", "30d*", "since Jan 2")
	has("four windows", limFixture(func(s *snapshot.Snapshot) {
		s.Limits.Windows = append(s.Limits.Windows, snapshot.WindowView{Window: "seven_day_opus", Utilization: 0.5, Status: "allowed"})
	}), 26, 6, "+1 window")
	pm := limFixture(func(s *snapshot.Snapshot) {
		s.Paused = []snapshot.PausedETA{{Kind: snapshot.PausedLimit, Family: "opus", At: s.TakenAt.Add(time.Hour)}}
	})
	has("paused", pm, 52, 23, "resumes in 1h 0m")
	if rows, n := limitRows(pm, glyphSet(false), 26, 5); n != 1 || strings.Contains(ansi.Strip(strings.Join(rows, "")), "opus") {
		t.Errorf("paused count = %d rows %v; want title count and no detail", n, rows)
	}
}

func TestLimitCountdownTicks(t *testing.T) {
	m := limFixture(func(s *snapshot.Snapshot) {})
	a := limText(m, 41, 16)
	base := m.clock()
	m.now = func() time.Time { return base.Add(time.Second) }
	b := limText(m, 41, 16)
	if !strings.Contains(a, "2h 5m") || !strings.Contains(b, "2h 4m") {
		t.Errorf("countdown did not tick:\n%s\n%s", a, b)
	}
}
