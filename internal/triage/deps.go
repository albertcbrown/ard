package triage

import (
	"context"
	"errors"
	"fmt"
	"sort"
	"strings"

	"github.com/albertcbrown/ard/internal/github"
	"github.com/albertcbrown/ard/internal/labels"
)

// maxDepWalk bounds the cycle search: nodes visited from one issue.
const maxDepWalk = 50

// errBlockersUnknown means the mirror has not read an issue's blocked-by
// edges yet. The tick never asks GitHub: the issue waits for the mirror poller.
var errBlockersUnknown = errors.New("blockers unknown")

// blockersOf returns n's blockers from the mirror, once per issue per tick. It
// makes no Reader call: edges the mirror has not read give errBlockersUnknown.
func (t *tick) blockersOf(ctx context.Context, n int) ([]github.IssueRef, error) {
	if refs, ok := t.blockers[n]; ok {
		return refs, nil
	}
	refs, ok := t.mirrorBlockers(n)
	if !ok {
		return nil, fmt.Errorf("blocked by %d: %w", n, errBlockersUnknown)
	}
	if t.blockers == nil {
		t.blockers = map[int][]github.IssueRef{}
	}
	t.blockers[n] = refs
	return refs, nil
}

// mirrorBlockers returns n's blockers from the mirror, with an in-repo
// blocker's state taken from its own mirror item (an unknown state counts as
// open). ok is false when the mirror has not read n's edges.
func (t *tick) mirrorBlockers(n int) ([]github.IssueRef, bool) {
	m := t.l.d.Mirror
	if m == nil || !m.Loaded() {
		return nil, false
	}
	it, found := m.Get(n)
	if !found || !it.BlockersKnown {
		return nil, false
	}
	refs := make([]github.IssueRef, 0, len(it.BlockedBy))
	for _, e := range it.BlockedBy {
		state, reason := e.State, e.Reason
		if e.Repo == "" {
			if b, ok := m.Get(e.Number); ok {
				state, reason = b.State, b.StateReason
			}
		}
		refs = append(refs, github.IssueRef{Number: e.Number, Repo: e.Repo,
			State: github.State(state), StateReason: github.StateReason(reason)})
	}
	return refs, true
}

func refName(r github.IssueRef) string {
	if r.Repo != "" {
		return fmt.Sprintf("%s#%d", r.Repo, r.Number)
	}
	return fmt.Sprintf("#%d", r.Number)
}

func joinRefs(rs []github.IssueRef) string {
	names := make([]string, len(rs))
	for i, r := range rs {
		names[i] = refName(r)
	}
	sort.Strings(names)
	return strings.Join(names, ", ")
}

// findCycle walks same-repository blockers depth-first from n and returns the
// first cycle through n as a path of issue numbers ending at n, or nil. The
// walk stops after maxDepWalk issues.
func (t *tick) findCycle(ctx context.Context, n int) ([]int, error) {
	visited := map[int]bool{}
	var path []int
	var walk func(cur int) ([]int, error)
	walk = func(cur int) ([]int, error) {
		if len(visited) >= maxDepWalk {
			return nil, nil
		}
		visited[cur] = true
		path = append(path, cur)
		refs, err := t.blockersOf(ctx, cur)
		if err != nil {
			return nil, err
		}
		for _, r := range refs {
			if r.Repo != "" || r.State == github.StateClosed {
				continue
			}
			if r.Number == n {
				return append(append([]int(nil), path...), n), nil
			}
			if visited[r.Number] {
				continue
			}
			if c, err := walk(r.Number); err != nil || c != nil {
				return c, err
			}
		}
		path = path[:len(path)-1]
		return nil, nil
	}
	return walk(n)
}

