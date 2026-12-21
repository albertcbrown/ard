package scanner

import (
	"context"
	"errors"
	"strings"
	"testing"
	"time"

	"github.com/albertcbrown/ard/internal/state/scannerdb"
)

func seedFinding(fp string, issue int, st scannerdb.Status) scannerdb.Finding {
	ts := time.Date(2026, 5, 1, 12, 0, 0, 0, time.UTC)
	return scannerdb.Finding{Fingerprint: fp, Issue: issue, Status: st, Severity: "low", Group: "g", FirstSeen: ts, LastSeen: ts, LastSHA: "sha-1"}
}

func TestSyntheticOpen(t *testing.T) {
	open, gone, fixed := scannerdb.StatusOpen, scannerdb.StatusGone, scannerdb.StatusFixed
	tests := []struct {
		name string
		rows []scannerdb.Finding
		want int
	}{
		{"empty", nil, 0},
		{"distinct issues", []scannerdb.Finding{
			seedFinding("a", -1, open), seedFinding("b", -1, open), seedFinding("c", -2, gone)}, 2},
		{"fixed not counted", []scannerdb.Finding{seedFinding("a", -3, fixed)}, 0},
		{"real issue not counted", []scannerdb.Finding{seedFinding("a", 7, open)}, 0},
		{"mix", []scannerdb.Finding{
			seedFinding("a", -1, open), seedFinding("b", -2, fixed), seedFinding("c", 9, open), seedFinding("d", -4, gone)}, 2},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			ctx := tctx(t)
			db, err := scannerdb.Open(ctx, t.TempDir(), "cve", scannerdb.Options{})
			if err != nil {
				t.Fatal(err)
			}
			t.Cleanup(func() {
				if err := db.Close(); err != nil {
					t.Errorf("close db: %v", err)
				}
			})
			if err := db.Replace(ctx, tc.rows, nil); err != nil {
				t.Fatal(err)
			}
			got, err := SyntheticOpen(ctx, db)
			if err != nil {
				t.Fatal(err)
			}
			if got != tc.want {
				t.Errorf("SyntheticOpen = %d, want %d", got, tc.want)
			}
		})
	}
}

type errStore struct {
	Store
	findings, sups error
}

func (s errStore) Findings(ctx context.Context) ([]scannerdb.Finding, error) {
	if s.findings != nil {
		return nil, s.findings
	}
	return s.Store.Findings(ctx)
}

func (s errStore) Suppressions(ctx context.Context) ([]scannerdb.Suppression, error) {
	if s.sups != nil {
		return nil, s.sups
	}
	return s.Store.Suppressions(ctx)
}

func TestSyntheticOpenStoreError(t *testing.T) {
	boom := errors.New("boom")
	for name, es := range map[string]errStore{
		"findings":     {findings: boom},
		"suppressions": {sups: boom},
	} {
		t.Run(name, func(t *testing.T) {
			ctx := tctx(t)
			db, err := scannerdb.Open(ctx, t.TempDir(), "cve", scannerdb.Options{})
			if err != nil {
				t.Fatal(err)
			}
			t.Cleanup(func() {
				if err := db.Close(); err != nil {
					t.Errorf("close db: %v", err)
				}
			})
			es.Store = db
			got, err := SyntheticOpen(ctx, es)
			if got != 0 || !errors.Is(err, boom) {
				t.Errorf("SyntheticOpen = %d, %v; want 0, boom", got, err)
			}
		})
	}
}

func TestFirstLine(t *testing.T) {
	tests := []struct{ name, in, want string }{
		{"empty", "", ""},
		{"trim and first line", "  a\nb  ", "a"},
		{"crlf", "a\r\nb", "a"},
		{"control chars", "a\x07b\x7f", "ab"},
		{"rune cap", strings.Repeat("é", 300), strings.Repeat("é", 200)},
		{"plain", "only", "only"},
		{"whitespace", " \t\n ", ""},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			if got := FirstLine(tc.in); got != tc.want {
				t.Errorf("FirstLine(%q) = %q, want %q", tc.in, got, tc.want)
			}
		})
	}
}
