package deps

import (
	"context"
	"fmt"
	"log/slog"
	"sort"
	"strings"
	"sync"

	"github.com/albertcbrown/ard/internal/github"
	"github.com/albertcbrown/ard/internal/state"
)

// Marker starts every dependency comment so a reader can tell it is ard's.
const Marker = "<!-- ard:deps -->"

// maxWalk bounds the cycle search: issues visited.
const maxWalk = 50

// Effects is the write side Apply needs; effects.Effects satisfies it, so
// dry-run logs only.
type Effects interface {
	AddBlockedBy(ctx context.Context, n, blocker int) error
	DeleteBlockedBy(ctx context.Context, n, blocker int) error
	CreateComment(ctx context.Context, n int, body string) (github.Comment, error)
	DryRun() bool
}

// Store is the state Apply needs; *state.Store satisfies it.
type Store interface {
	RecordDepAdded(ctx context.Context, d state.Dep) error
	MarkDepRemoved(ctx context.Context, issue, blocker int) error
	DepsOf(ctx context.Context, issue int) ([]state.Dep, error)
	DepComment(ctx context.Context, issue int) (string, bool, error)
	PutDepComment(ctx context.Context, issue int, body string) error
}

// BlockersOf reads the same-repository blockers of n from GitHub.
type BlockersOf func(ctx context.Context, n int) ([]int, error)

// WouldCycle reports whether making issue blocked by blocker would close a
// cycle: blocker already depends on issue, through GitHub's links or the
// pending edges. A search that hits maxWalk is treated as no cycle.
func WouldCycle(ctx context.Context, blockers BlockersOf, pending []Edge, issue, blocker int) (bool, error) {
	visited := map[int]bool{}
	var walk func(cur int) (bool, error)
	walk = func(cur int) (bool, error) {
		if cur == issue {
			return true, nil
		}
		if visited[cur] || len(visited) >= maxWalk {
			return false, nil
		}
		visited[cur] = true
		next, err := blockers(ctx, cur)
		if err != nil {
			return false, err
		}
		for _, e := range pending {
			if e.Issue == cur {
				next = append(next, e.Blocker)
			}
		}
		for _, b := range next {
			if c, err := walk(b); err != nil || c {
				return c, err
			}
		}
		return false, nil
	}
	return walk(blocker)
}

// mu serialises cycle check and add across close-outs in one controller.
var mu sync.Mutex

// Apply sets the links of res, records them, and posts one comment on each
// issue whose set of links changed. A failure on one link is logged and does
// not stop the rest. Links ard recorded as added but gone from GitHub are
// marked removed first: a person removed them, and they are never re-added
// (Input.Removed must be built from the store after Sync).
func Apply(ctx context.Context, fx Effects, st Store, blockers BlockersOf, res Result) {
	mu.Lock()
	defer mu.Unlock()
	for _, note := range res.Notes {
		slog.Info("deps: skipped", "note", note)
	}
	var done []Edge
	touched := map[int]bool{}
	for _, e := range res.Edges {
		cyc, err := WouldCycle(ctx, blockers, done, e.Issue, e.Blocker)
		if err != nil {
			slog.Warn("deps: cycle check failed", "issue", e.Issue, "blocker", e.Blocker, "err", err)
			continue
		}
		if cyc {
			slog.Info("deps: skipped, would close a cycle", "issue", e.Issue, "blocker", e.Blocker)
			continue
		}
		if err := fx.AddBlockedBy(ctx, e.Issue, e.Blocker); err != nil {
			slog.Warn("deps: add blocked by failed", "issue", e.Issue, "blocker", e.Blocker, "err", err)
			continue
		}
		if fx.DryRun() {
			continue // logged by the effect layer; no state, no comment
		}
		if err := st.RecordDepAdded(ctx, state.Dep{Issue: e.Issue, Blocker: e.Blocker, Kind: e.Kind, Why: e.Why}); err != nil {
			slog.Warn("deps: record failed", "issue", e.Issue, "err", err)
		}
		done = append(done, e)
		touched[e.Issue] = true
	}
	target := res.Target
	if len(res.Skipped) > 0 && !fx.DryRun() {
		touched[target] = true
	}
	issues := make([]int, 0, len(touched))
	for n := range touched {
		issues = append(issues, n)
	}
	sort.Ints(issues)
	for _, n := range issues {
		var notes []string
		if n == target {
			notes = res.Skipped
		}
		if err := comment(ctx, fx, st, n, notes...); err != nil {
			slog.Warn("deps: comment failed", "issue", n, "err", err)
		}
	}
}

