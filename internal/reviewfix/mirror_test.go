package reviewfix

import (
	"context"
	"testing"
	"time"

	"github.com/albertcbrown/ard/internal/github"
	"github.com/albertcbrown/ard/internal/labels"
	"github.com/albertcbrown/ard/internal/mirror"
)

func (h *harness) frozenMirror() *mirror.Mirror {
	h.t.Helper()
	items, err := h.gh.ListIssues(context.Background(), github.ListIssuesOpts{State: github.StateOpen, IncludePRs: true})
	if err != nil {
		h.t.Fatal(err)
	}
	m := mirror.New(nil)
	m.Apply(items, time.Now())
	m.MarkLoaded()
	return m
}

func TestCandidatesFromMirror(t *testing.T) {
	h := newHarness(t, 3, false)
	s := h.seed([]string{lblWorkerDone}, reqChanges(engRev), nil)
	h.closeoutChanges(s, engRev)
	tk := &tick{l: h.loop, cfg: h.cfg, log: quiet}
	got, err := tk.candidates(context.Background())
	if err != nil || len(got) != 1 || got[0] != s.pr {
		t.Fatalf("candidates = %v, %v; want [%d]", got, err, s.pr)
	}
}

func TestClaimAbortsWhenLiveDisagrees(t *testing.T) {
	h := newHarness(t, 3, false)
	s := h.seed([]string{lblWorkerDone}, reqChanges(engRev), nil)
	h.closeoutChanges(s, engRev)
	h.loop.d.Mirror = h.frozenMirror() // the mirror shows a PR that wants changes
	if err := h.gh.AddLabels(context.Background(), s.pr, labels.Hold); err != nil {
		t.Fatal(err)
	}
	w := len(h.gh.Writes())
	if err := h.tick(); err != nil {
		t.Fatal(err)
	}
	if got := h.phases(s.issue); got != "" || len(h.gh.Writes()) != w {
		t.Errorf("acted on a stale mirror: phases %q, writes %v", got, h.gh.Writes()[w:])
	}
}

func TestUnloadedMirrorSelectsNothing(t *testing.T) {
	h := newHarness(t, 3, false)
	s := h.seed([]string{lblWorkerDone}, reqChanges(engRev), nil)
	h.closeoutChanges(s, engRev)
	h.loop.d.Mirror = mirror.New(nil)
	if err := h.tick(); err != nil {
		t.Fatal(err)
	}
	if got := h.phases(s.issue); got != "" {
		t.Errorf("phases %q from a mirror that has not loaded", got)
	}
}
