package triage

import (
	"context"
	"errors"
	"sync"
	"testing"
	"time"

	"github.com/albertcbrown/ard/internal/github"
	"github.com/albertcbrown/ard/internal/mirror"
)

// mirrorOf copies every issue of the harness's fake into a loaded mirror and
// installs it. edges maps an issue to its stored blocked-by edges; an issue
// not in the map has unknown edges (BlockersKnown false).
func mirrorOf(h *harness, edges map[int][]mirror.Edge) *mirror.Mirror {
	h.t.Helper()
	items, err := h.gh.ListIssues(context.Background(), github.ListIssuesOpts{State: github.StateAll, IncludePRs: true})
	if err != nil {
		h.t.Fatal(err)
	}
	m := mirror.New(nil)
	m.Apply(items, t0)
	m.MarkLoaded()
	for n, es := range edges {
		m.SetBlockers(n, es)
	}
	h.loop.d.Mirror = m
	return m
}

func TestReadyClaimMakesNoBlockedByCalls(t *testing.T) {
	h := gateHarness(t, false)
	n := h.ready("ard:triage:engineer", "ard:triage:engineer:done")
	mirrorOf(h, map[int][]mirror.Edge{n: nil})
	h.mustTick()
	if !h.has(n, "ard:worker:engineer") {
		t.Fatalf("not claimed for the worker: %v", h.issue(n).Labels)
	}
	if got := h.gh.BlockedByCalls(n); got != 0 {
		t.Errorf("BlockedBy called %d times on the ready path", got)
	}
}

func TestGateReadsStoredEdges(t *testing.T) {
	seed := func(h *harness, st github.State, why github.StateReason) int {
		return h.gh.SeedIssue(github.Issue{Title: "b", Author: self, State: st, StateReason: why, CreatedAt: t0, UpdatedAt: t0})
	}
	cases := []struct {
		name    string
		setup   func(h *harness, n int) map[int][]mirror.Edge
		worker  bool
		waiting bool
		human   bool
	}{
		{"open edge waits", func(h *harness, n int) map[int][]mirror.Edge {
			b := seed(h, github.StateOpen, "")
			return map[int][]mirror.Edge{n: {{Number: b, State: "open"}}, b: nil}
		}, false, true, false},
		{"closed completed releases", func(h *harness, n int) map[int][]mirror.Edge {
			b := seed(h, github.StateClosed, github.ReasonCompleted)
			return map[int][]mirror.Edge{n: {{Number: b, State: "open"}}} // the edge is older than the close
		}, true, false, false},
		{"closed not planned goes to a human", func(h *harness, n int) map[int][]mirror.Edge {
			b := seed(h, github.StateClosed, github.ReasonNotPlanned)
			return map[int][]mirror.Edge{n: {{Number: b}}}
		}, false, false, true},
		{"cycle in stored edges", func(h *harness, n int) map[int][]mirror.Edge {
			b := seed(h, github.StateOpen, "")
			return map[int][]mirror.Edge{n: {{Number: b}}, b: {{Number: n}}}
		}, false, false, true},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			h := gateHarness(t, false)
			n := h.ready("ard:triage:engineer", "ard:triage:engineer:done")
			mirrorOf(h, c.setup(h, n))
			h.mustTick()
			if got := h.has(n, "ard:worker:engineer"); got != c.worker {
				t.Errorf("worker label = %v, want %v", got, c.worker)
			}
			if got := h.has(n, "ard:waiting"); got != c.waiting {
				t.Errorf("waiting = %v, want %v", got, c.waiting)
			}
			if got := h.has(n, "ard:needs-human"); got != c.human {
				t.Errorf("needs-human = %v, want %v", got, c.human)
			}
			if got := h.gh.BlockedByCalls(n); got != 0 {
				t.Errorf("BlockedBy called %d times with edges stored", got)
			}
		})
	}
}

func TestBlockersUnknownHolds(t *testing.T) {
	h := gateHarness(t, false)
	n := h.ready("ard:triage:engineer", "ard:triage:engineer:done")
	b := h.gh.SeedIssue(github.Issue{Title: "b", Author: self, State: github.StateOpen, CreatedAt: t0, UpdatedAt: t0})
	h.gh.SetBlockedBy(n, github.IssueRef{Number: b})
	mirrorOf(h, nil) // no item has read edges
	w := h.writes()
	h.mustTick()
	if got := h.gh.BlockedByCalls(n); got != 0 {
		t.Errorf("BlockedBy called %d times, want 0", got)
	}
	if h.has(n, "ard:worker:engineer") || h.has(n, "ard:waiting") || h.writes() != w {
		t.Errorf("held issue was touched: %v", h.issue(n).Labels)
	}
}

