package triage

import (
	"context"
	"runtime"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/albertcbrown/ard/internal/github"
	"github.com/albertcbrown/ard/internal/labels"
)

// offTickReader wraps the fake Reader. Every call must come from an Inflight
// goroutine, never the tick body. The calls named in block wait for ctx.
type offTickReader struct {
	Reader
	t     *testing.T
	block bool // GetIssue, ListTimeline and GetPermission wait for ctx
	// getIssue, when set, replaces the live read.
	getIssue func(n int) (github.Issue, error)

	mu   sync.Mutex
	gets map[int]int
}

func (r *offTickReader) check(name string) {
	buf := make([]byte, 16<<10)
	buf = buf[:runtime.Stack(buf, false)]
	if !strings.Contains(string(buf), "controller.(*Inflight).Go") {
		r.t.Errorf("Reader.%s called from the tick body", name)
	}
}

func (r *offTickReader) GetIssue(ctx context.Context, n int) (github.Issue, error) {
	r.check("GetIssue")
	r.mu.Lock()
	if r.gets == nil {
		r.gets = map[int]int{}
	}
	r.gets[n]++
	r.mu.Unlock()
	if r.block {
		<-ctx.Done()
		return github.Issue{}, ctx.Err()
	}
	if r.getIssue != nil {
		return r.getIssue(n)
	}
	return r.Reader.GetIssue(ctx, n)
}

func (r *offTickReader) ListTimeline(ctx context.Context, n int) ([]github.TimelineEvent, error) {
	r.check("ListTimeline")
	if r.block {
		<-ctx.Done()
		return nil, ctx.Err()
	}
	return r.Reader.ListTimeline(ctx, n)
}

func (r *offTickReader) GetPermission(ctx context.Context, login string) (github.Permission, error) {
	r.check("GetPermission")
	return r.Reader.GetPermission(ctx, login)
}

func (r *offTickReader) ListIssues(ctx context.Context, o github.ListIssuesOpts) ([]github.Issue, error) {
	r.check("ListIssues")
	return r.Reader.ListIssues(ctx, o)
}

func (r *offTickReader) getCount(n int) int {
	r.mu.Lock()
	defer r.mu.Unlock()
	return r.gets[n]
}

func (h *harness) wrapReader() *offTickReader {
	r := &offTickReader{Reader: h.loop.d.Reader, t: h.t}
	h.loop.d.Reader = r
	return r
}

func TestTickMakesNoReaderCalls(t *testing.T) {
	const intakeLabel = "ard:intake"
	for name, opts := range map[string][]option{
		"label":  nil,
		"all":    {allMode},
		"custom": {withLabel(intakeLabel)},
	} {
		t.Run(name, func(t *testing.T) {
			h := gateHarness(t, false, opts...)
			h.wrapReader()
			var pending int
			switch name {
			case "label":
				pending = h.human("pending", "b", lead)
			case "custom":
				pending = h.human("pending", "b", intakeLabel)
				h.labelledBy(pending, intakeLabel, "maint", "maintain", t0.Add(time.Hour))
			case "all":
				h.gh.SeedIssue(github.Issue{Title: "status", Author: self, CreatedAt: t0})
				h.mustTick() // fixes enabledAt
				pending = h.gh.SeedIssue(github.Issue{Title: "new", Body: "b", Author: "alice", CreatedAt: t0.Add(time.Hour)})
			}
			h.human("human", "b")
			h.ready("ard:triage:engineer", "ard:triage:engineer:done") // lead:done
			if name == "label" {
				h.labelledBy(pending, lead, "maint", "triage", t0.Add(time.Hour))
			}
			h.mustTick()
			if name != "label" && !h.has(pending, lead) {
				t.Errorf("intake did not add %s off the tick: %v", lead, h.issue(pending).Labels)
			}
		})
	}
}

func TestLockHeldDoesNotDelayTick(t *testing.T) {
	t.Run("intake", func(t *testing.T) {
		const intakeLabel = "ard:intake"
		h := newHarness(t, withLabel(intakeLabel))
		n := h.human("t", "b", intakeLabel)
		h.labelledBy(n, intakeLabel, "maint", "maintain", t0.Add(time.Hour))
		r := h.wrapReader()
		r.block = true
		h.loop.offTimeout = 300 * time.Millisecond
		runBlockedTicks(t, h, r, n)
		if h.has(n, lead) {
			t.Error("a timed-out judgement labelled the issue")
		}
	})
	t.Run("gate", func(t *testing.T) {
		h := gateHarness(t, false)
		n := h.ready("ard:triage:engineer", "ard:triage:engineer:done")
		r := h.wrapReader()
		r.block = true
		h.loop.offTimeout = 300 * time.Millisecond
		runBlockedTicks(t, h, r, n)
		if h.has(n, "ard:worker:engineer") {
			t.Error("a timed-out gate started a worker")
		}
	})
}

