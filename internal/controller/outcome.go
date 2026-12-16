package controller

import (
	"sync"
	"time"
)

// maxOutcomeItems bounds TickOutcome.Items.
const maxOutcomeItems = 100

// TickOutcome is what one claiming loop's last finished tick found: how many
// candidates it had, how many it claimed, and why the others were skipped.
// Skip keys are fixed reason constants, never issue text.
type TickOutcome struct {
	Candidates int
	Claims     int
	Skips      map[string]int
	// Items lists (number, reason) of skipped issues or PRs, bounded.
	Items []SkipItem
	// Queue lists the merger's merge queue in order (Position 1 is the head).
	Queue []QueueItem
	Err   string
	At    time.Time // when the tick ended
}

// QueueItem is one PR in a merge queue.
type QueueItem struct {
	Number   int
	Position int // 1 is the head
}

// SkipItem is one skipped issue or PR and the fixed reason.
type SkipItem struct {
	Number int
	Reason string
}

// OutcomeReporter is optionally implemented by a Loop that reports the
// outcome of its last finished tick. Outcome must be safe to call from any
// goroutine and must not block on a tick.
type OutcomeReporter interface {
	Outcome() TickOutcome
}

// OutcomeRecorder collects a loop's outcome. The zero value is ready. A loop
// embeds one, calls Begin at the top of Tick and uses the other methods while
// it runs; Outcome returns the last finished tick, so a reader never sees a
// half-counted one.
type OutcomeRecorder struct {
	mu        sync.Mutex
	cur, last TickOutcome
}

// Begin starts a tick and returns the function that ends it, for
// `defer r.Begin()(&err)` with a named error result.
func (r *OutcomeRecorder) Begin() func(*error) {
	r.mu.Lock()
	r.cur = TickOutcome{Skips: map[string]int{}}
	r.mu.Unlock()
	return func(errp *error) {
		r.mu.Lock()
		defer r.mu.Unlock()
		r.cur.At = time.Now()
		if errp != nil && *errp != nil {
			r.cur.Err = (*errp).Error()
		}
		r.last = r.cur
	}
}

// SetCandidates records how many candidates the tick had.
func (r *OutcomeRecorder) SetCandidates(n int) {
	r.mu.Lock()
	r.cur.Candidates = n
	r.mu.Unlock()
}

// Claim records one claim (a job started, a PR merged).
func (r *OutcomeRecorder) Claim() {
	r.mu.Lock()
	r.cur.Claims++
	r.mu.Unlock()
}

// Skip records that issue or PR number was skipped for reason.
func (r *OutcomeRecorder) Skip(number int, reason string) {
	r.mu.Lock()
	if r.cur.Skips == nil {
		r.cur.Skips = map[string]int{}
	}
	r.cur.Skips[reason]++
	if len(r.cur.Items) < maxOutcomeItems {
		r.cur.Items = append(r.cur.Items, SkipItem{Number: number, Reason: reason})
	}
	r.mu.Unlock()
}

// SetQueue records the merge queue the tick built, in order.
func (r *OutcomeRecorder) SetQueue(items []QueueItem) {
	r.mu.Lock()
	r.cur.Queue = append([]QueueItem(nil), items...)
	r.mu.Unlock()
}

// Outcome returns a copy of the last finished tick's outcome.
func (r *OutcomeRecorder) Outcome() TickOutcome {
	r.mu.Lock()
	defer r.mu.Unlock()
	o := r.last
	o.Skips = make(map[string]int, len(r.last.Skips))
	for k, v := range r.last.Skips {
		o.Skips[k] = v
	}
	o.Items = append([]SkipItem(nil), r.last.Items...)
	o.Queue = append([]QueueItem(nil), r.last.Queue...)
	return o
}

// Outcomes returns the last outcome of every loop that implements
// OutcomeReporter and has finished a tick, by loop name. It reads only
// in-memory state.
func (c *Controller) Outcomes() map[string]TickOutcome {
	out := map[string]TickOutcome{}
	for _, l := range c.loops {
		if rep, ok := l.(OutcomeReporter); ok {
			if o := rep.Outcome(); !o.At.IsZero() {
				out[l.Name()] = o
			}
		}
	}
	return out
}

// Skip reasons shared by the claiming loops. Loops add their own fixed
// strings too (prgate reasons, the reviewer's skip constants).
const (
	SkipBusy             = "busy"              // a job already runs on the issue
	SkipAwaitingApproval = "awaiting_approval" // needs ard:approved
	SkipHeld             = "held"              // dependency or ard:hold
	SkipNotAdmitted      = "not_admitted"      // triage admission refused
)