// blockerGate is the start gate's dependency check (GitHub's native
// "Blocked by" field). It reports wait=true when it handled the issue
// (waiting, or sent to a human) and the worker must not start. Dependencies
// are honoured whoever added them: the issue timeline does not expose the
// actor of a dependency, so the proposal documents that gap.
func (t *tick) blockerGate(ctx context.Context, is github.Issue) (wait bool, err error) {
	n := is.Number
	waiting := hasLabel(is.Labels, labels.Waiting)
	refs, err := t.blockersOf(ctx, n)
	if errors.Is(err, errBlockersUnknown) {
		t.log.Info("triage.blockers_unknown", "issue", n)
		return true, nil
	}
	if err != nil {
		return false, fmt.Errorf("triage gate issue %d: %w", n, err)
	}
	if p := t.parkedOpen(refs); len(p) > 0 && t.l.d.ReleaseParked != nil && t.l.firstRelease(n, p) {
		t.l.d.ReleaseParked(ctx, n)
		delete(t.blockers, n)
		if refs, err = t.blockersOf(ctx, n); errors.Is(err, errBlockersUnknown) {
			t.log.Info("triage.blockers_unknown", "issue", n)
			return true, nil
		} else if err != nil {
			return false, fmt.Errorf("triage gate issue %d: %w", n, err)
		}
	} else if len(p) == 0 {
		t.l.forgetRelease(n)
	}
	var open []github.IssueRef
	for _, r := range refs {
		switch {
		case r.State != github.StateClosed:
			open = append(open, r)
		case r.StateReason == github.ReasonNotPlanned || r.StateReason == github.ReasonDuplicate:
			marker := fmt.Sprintf("<!-- %striage gate=blocker-dropped blocker=%s -->", labels.Prefix, refName(r))
			text := fmt.Sprintf("%s was closed as %s, so ard will not wait for it. A maintainer can remove it from \"Blocked by\" and remove `%s`.",
				refName(r), strings.ReplaceAll(string(r.StateReason), "_", " "), labels.NeedsHuman)
			return true, t.dependencyHuman(ctx, n, waiting, marker, text, "blocker-"+string(r.StateReason))
		}
	}
	if cyc, err := t.findCycle(ctx, n); errors.Is(err, errBlockersUnknown) {
		t.log.Info("triage.blockers_unknown", "issue", n)
		return true, nil
	} else if err != nil {
		return false, fmt.Errorf("triage gate issue %d: %w", n, err)
	} else if cyc != nil {
		parts := make([]string, len(cyc))
		for i, c := range cyc {
			parts[i] = fmt.Sprintf("#%d", c)
		}
		path := strings.Join(parts, " → ")
		marker := fmt.Sprintf("<!-- %striage gate=dependency-cycle path=%s -->", labels.Prefix, strings.Join(parts, ","))
		text := fmt.Sprintf("The \"Blocked by\" dependencies form a cycle: %s. ard cannot order them. A maintainer can break the cycle and remove `%s`.", path, labels.NeedsHuman)
		return true, t.dependencyHuman(ctx, n, waiting, marker, text, "dependency-cycle")
	}
	if len(open) == 0 {
		if waiting {
			if err := t.l.d.Effects.RemoveLabel(ctx, n, labels.Waiting); err != nil {
				return false, fmt.Errorf("triage gate issue %d: remove %s: %w", n, labels.Waiting, err)
			}
		}
		return false, nil
	}
	for _, r := range open {
		if r.Repo != "" && r.State == "" {
			marker := fmt.Sprintf("<!-- %striage gate=blocker-unreadable blocker=%s -->", labels.Prefix, refName(r))
			text := fmt.Sprintf("ard cannot read %s, so it treats it as open and keeps waiting.", refName(r))
			if err := t.postOnce(ctx, n, marker, text); err != nil {
				return false, err
			}
		}
	}
	ids := make([]string, len(open))
	for i, r := range open {
		ids[i] = refName(r)
	}
	sort.Strings(ids)
	marker := fmt.Sprintf("<!-- %striage gate=waiting on=%s -->", labels.Prefix, strings.Join(ids, ","))
	text := fmt.Sprintf("Waiting on %s. ard starts this when they close.", strings.Join(ids, ", "))
	if err := t.postOnce(ctx, n, marker, text); err != nil {
		return false, err
	}
	if !waiting {
		if err := t.l.d.Effects.AddLabels(ctx, n, labels.Waiting); err != nil {
			return false, fmt.Errorf("triage gate issue %d: add %s: %w", n, labels.Waiting, err)
		}
		t.gateEvent(ctx, n, "waiting", "open-blockers", "")
	}
	t.log.Info("triage.gate", "issue", n, "verdict", "waiting", "on", joinRefs(open))
	if len(t.parkedOpen(open)) == len(open) {
		t.log.Info("triage.gate_wait", "issue", n, "reason", "blocked_by_parked", "on", joinRefs(open))
	}
	return true, nil
}

// dependencyHuman posts text once, drops ard:waiting and adds ard:needs-human.
func (t *tick) dependencyHuman(ctx context.Context, n int, waiting bool, marker, text, reason string) error {
	if err := t.postOnce(ctx, n, marker, needsHumanHead+text); err != nil {
		return err
	}
	if waiting {
		if err := t.l.d.Effects.RemoveLabel(ctx, n, labels.Waiting); err != nil {
			return fmt.Errorf("triage gate issue %d: remove %s: %w", n, labels.Waiting, err)
		}
	}
	if err := t.l.d.Effects.AddLabels(ctx, n, labels.NeedsHuman); err != nil {
		return fmt.Errorf("triage gate issue %d: add %s: %w", n, labels.NeedsHuman, err)
	}
	t.gateEvent(ctx, n, "human", reason, "")
	t.log.Info("triage.gate", "issue", n, "verdict", "human", "reason", reason)
	return nil
}

// parkedOpen returns the open same-repository blockers in refs whose mirror
// item carries ard:hold or ard:needs-human, sorted.
func (t *tick) parkedOpen(refs []github.IssueRef) []int {
	m := t.l.d.Mirror
	if m == nil {
		return nil
	}
	var out []int
	for _, r := range refs {
		if r.Repo != "" || r.State == github.StateClosed {
			continue
		}
		if it, ok := m.Get(r.Number); ok && (hasLabel(it.Labels, labels.Hold) || hasLabel(it.Labels, labels.NeedsHuman)) {
			out = append(out, r.Number)
		}
	}
	sort.Ints(out)
	return out
}

// firstRelease reports whether ReleaseParked has not yet been asked about this
// set of parked blockers of n, and remembers it. A set the release could not
// change (a prerequisite link, a link a person added) is not retried every tick.
func (l *Loop) firstRelease(n int, parked []int) bool {
	key := fmt.Sprint(parked)
	l.mu.Lock()
	defer l.mu.Unlock()
	if l.released[n] == key {
		return false
	}
	if l.released == nil {
		l.released = map[int]string{}
	}
	l.released[n] = key
	return true
}

func (l *Loop) forgetRelease(n int) {
	l.mu.Lock()
	delete(l.released, n)
	l.mu.Unlock()
}