// runBlockedTicks starts a tick whose off-tick job blocks, checks that a second
// tick returns at once, and that the first job ends on its own timeout and
// frees its key.
func runBlockedTicks(t *testing.T, h *harness, r *offTickReader, n int) {
	t.Helper()
	first, err := h.tickAsync()
	if err != nil {
		t.Fatal(err)
	}
	start := time.Now()
	second, err := h.tickAsync()
	if err != nil {
		t.Fatal(err)
	}
	if d := time.Since(start); d > 200*time.Millisecond {
		t.Errorf("second tick took %v while a job was blocked", d)
	}
	for _, in := range []interface{ Wait() <-chan struct{} }{first, second} {
		select {
		case <-in.Wait():
		case <-time.After(10 * time.Second):
			t.Fatal("blocked job did not end on its timeout")
		}
	}
	if c := r.getCount(n); c != 1 {
		t.Errorf("GetIssue ran %d times while the first was in flight, want 1", c)
	}
	h.loop.mu.Lock()
	left := len(h.loop.offTick)
	h.loop.mu.Unlock()
	if left != 0 {
		t.Errorf("%d off-tick keys left after the timeout", left)
	}
}

func TestIntakeAndGateDedupe(t *testing.T) {
	check := func(t *testing.T, h *harness, n int) {
		t.Helper()
		r := h.wrapReader()
		r.block = true
		h.loop.offTimeout = 300 * time.Millisecond
		a, _ := h.tickAsync()
		b, _ := h.tickAsync()
		<-a.Wait()
		<-b.Wait()
		if c := r.getCount(n); c != 1 {
			t.Fatalf("started %d times across two ticks, want 1", c)
		}
		// The key is free again: a later tick starts the work again.
		c, _ := h.tickAsync()
		<-c.Wait()
		if got := r.getCount(n); got != 2 {
			t.Errorf("after completion started %d times, want 2", got)
		}
	}
	t.Run("intake", func(t *testing.T) {
		h := newHarness(t, withLabel("ard:intake"))
		n := h.human("t", "b", "ard:intake")
		check(t, h, n)
	})
	t.Run("gate", func(t *testing.T) {
		h := gateHarness(t, false)
		check(t, h, h.ready("ard:triage:engineer", "ard:triage:engineer:done"))
	})
}

func TestIntakeDropsWhenLiveIssueNoLongerQualifies(t *testing.T) {
	const intakeLabel = "ard:intake"
	for name, live := range map[string]func(is github.Issue) (github.Issue, error){
		"not found": func(github.Issue) (github.Issue, error) { return github.Issue{}, github.ErrNotFound },
		"closed": func(is github.Issue) (github.Issue, error) {
			is.State = github.StateClosed
			return is, nil
		},
		"label removed": func(is github.Issue) (github.Issue, error) {
			is.Labels = nil
			return is, nil
		},
		"already pending": func(is github.Issue) (github.Issue, error) {
			is.Labels = append(is.Labels, labels.Pending)
			return is, nil
		},
	} {
		t.Run(name, func(t *testing.T) {
			h := newHarness(t, withLabel(intakeLabel))
			n := h.human("t", "b", intakeLabel)
			h.labelledBy(n, intakeLabel, "maint", "maintain", t0.Add(time.Hour))
			r := h.wrapReader()
			orig := h.issue(n)
			r.getIssue = func(int) (github.Issue, error) { return live(orig) }
			h.mustTick()
			if h.has(n, lead) || h.writes() != 0 {
				t.Errorf("wrote for a stale candidate: %v", h.gh.Writes())
			}
		})
	}
}

func TestIntakeDryRunWritesNothing(t *testing.T) {
	h := newHarness(t, withLabel("ard:intake"), dryRun)
	n := h.human("t", "b", "ard:intake")
	h.labelledBy(n, "ard:intake", "maint", "maintain", t0.Add(time.Hour))
	h.mustTick()
	if h.has(n, lead) || h.writes() != 0 {
		t.Errorf("dry-run wrote: %v", h.gh.Writes())
	}
}

func TestGateNoWakeWhenNothingStarted(t *testing.T) {
	h := gateHarness(t, false)
	h.ready("ard:triage:architect") // lead done, architect not yet: waiting
	h.mustTick()
	if len(h.wakes) != 0 {
		t.Errorf("woke workers: %v", h.wakes)
	}
}