func TestBlockersUnknownOnBlockerHolds(t *testing.T) {
	h := gateHarness(t, false)
	n := h.ready("ard:triage:engineer", "ard:triage:engineer:done")
	b := h.gh.SeedIssue(github.Issue{Title: "b", Author: self, State: github.StateClosed, StateReason: github.ReasonCompleted, CreatedAt: t0, UpdatedAt: t0})
	c := h.gh.SeedIssue(github.Issue{Title: "c", Author: self, State: github.StateOpen, CreatedAt: t0, UpdatedAt: t0})
	h.gh.SetBlockedBy(n, github.IssueRef{Number: c})
	mirrorOf(h, map[int][]mirror.Edge{n: {{Number: c, State: "open"}, {Number: b, State: "closed"}}}) // c's edges unknown
	h.mustTick()
	if h.has(n, "ard:worker:engineer") || h.gh.BlockedByCalls(c) != 0 {
		t.Errorf("started with an unknown blocker edge: %v", h.issue(n).Labels)
	}
}

func TestStaleMirrorClaimAborts(t *testing.T) {
	t.Run("claim: live shows the request label gone", func(t *testing.T) {
		h := newHarness(t)
		n := h.gh.SeedIssue(github.Issue{Title: "t", Author: self, Labels: []string{lead}, CreatedAt: t0})
		mirrorOf(h, nil) // the mirror still shows ard:pending
		if err := h.gh.RemoveLabel(context.Background(), n, lead); err != nil {
			t.Fatal(err)
		}
		h.mustTick()
		if len(h.ex.prepared) != 0 || len(h.jobs()) != 0 {
			t.Errorf("claimed on a stale mirror: prepared %d, jobs %d", len(h.ex.prepared), len(h.jobs()))
		}
	})
	t.Run("claim: live shows ard:hold", func(t *testing.T) {
		h := newHarness(t)
		n := h.gh.SeedIssue(github.Issue{Title: "t", Author: self, Labels: []string{lead}, CreatedAt: t0})
		mirrorOf(h, nil)
		if err := h.gh.AddLabels(context.Background(), n, "ard:hold"); err != nil {
			t.Fatal(err)
		}
		h.mustTick()
		if len(h.ex.prepared) != 0 {
			t.Error("claimed a held issue")
		}
	})
	t.Run("claim: live shows the issue closed", func(t *testing.T) {
		h := newHarness(t)
		n := h.gh.SeedIssue(github.Issue{Title: "t", Author: self, Labels: []string{lead}, CreatedAt: t0})
		mirrorOf(h, nil)
		closed := github.StateClosed
		if err := h.gh.UpdateIssue(context.Background(), n, github.IssueUpdate{State: &closed}); err != nil {
			t.Fatal(err)
		}
		h.mustTick()
		if len(h.ex.prepared) != 0 {
			t.Error("claimed a closed issue")
		}
	})
}

func TestUnloadedMirrorSelectsNothing(t *testing.T) {
	h := newHarness(t)
	h.gh.SeedIssue(github.Issue{Title: "t", Author: self, Labels: []string{lead}, CreatedAt: t0})
	h.loop.d.Mirror = mirror.New(nil)
	h.mustTick()
	if len(h.ex.prepared) != 0 {
		t.Error("claimed from a mirror that has not loaded")
	}
}

// countReader counts every call on the loop's Reader.
type countReader struct {
	Reader
	mu       sync.Mutex
	identity int
	other    int
	idErr    error
}

func (c *countReader) Identity(ctx context.Context) (github.Identity, error) {
	c.mu.Lock()
	c.identity++
	err := c.idErr
	c.mu.Unlock()
	if err != nil {
		return github.Identity{}, err
	}
	return c.Reader.Identity(ctx)
}

func (c *countReader) GetIssue(ctx context.Context, n int) (github.Issue, error) {
	c.mu.Lock()
	c.other++
	c.mu.Unlock()
	return c.Reader.GetIssue(ctx, n)
}

func (c *countReader) ListIssues(ctx context.Context, o github.ListIssuesOpts) ([]github.Issue, error) {
	c.mu.Lock()
	c.other++
	c.mu.Unlock()
	return c.Reader.ListIssues(ctx, o)
}

func (c *countReader) SearchIssues(ctx context.Context, q string, o github.SearchOpts) ([]github.Issue, error) {
	c.mu.Lock()
	c.other++
	c.mu.Unlock()
	return c.Reader.SearchIssues(ctx, q, o)
}

func (c *countReader) counts() (id, other int) {
	c.mu.Lock()
	defer c.mu.Unlock()
	return c.identity, c.other
}

