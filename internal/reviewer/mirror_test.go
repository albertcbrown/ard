package reviewer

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

type noSearch struct{ Reader }

func (noSearch) SearchIssues(context.Context, string, github.SearchOpts) ([]github.Issue, error) {
	panic("the reviewer loop searched GitHub")
}

func TestCandidatesFromMirror(t *testing.T) {
	h := newHarness(t)
	pr, _ := h.scenario()
	h.loop.d.Reader = noSearch{h.loop.d.Reader}
	tk := &tick{l: h.loop, cfg: h.cfg, log: quiet, self: self}
	cands, errs := tk.candidates(context.Background())
	if len(errs) != 0 || len(cands) != 1 || cands[0].pr.Number != pr {
		t.Fatalf("candidates = %v, errs %v", cands, errs)
	}
}

func TestClaimAbortsWhenLiveDisagrees(t *testing.T) {
	ctx := context.Background()
	for name, change := range map[string]func(h *harness, pr int){
		"request label removed": func(h *harness, pr int) {
			if err := h.gh.RemoveLabel(ctx, pr, labels.Request(labels.StageReview, reviewer)); err != nil {
				h.t.Fatal(err)
			}
		},
		"hold added": func(h *harness, pr int) {
			if err := h.gh.AddLabels(ctx, pr, labels.Hold); err != nil {
				h.t.Fatal(err)
			}
		},
	} {
		t.Run(name, func(t *testing.T) {
			h := newHarness(t)
			pr, _ := h.scenario()
			h.loop.d.Mirror = h.frozenMirror()
			change(h, pr)
			w := len(h.gh.Writes())
			tk := &tick{l: h.loop, cfg: h.cfg, log: quiet, self: self}
			cands, errs := tk.candidates(ctx)
			if len(errs) != 0 || len(cands) != 0 || len(h.gh.Writes()) != w {
				t.Errorf("candidates %v, errs %v, writes %v", cands, errs, h.gh.Writes()[w:])
			}
		})
	}
}

func TestUnloadedMirrorSelectsNothing(t *testing.T) {
	h := newHarness(t)
	h.scenario()
	h.loop.d.Mirror = mirror.New(nil)
	tk := &tick{l: h.loop, cfg: h.cfg, log: quiet, self: self}
	if cands, errs := tk.candidates(context.Background()); len(cands) != 0 || len(errs) != 0 {
		t.Errorf("candidates %v, errs %v", cands, errs)
	}
}
