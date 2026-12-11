package ui

import (
	"testing"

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
		wantEvery bool
	}{
		{"wide keeps every", scs, 60, 13, true},
		{"just fits every", scs, 2 + 13 + 21, 13, true},
		{"narrow drops every", scs, 30, 13, false},
		{"very narrow shortens name", scs, 24, 8, false},
		{"tiny keeps a minimum name", scs, 10, 4, false},
		{"long name is capped", long, 80, scannerNameMax, true},
		{"short names use header width", []snapshot.ScannerView{{Name: "a"}}, 60, 4, true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			l := newScannerLayout(tt.scs, tt.w)
			if l.nameW != tt.wantNameW || l.every != tt.wantEvery {
				t.Errorf("newScannerLayout(w=%d) = nameW %d every %v, want %d %v", tt.w, l.nameW, l.every, tt.wantNameW, tt.wantEvery)
			}
			if got := len([]rune(l.cols("missing-tests", "never", "now", "24h"))); got > tt.w {
				t.Errorf("row is %d wide, box is %d", got, tt.w)
			}
		})
	}
}