func TestTickStaleOrUnloadedMirror(t *testing.T) {
	h := gateHarness(t, false)
	h.ready("ard:triage:engineer", "ard:triage:engineer:done")
	cr := &countReader{Reader: h.gh}
	h.loop.d.Reader = cr
	h.loop.d.Mirror = mirror.New(nil) // never loaded
	before := h.pool.offers
	h.mustTick()
	if id, other := cr.counts(); id != 0 || other != 0 {
		t.Errorf("reader called: identity %d, other %d", id, other)
	}
	if got := h.pool.offers - before; got != 1 || len(h.pool.last) != 0 {
		t.Errorf("offers = %d, last = %v; want one empty offer", got, h.pool.last)
	}
	if jobs, err := h.store.RunningJobs(context.Background()); err != nil || len(jobs) != 0 {
		t.Errorf("jobs = %v, err %v", jobs, err)
	}
}

func TestIdentityResolvedOnce(t *testing.T) {
	t.Run("empty Self resolves off the tick, once", func(t *testing.T) {
		h := gateHarness(t, false)
		cr := &countReader{Reader: h.gh}
		h.loop.d.Reader = cr
		h.loop.self = ""
		in, err := h.tickAsync()
		if err != nil {
			t.Fatal(err)
		}
		<-in.Wait()
		if id, _ := cr.counts(); id != 1 {
			t.Fatalf("identity calls after first tick = %d, want 1", id)
		}
		if h.loop.self != self {
			t.Fatalf("self = %q", h.loop.self)
		}
		for i := 0; i < 10; i++ {
			h.mustTick()
		}
		if id, _ := cr.counts(); id != 1 {
			t.Errorf("identity calls = %d, want 1", id)
		}
	})
	t.Run("known Self makes no call", func(t *testing.T) {
		h := gateHarness(t, false)
		cr := &countReader{Reader: h.gh}
		h.loop.d.Reader = cr
		h.mustTick()
		if id, _ := cr.counts(); id != 0 {
			t.Errorf("identity calls = %d, want 0", id)
		}
	})
	t.Run("a failure clears the flag and the next tick retries", func(t *testing.T) {
		h := gateHarness(t, false)
		cr := &countReader{Reader: h.gh, idErr: errors.New("boom")}
		h.loop.d.Reader = cr
		h.loop.self = ""
		h.mustTick()
		h.mustTick()
		if id, _ := cr.counts(); id != 2 {
			t.Errorf("identity calls = %d, want 2", id)
		}
		if h.loop.self != "" {
			t.Errorf("self cached after failure: %q", h.loop.self)
		}
	})
}

// TestRemovedEdgeReleasesWaitingIssueViaPoller: a blocked-by link removed on
// GitHub does not change updated_at, so only the poller's WaitingEvery
// refresh sees it. After it, the gate no longer holds the issue waiting.
func TestRemovedEdgeReleasesWaitingIssueViaPoller(t *testing.T) {
	h := gateHarness(t, false)
	n := h.ready("ard:triage:engineer", "ard:triage:engineer:done", "ard:waiting")
	b := h.gh.SeedIssue(github.Issue{Title: "b", Author: self, State: github.StateOpen, CreatedAt: t0, UpdatedAt: t0})
	h.gh.SetBlockedBy(n, github.IssueRef{Number: b})

	now := t0
	m := mirror.New(func() time.Time { return now })
	p := &mirror.Poller{Reader: h.gh, M: m, Now: func() time.Time { return now }}
	if err := p.Poll(context.Background()); err != nil {
		t.Fatal(err)
	}
	h.loop.d.Mirror = m
	if it, _ := m.Get(n); len(it.BlockedBy) != 1 {
		t.Fatalf("edges after resync = %v, want one", it.BlockedBy)
	}

	h.gh.RemoveBlockedBy(n, b) // updated_at is untouched
	now = now.Add(2 * time.Minute)
	if err := p.Poll(context.Background()); err != nil {
		t.Fatal(err)
	}
	if it, _ := m.Get(n); len(it.BlockedBy) != 1 {
		t.Fatalf("edge dropped before WaitingEvery: %v", it.BlockedBy)
	}
	h.mustTick()
	if !h.has(n, "ard:waiting") || h.has(n, "ard:worker:engineer") {
		t.Fatalf("released before the refresh: %v", h.issue(n).Labels)
	}

	now = now.Add(4 * time.Minute)
	if err := p.Poll(context.Background()); err != nil {
		t.Fatal(err)
	}
	if it, _ := m.Get(n); len(it.BlockedBy) != 0 || !it.BlockersKnown {
		t.Fatalf("edges after refresh = %v known=%v, want none, known", it.BlockedBy, it.BlockersKnown)
	}
	h.mustTick()
	if h.has(n, "ard:waiting") || !h.has(n, "ard:worker:engineer") {
		t.Fatalf("gate still holds the issue: %v", h.issue(n).Labels)
	}
}
