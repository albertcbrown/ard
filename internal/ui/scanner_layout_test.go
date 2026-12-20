package ui

import (
	"fmt"
	"strings"
	"testing"
	"time"

	"github.com/charmbracelet/x/ansi"

	"github.com/albertcbrown/ard/internal/snapshot"
)

func TestScannerLayout(t *testing.T) {
	scs := []snapshot.ScannerView{{Name: "cve"}, {Name: "missing-tests"}}
	long := []snapshot.ScannerView{{Name: "a-very-long-scanner-name-indeed"}}
	tests := []struct {
		name      string
		scs       []snapshot.ScannerView
		w         int
		wantNameW int
		wantOpen  bool
		wantEvery bool
	}{
		{"wide keeps open and every", scs, 60, 13, true, true},
		{"just fits every", scs, 2 + 13 + 28, 13, true, true},
		{"every goes first", scs, 2 + 13 + 28 - 1, 13, true, false},
		{"just fits open", scs, 2 + 13 + 21, 13, true, false},
		{"open goes second", scs, 2 + 13 + 21 - 1, 13, false, false},
		{"very narrow shortens name", scs, 24, 8, false, false},
		{"tiny keeps a minimum name", scs, 10, 4, false, false},
		{"long name is capped", long, 80, scannerNameMax, true, true},
		{"short names use header width", []snapshot.ScannerView{{Name: "a"}}, 60, 4, true, true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			l := newScannerLayout(tt.scs, tt.w)
			if l.nameW != tt.wantNameW || l.open != tt.wantOpen || l.every != tt.wantEvery {
				t.Errorf("newScannerLayout(w=%d) = nameW %d open %v every %v, want %d %v %v", tt.w, l.nameW, l.open, l.every, tt.wantNameW, tt.wantOpen, tt.wantEvery)
			}
			if got := len([]rune(l.cols("missing-tests", "20/20", "never", "now", "24h"))); got > tt.w {
				t.Errorf("row is %d wide, box is %d", got, tt.w)
			}
		})
	}
}

func TestScannerRowHeldMarker(t *testing.T) {
	now := time.Date(2026, 12, 10, 12, 0, 0, 0, time.UTC)
	for _, tt := range []struct {
		name, outcome string
		w             int
		want          string
		wantOpen      string
	}{
		{"full at 80", "dropped_backpressure", 24, "full", ""},
		{"full at 120", "dropped_backpressure", 52, "full", "5/5"},
		{"cap", "dropped_global_cap", 52, "cap", "2/5"},
		{"ok clears", "ok", 52, "7h", ""},
	} {
		t.Run(tt.name, func(t *testing.T) {
			open := 5
			if tt.wantOpen == "2/5" {
				open = 2
			}
			sc := snapshot.ScannerView{Name: "missing-tests", Every: 24 * time.Hour, LastRun: now.Add(-7 * time.Hour),
				NextDue: now, LastOutcome: tt.outcome, MaxOpen: 5, Open: open}
			l := newScannerLayout([]snapshot.ScannerView{sc}, tt.w)
			row := ansi.Strip(scannerRow(sc, now, l))
			if !strings.Contains(row, tt.want) {
				t.Errorf("row %q lacks %q", row, tt.want)
			}
			if tt.wantOpen != "" && !strings.Contains(row, tt.wantOpen) {
				t.Errorf("row %q lacks open %q", row, tt.wantOpen)
			}
			if tt.wantOpen == "" && tt.w < 30 && strings.Contains(row, "/5") {
				t.Errorf("row %q shows open at a narrow width", row)
			}
			if got := ansi.StringWidth(row); got > tt.w {
				t.Errorf("row is %d wide, box is %d", got, tt.w)
			}
		})
	}
	// An ok run after a held one shows no marker.
	sc := snapshot.ScannerView{Name: "cve", LastRun: now.Add(-time.Hour), LastOutcome: "ok", MaxOpen: 5}
	if row := ansi.Strip(scannerRow(sc, now, newScannerLayout([]snapshot.ScannerView{sc}, 52))); strings.Contains(row, "full") {
		t.Errorf("row %q still marked", row)
	}
}

func TestDashboardHeldGoldens(t *testing.T) {
	for _, sz := range [][2]int{{120, 40}, {80, 24}} {
		s := runNowSnap()
		t0 := s.TakenAt
		var scanTicks []snapshot.TickView
		for _, k := range s.Ticks {
			if k.Loop == scannersLoop {
				scanTicks = append(scanTicks, k)
			}
		}
		s.Ticks = scanTicks // keep the box short enough to show every scanner row
		s.Scanners = []snapshot.ScannerView{
			{Name: "cve", Every: 6 * time.Hour, LastRun: t0.Add(-7 * time.Hour), NextDue: t0.Add(-time.Hour), MaxOpen: 5, Open: 5, LastOutcome: "dropped_backpressure"},
			{Name: "lts", Every: 7 * 24 * time.Hour, LastRun: t0.Add(-3 * time.Hour), NextDue: t0.Add(4 * 24 * time.Hour), MaxOpen: 5, Open: 2, LastOutcome: "ok"},
			{Name: "missing-tests", Every: 24 * time.Hour, LastRun: t0.Add(-5 * time.Hour), NextDue: t0.Add(2 * time.Hour), MaxOpen: 20, Open: 20, LastOutcome: "dropped_global_cap"},
			{Name: "trufflehog", Every: 24 * time.Hour, LastRun: t0.Add(-11 * time.Hour), NextDue: t0.Add(13 * time.Hour), MaxOpen: 5, LastOutcome: "ok"},
		}
		m := dashModel(sz[0], sz[1], s)
		m.focus = boxTick
		out := Render(m)
		plain := ansi.Strip(out)
		if !strings.Contains(plain, "full") || !strings.Contains(plain, "cap") {
			t.Errorf("%v: no full/cap marker:\n%s", sz, plain)
		}
		goldenFile(t, fmt.Sprintf("dashboard-scanner-held-%dx%d", sz[0], sz[1]), out)
	}
}

func TestScannerRowOpenEdgeCases(t *testing.T) {
	now := time.Date(2026, 12, 10, 12, 0, 0, 0, time.UTC)
	for _, tt := range []struct {
		name          string
		max, open     int
		want, wantNot string
	}{
		{"zero max_open", 0, 3, " - ", "/"},
		{"huge max_open is cut", 1234567890, 1234567890, "…", ""},
		{"open above max_open", 5, 7, "7/5", ""},
	} {
		t.Run(tt.name, func(t *testing.T) {
			sc := snapshot.ScannerView{Name: "cve", Every: time.Hour, LastRun: now.Add(-time.Hour), NextDue: now, LastOutcome: "ok", MaxOpen: tt.max, Open: tt.open}
			l := newScannerLayout([]snapshot.ScannerView{sc}, 80)
			row := ansi.Strip(scannerRow(sc, now, l))
			if !strings.Contains(row, tt.want) || (tt.wantNot != "" && strings.Contains(row, tt.wantNot)) {
				t.Errorf("row %q: want %q, not %q", row, tt.want, tt.wantNot)
			}
			if got := ansi.StringWidth(row); got > 80 {
				t.Errorf("row is %d wide", got)
			}
		})
	}
}
