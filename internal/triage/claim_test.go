package triage

import (
	"bytes"
	"context"
	"errors"
	"log/slog"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/albertcbrown/ard/internal/agentjob"
	"github.com/albertcbrown/ard/internal/controller"
	"github.com/albertcbrown/ard/internal/github"
	"github.com/albertcbrown/ard/internal/state"
)

// readCall is one Reader call seen by spyReader.
type readCall struct {
	name     string
	deadline bool // the ctx had a deadline: the claim's bounded job ctx, not the tick's
}

// spyReader records the calls that decide a claim.
type spyReader struct {
	Reader
	mu    sync.Mutex
	calls []readCall
}

func (s *spyReader) note(ctx context.Context, name string) {
	_, ok := ctx.Deadline()
	s.mu.Lock()
	s.calls = append(s.calls, readCall{name, ok})
	s.mu.Unlock()
}

func (s *spyReader) GetIssue(ctx context.Context, n int) (github.Issue, error) {
	s.note(ctx, "GetIssue")
	return s.Reader.GetIssue(ctx, n)
}

func (s *spyReader) ListTimeline(ctx context.Context, n int) ([]github.TimelineEvent, error) {
	s.note(ctx, "ListTimeline")
	return s.Reader.ListTimeline(ctx, n)
}

func (s *spyReader) GetPermission(ctx context.Context, login string) (github.Permission, error) {
	s.note(ctx, "GetPermission")
	return s.Reader.GetPermission(ctx, login)
}

func (s *spyReader) BlockedBy(ctx context.Context, n int) ([]github.IssueRef, error) {
	s.note(ctx, "BlockedBy")
	return s.Reader.BlockedBy(ctx, n)
}

func (s *spyReader) count(name string) (all, inJob int) {
	s.mu.Lock()
	defer s.mu.Unlock()
	for _, c := range s.calls {
		if c.name == name {
			all++
			if c.deadline {
				inJob++
			}
		}
	}
	return
}

func spy(h *harness) *spyReader {
	s := &spyReader{Reader: h.gh}
	h.loop.d.Reader = s
	return s
}

// tickLogged runs one Tick, waits for its jobs and returns the log output.
func (h *harness) tickLogged() string {
	h.t.Helper()
	var buf bytes.Buffer
	log := slog.New(slog.NewTextHandler(&buf, nil))
	in := controller.NewInflight(context.Background(), log)
	if err := h.loop.Tick(context.Background(), controller.Env{Log: log, Cfg: h.cfg, Inflight: in, Stopping: h.stop}); err != nil {
		h.t.Fatalf("tick: %v", err)
	}
	select {
	case <-in.Wait():
	case <-time.After(10 * time.Second):
		h.t.Fatal("watchers did not finish")
	}
	return buf.String()
}

func TestClaimRereadsLiveInJob(t *testing.T) {
	h := newHarness(t)
	h.gh.SeedIssue(github.Issue{Title: "t", Author: self, Labels: []string{lead}, CreatedAt: t0})
	s := spy(h)
	h.mustTick()
	if len(h.ex.prepared) != 1 {
		t.Fatalf("prepared %d jobs, want 1", len(h.ex.prepared))
	}
	if all, inJob := s.count("GetIssue"); all != 1 || inJob != 1 {
		t.Errorf("GetIssue calls = %d (%d in the job), want one, in the job", all, inJob)
	}
	if all, _ := s.count("BlockedBy"); all != 0 {
		t.Errorf("BlockedBy called %d times", all)
	}

}

func TestCandidateSelectionMakesNoReaderCall(t *testing.T) {
	h := newHarness(t)
	h.human("t", "b", lead)
	s := spy(h)
	tk := &tick{l: h.loop, cfg: h.cfg, log: quiet, self: self}
	cands, errs := tk.candidates(context.Background())
	if len(errs) != 0 || len(cands) != 1 || !cands[0].needsGate {
		t.Fatalf("candidates %+v errs %v", cands, errs)
	}
	if len(s.calls) != 0 {
		t.Errorf("candidate selection read GitHub: %v", s.calls)
	}
}

