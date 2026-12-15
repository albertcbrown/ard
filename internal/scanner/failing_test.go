package scanner

import (
	"bytes"
	"errors"
	"log/slog"
	"strings"
	"testing"
	"time"

	"github.com/albertcbrown/ard/internal/github"
)

type step struct {
	outcome string
	err     error
}

func TestTrackFailure(t *testing.T) {
	boom := errors.New("scanner lts: scan: prepare scan: docker build: exit status 1\nsecond line")
	cases := []struct {
		name               string
		steps              []step
		count              int
		failing, recovered int
		lastErr            string
		hasLastOK          bool
	}{
		{"error twice", []step{{OutcomeError, boom}, {OutcomeError, boom}}, 2, 1, 0, "scanner lts: scan: prepare scan: docker build: exit status 1", false},
		{"error three times logs once", []step{{OutcomeError, boom}, {OutcomeError, boom}, {OutcomeError, boom}}, 3, 1, 0, "scanner lts: scan: prepare scan: docker build: exit status 1", false},
		{"one error is quiet", []step{{OutcomeError, boom}}, 1, 0, 0, "scanner lts: scan: prepare scan: docker build: exit status 1", false},
		{"recovers", []step{{OutcomeError, boom}, {OutcomeError, boom}, {OutcomeOK, nil}}, 0, 1, 1, "scanner lts: scan: prepare scan: docker build: exit status 1", true},
		{"recovery below threshold is quiet", []step{{OutcomeError, boom}, {OutcomeOK, nil}}, 0, 0, 0, "scanner lts: scan: prepare scan: docker build: exit status 1", true},
		{"skipped run leaves count", []step{{OutcomeError, boom}, {OutcomeSkipped, nil}, {OutcomeError, boom}}, 2, 1, 0, "scanner lts: scan: prepare scan: docker build: exit status 1", false},
		{"scan_failed is not an error", []step{{OutcomeError, boom}, {OutcomeScanFailed, nil}, {OutcomeError, boom}}, 2, 1, 0, "scanner lts: scan: prepare scan: docker build: exit status 1", false},
		{"ok twice is quiet", []step{{OutcomeOK, nil}, {OutcomeOK, nil}}, 0, 0, 0, "", true},
		{"failing again after recovery logs again", []step{{OutcomeError, boom}, {OutcomeError, boom}, {OutcomeOK, nil}, {OutcomeError, boom}, {OutcomeError, boom}}, 2, 2, 1, "scanner lts: scan: prepare scan: docker build: exit status 1", true},
		{"long error is capped and stripped", []step{{OutcomeError, errors.New("x\x1b[31m" + strings.Repeat("y", 500))}}, 1, 0, 0, "x[31m" + strings.Repeat("y", 195), false},
		{"nil error gets a placeholder", []step{{OutcomeError, nil}}, 1, 0, 0, "scanner run failed", false},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			h := newHarness(t, nil)
			var buf bytes.Buffer
			h.p.Log = slog.New(slog.NewTextHandler(&buf, nil))
			for _, s := range c.steps {
				h.p.trackFailure(h.ctx, h.db, "lts", s.outcome, s.err)
			}
			got := ReadHealth(h.ctx, h.db)
			if got.Failing != c.count || got.LastError != c.lastErr || got.LastOK.IsZero() == c.hasLastOK {
				t.Errorf("health = %+v, want count %d err %q lastOK %v", got, c.count, c.lastErr, c.hasLastOK)
			}
			if n := strings.Count(buf.String(), "scanner.failing "); n != c.failing {
				t.Errorf("scanner.failing logged %d times, want %d\n%s", n, c.failing, buf.String())
			}
			if n := strings.Count(buf.String(), "scanner.recovered"); n != c.recovered {
				t.Errorf("scanner.recovered logged %d times, want %d\n%s", n, c.recovered, buf.String())
			}
		})
	}
}

func TestTrackFailureIndependentScanners(t *testing.T) {
	h := newHarness(t, nil)
	h.p.trackFailure(h.ctx, h.db, "a", OutcomeError, errors.New("x"))
	if got := ReadHealth(h.ctx, h.db); got.Failing != 1 {
		t.Fatalf("got %+v", got)
	}
	// A second scanner has its own database.
	other := newHarness(t, nil)
	if got := ReadHealth(other.ctx, other.db); got.Failing != 0 {
		t.Fatalf("other scanner: %+v", got)
	}
}

// A daily scanner that fails once per run builds the count across ticks, and
// no GitHub comment or issue is created.
func TestPipelineErrorCountsAcrossRuns(t *testing.T) {
	h := newHarness(t, nil)
	var buf bytes.Buffer
	h.p.Log = slog.New(slog.NewTextHandler(&buf, nil))
	e := errors.New("prepare scan: docker build: exit status 1\nmore")
	h.eng.errs = []error{e, e, e}
	for i := 1; i <= 3; i++ {
		res, _ := h.run()
		if res.Outcome != OutcomeError {
			t.Fatalf("run %d outcome = %q", i, res.Outcome)
		}
		h.clock = h.clock.Add(24 * time.Hour)
		if got := ReadHealth(h.ctx, h.db); got.Failing != i || !strings.HasPrefix(got.LastError, "scanner ") || strings.Contains(got.LastError, "\n") {
			t.Fatalf("run %d: health %+v", i, got)
		}
	}
	if n := strings.Count(buf.String(), "scanner.failing "); n != 1 {
		t.Errorf("scanner.failing logged %d times", n)
	}
	if is, _ := h.gh.ListIssues(h.ctx, github.ListIssuesOpts{}); len(is) != 0 {
		t.Errorf("issues opened: %d", len(is))
	}
}