// Release applies the moves PlanRelease made: each link to a parked blocker is
// deleted and recorded as removed; a reversed link makes the parked issue wait
// on the other one unless that would close a cycle, in which case the link is
// only dropped. It posts one comment per touched issue. A failed delete leaves
// state unrecorded. Dry-run deletes nothing and records nothing.
func Release(ctx context.Context, fx Effects, st Store, blockers BlockersOf, moves []Move) {
	mu.Lock()
	defer mu.Unlock()
	deleted := map[[2]int]bool{}
	var added []Edge
	hide := func(ctx context.Context, n int) ([]int, error) {
		bs, err := blockers(ctx, n)
		if err != nil {
			return nil, err
		}
		var out []int
		for _, b := range bs {
			if !deleted[[2]int{n, b}] {
				out = append(out, b)
			}
		}
		return out, nil
	}
	notes := map[int][]string{}
	touched := map[int]bool{}
	for _, m := range moves {
		reverse := m.Reverse
		key := [2]int{m.Issue, m.Blocker}
		deleted[key] = true // the cycle check below sees the link as gone
		if reverse {
			cyc, err := WouldCycle(ctx, hide, added, m.Blocker, m.Issue)
			if err != nil {
				slog.Warn("deps: cycle check failed", "issue", m.Issue, "blocker", m.Blocker, "err", err)
				delete(deleted, key)
				continue
			}
			reverse = !cyc
		}
		if err := fx.DeleteBlockedBy(ctx, m.Issue, m.Blocker); err != nil {
			slog.Warn("deps: delete blocked by failed", "issue", m.Issue, "blocker", m.Blocker, "err", err)
			delete(deleted, key)
			continue
		}
		if fx.DryRun() {
			delete(deleted, key)
			continue // logged by the effect layer; no state, no comment
		}
		if err := st.MarkDepRemoved(ctx, m.Issue, m.Blocker); err != nil {
			slog.Warn("deps: record failed", "issue", m.Issue, "err", err)
		}
		touched[m.Issue] = true
		note := fmt.Sprintf("ard removed the link to #%d: it is on hold.", m.Blocker)
		if reverse {
			if err := fx.AddBlockedBy(ctx, m.Blocker, m.Issue); err != nil {
				slog.Warn("deps: reverse link failed", "issue", m.Blocker, "blocker", m.Issue, "err", err)
				reverse = false
			}
		}
		if reverse {
			if err := st.RecordDepAdded(ctx, state.Dep{Issue: m.Blocker, Blocker: m.Issue, Kind: m.Kind, Why: m.Why}); err != nil {
				slog.Warn("deps: record failed", "issue", m.Blocker, "err", err)
			}
			added = append(added, Edge{Issue: m.Blocker, Blocker: m.Issue, Kind: m.Kind, Why: m.Why})
			touched[m.Blocker] = true
			note = fmt.Sprintf("ard removed the link to #%d: it is on hold, so #%d now waits on this issue instead.", m.Blocker, m.Blocker)
		}
		notes[m.Issue] = append(notes[m.Issue], note)
	}
	issues := make([]int, 0, len(touched))
	for n := range touched {
		issues = append(issues, n)
	}
	sort.Ints(issues)
	for _, n := range issues {
		if err := comment(ctx, fx, st, n, notes[n]...); err != nil {
			slog.Warn("deps: comment failed", "issue", n, "err", err)
		}
	}
}

// Sync marks every link ard added to issue that is gone from live as removed.
func Sync(ctx context.Context, st Store, issue int, live []int) error {
	rows, err := st.DepsOf(ctx, issue)
	if err != nil {
		return err
	}
	on := map[int]bool{}
	for _, b := range live {
		on[b] = true
	}
	for _, d := range rows {
		if d.State == state.DepAdded && !on[d.Blocker] {
			if err := st.MarkDepRemoved(ctx, issue, d.Blocker); err != nil {
				return err
			}
		}
	}
	return nil
}

// CommentBody renders the single dependency comment of an issue.
func CommentBody(rows []state.Dep) string {
	var b strings.Builder
	b.WriteString(Marker + "\n")
	for _, d := range rows {
		if d.State != state.DepAdded {
			continue
		}
		fmt.Fprintf(&b, "ard marked this blocked by #%d (%s: %s). Remove it in the sidebar if that's wrong.\n", d.Blocker, d.Kind, d.Why)
	}
	return b.String()
}

// comment posts the comment unless the same text was already posted: the
// Writer cannot edit comments, so a changed set posts the new full list once.
func comment(ctx context.Context, fx Effects, st Store, n int, notes ...string) error {
	rows, err := st.DepsOf(ctx, n)
	if err != nil {
		return err
	}
	body := CommentBody(rows)
	for _, note := range notes {
		body += note + "\n"
	}
	if old, ok, err := st.DepComment(ctx, n); err != nil {
		return err
	} else if ok && old == body {
		return nil
	}
	if _, err := fx.CreateComment(ctx, n, body); err != nil {
		return err
	}
	return st.PutDepComment(ctx, n, body)
}
