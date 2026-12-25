package servecmd

import (
	"context"
	"io"
	"log/slog"
	"strings"
	"testing"

	"github.com/albertcbrown/ard/internal/hoststat"
	"github.com/albertcbrown/ard/internal/labels"
	"github.com/albertcbrown/ard/internal/mirror"
	"github.com/albertcbrown/ard/internal/pool"
)

func TestHasARDLabel(t *testing.T) {
	for _, c := range []struct {
		name string
		in   []string
		want bool
	}{
		{"nil", nil, false},
		{"unrelated", []string{"bug"}, false},
		{"ard label", []string{"ard:triage:lead:request"}, true},
		{"case-insensitive", []string{"bug", "ARD:x"}, true},
		{"prefix only", []string{"xard:y"}, false},
	} {
		t.Run(c.name, func(t *testing.T) {
			if got := hasARDLabel(c.in); got != c.want {
				t.Errorf("hasARDLabel(%q) = %v, want %v", c.in, got, c.want)
			}
		})
	}
}

func TestWantPRDetail(t *testing.T) {
	review := labels.Name(labels.StageReview, "reviewer", labels.StateRequest)
	worker := labels.Name(labels.StageWorker, "engineer", labels.StateRequest)
	for _, c := range []struct {
		name string
		it   mirror.Item
		want bool
	}{
		{"worker branch", mirror.Item{HeadRef: "worker/engineer-12-fix-thing"}, true},
		{"plain branch", mirror.Item{HeadRef: "feature/x"}, false},
		{"reviewer label", mirror.Item{HeadRef: "feature/x", Labels: []string{review}}, true},
		{"worker label only", mirror.Item{HeadRef: "feature/x", Labels: []string{worker, "bug"}}, false},
		{"malformed label", mirror.Item{HeadRef: "feature/x", Labels: []string{"ard:"}}, false},
		{"worker branch without number", mirror.Item{HeadRef: "worker/foo"}, false},
	} {
		t.Run(c.name, func(t *testing.T) {
			if got := wantPRDetail(c.it); got != c.want {
				t.Errorf("wantPRDetail = %v, want %v", got, c.want)
			}
		})
	}
}

type lowProbe struct{ free uint64 }

func (lowProbe) CPUPercent(context.Context) (float64, error) { return 0, nil }
func (lowProbe) Mem(context.Context) (uint64, uint64, error) { return 0, 0, nil }
func (p lowProbe) Disk(context.Context, string) (uint64, uint64, uint64, error) {
	return p.free, 1 << 40, 1, nil
}

func TestWiringDiskDenied(t *testing.T) {
	if denied, why := (&wiring{}).diskDenied(pool.Candidate{}); denied || why != "" {
		t.Errorf("nil gate = (%v, %q), want (false, \"\")", denied, why)
	}
	log := slog.New(slog.NewTextHandler(io.Discard, nil))
	w := &wiring{disk: hoststat.NewDiskGate(lowProbe{free: 1 << 20}, []string{"/x"}, nil, log)}
	denied, why := w.diskDenied(pool.Candidate{})
	if !denied || !strings.HasPrefix(why, "disk low:") {
		t.Errorf("low gate = (%v, %q), want (true, \"disk low: ...\")", denied, why)
	}
}