func TestClaimMirrorDisagrees(t *testing.T) {
	cases := []struct {
		name   string
		change func(h *harness, n int)
		reason string
	}{
		{"request label removed", func(h *harness, n int) {
			if err := h.gh.RemoveLabel(context.Background(), n, lead); err != nil {
				t.Fatal(err)
			}
		}, "request_label_gone"},
		{"ard:hold added", func(h *harness, n int) {
			if err := h.gh.AddLabels(context.Background(), n, "ard:hold"); err != nil {
				t.Fatal(err)
			}
		}, "excluded_label"},
		{"closed", func(h *harness, n int) {
			closed := github.StateClosed
			if err := h.gh.UpdateIssue(context.Background(), n, github.IssueUpdate{State: &closed}); err != nil {
				t.Fatal(err)
			}
		}, "closed"},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			h := newHarness(t)
			n := h.gh.SeedIssue(github.Issue{Title: "t", Author: self, Labels: []string{lead}, CreatedAt: t0})
			mirrorOf(h, nil) // the mirror still shows ard:pending
			c.change(h, n)
			w := h.writes()
			if out := h.tickLogged(); !strings.Contains(out, "triage.claim_dropped") || !strings.Contains(out, "reason="+c.reason) {
				t.Errorf("no claim_dropped with reason %s in:\n%s", c.reason, out)
			}
			if len(h.ex.prepared) != 0 || len(h.jobs()) != 0 || h.writes() != w {
				t.Errorf("dropped claim acted: prepared %d, jobs %d, writes %v", len(h.ex.prepared), len(h.jobs()), h.gh.Writes()[w:])
			}
			// The slot was released: once the issue is requested again it claims.
			if c.name == "request label removed" {
				if err := h.gh.AddLabels(context.Background(), n, lead); err != nil {
					t.Fatal(err)
				}
				mirrorOf(h, nil)
				h.mustTick()
				if len(h.ex.prepared) != 1 {
					t.Errorf("slot not released: prepared %d", len(h.ex.prepared))
				}
			}
		})
	}
}

func TestClaimGatesOnLiveBody(t *testing.T) {
	h := newHarness(t)
	n := h.human("t", "original", lead)
	h.labelledBy(n, lead, "maint", "triage", t0.Add(time.Minute))
	if err := h.store.SetAdmission(context.Background(), state.Admission{Issue: n, Mode: "label", Reason: "authorised-labeler", BodyHash: agentjob.BodyHash(h.issue(n)), LabeledAt: t0}); err != nil {
		t.Fatal(err)
	}
	mirrorOf(h, nil) // the mirror holds the original body
	body := "edited after the mirror read"
	if err := h.gh.UpdateIssue(context.Background(), n, github.IssueUpdate{Body: &body}); err != nil {
		t.Fatal(err)
	}
	h.mustTick()
	if len(h.ex.prepared) != 0 {
		t.Errorf("an edited body started an agent job without a new admission")
	}
}

func TestClaimRereadFailures(t *testing.T) {
	t.Run("not found drops the claim", func(t *testing.T) {
		h := newHarness(t)
		h.gh.SeedIssue(github.Issue{Title: "t", Author: self, Labels: []string{lead}, CreatedAt: t0})
		h.gh.FailNext("GetIssue", github.ErrNotFound)
		w := h.writes()
		if out := h.tickLogged(); !strings.Contains(out, "reason=not_found") {
			t.Errorf("no not_found drop in:\n%s", out)
		}
		if len(h.ex.prepared) != 0 || h.writes() != w {
			t.Error("acted on a missing issue")
		}
	})
	t.Run("a read error fails the claim", func(t *testing.T) {
		h := newHarness(t)
		h.gh.SeedIssue(github.Issue{Title: "t", Author: self, Labels: []string{lead}, CreatedAt: t0})
		h.gh.FailNext("GetIssue", errors.New("boom"))
		w := h.writes()
		if out := h.tickLogged(); !strings.Contains(out, "triage.claim_failed") {
			t.Errorf("no claim_failed in:\n%s", out)
		}
		if len(h.ex.prepared) != 0 || len(h.jobs()) != 0 || h.writes() != w {
			t.Error("acted after a failed re-read")
		}
	})
}
