package worker

import (
	"context"
	"testing"
	"time"

	"github.com/albertcbrown/ard/internal/github"
	"github.com/albertcbrown/ard/internal/labels"
	"github.com/albertcbrown/ard/internal/mirror"
)

// noSearch fails the test on any search: candidates come from the mirror.
type noSearch struct {
	Reader
	t *testing.T
}

func (n noSearch) SearchIssues(context.Context, string, github.SearchOpts) ([]github.Issue, error) {
	n.t.Error("the worker loop searched GitHub")
	return nil, nil
}

func (h *harness) freezeMirror() {
	h.t.Helper()
	items, err := h.gh.ListIssues(context.Background(), github.ListIssuesOpts{State: github.StateOpen, IncludePRs: true})
	if err != nil {
		h.t.Fatal(err)
	}
	m := mirror.New(nil)
	m.Apply(items, time.Now())
	m.MarkLoaded()
	h.loop.d.Mirror = m
}

func TestCandidatesFromMirror(t *testing.T) {
	h := newHarness(t, noTests)
	h.loop.d.Reader = noSearch{h.loop.d.Reader, t}
	h.issue("t")
	h.agentWrites(map[string]string{"a.txt": "x"}, roleDone, nil)
	h.mustTick()
	if !h.claimed() {
		t.Error("not claimed from the mirror")
	}
}

func TestClaimAbortsWhenLiveDisagrees(t *testing.T) {
	ctx := context.Background()
	for name, change := range map[string]func(h *harness, n int){
		"request label removed": func(h *harness, n int) {
			if err := h.gh.RemoveLabel(ctx, n, labels.Request(labels.StageWorker, "engineer")); err != nil {
				h.t.Fatal(err)
			}
		},
		"hold added": func(h *harness, n int) {
			if err := h.gh.AddLabels(ctx, n, labels.Hold); err != nil {
				h.t.Fatal(err)
			}
		},
		"closed": func(h *harness, n int) {
			st := github.StateClosed
			if err := h.gh.UpdateIssue(ctx, n, github.IssueUpdate{State: &st}); err != nil {
				h.t.Fatal(err)
			}
		},
	} {
		t.Run(name, func(t *testing.T) {
			h := newHarness(t, noTests)
			n := h.issue("t")
			h.freezeMirror() // the mirror still shows a claimable issue
			change(h, n)
			w := len(h.gh.Writes())
			h.mustTick()
			if h.claimed() || len(h.jobs()) != 0 || len(h.gh.Writes()) != w {
				t.Errorf("claimed on a stale mirror: writes %v", h.gh.Writes()[w:])
			}
		})
	}
}

func TestUnloadedMirrorSelectsNothing(t *testing.T) {
	h := newHarness(t, noTests)
	h.issue("t")
	h.loop.d.Mirror = mirror.New(nil)
	h.mustTick()
	if h.claimed() {
		t.Error("claimed from a mirror that has not loaded")
	}
}
