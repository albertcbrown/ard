package deps

import (
	"context"
	"fmt"
	"log/slog"
	"sort"
	"strings"

	"github.com/albertcbrown/ard/internal/closeout"
	"github.com/albertcbrown/ard/internal/github"
	"github.com/albertcbrown/ard/internal/labels"
	"github.com/albertcbrown/ard/internal/state"
)

// MaxCandidates bounds the other issues one run looks at.
const MaxCandidates = 50

// Runner gathers GitHub and repository facts, then plans and applies the links
// for one issue. Every field is required.
type Runner struct {
	// Issues lists open issues (github.Reader.ListIssues, state open).
	Issues func(ctx context.Context) ([]github.Issue, error)
	// BlockedBy is github.Reader.BlockedBy.
	BlockedBy func(ctx context.Context, n int) ([]github.IssueRef, error)
	// PlanText returns .ard/<n>/plan.md on main; ok is false when it has none.
	PlanText func(ctx context.Context, n int) (text string, ok bool, err error)
	// Exists reports whether a path is in the tree of main.
	Exists  func(ctx context.Context, path string) bool
	Store   Store
	Effects Effects
}

// stageOf ranks an issue by its labels: in review, in work, approved.
func stageOf(ls []string) int {
	st := StageOther
	for _, l := range ls {
		p, ok := labels.Parse(l)
		switch {
		case ok && p.Kind == labels.KindRole && p.Stage == labels.StageReview:
			st = max(st, StageInReview)
		case ok && p.Kind == labels.KindRole && p.Stage == labels.StageWorker:
			st = max(st, StageInWork)
		case ok && p.Name == labels.Approved:
			st = max(st, StageApproved)
		}
	}
	return st
}

func hasARD(ls []string) bool {
	for _, l := range ls {
		if strings.HasPrefix(strings.ToLower(l), labels.Prefix) {
			return true
		}
	}
	return false
}

// parked reports whether the labels park an issue: ard:hold or ard:needs-human.
func parked(ls []string) bool {
	for _, l := range ls {
		if strings.EqualFold(l, labels.Hold) || strings.EqualFold(l, labels.NeedsHuman) {
			return true
		}
	}
	return false
}

// liveFunc returns a reader of the same-repository blockers of an issue on
// GitHub, caching each answer for the life of one run.
func (r *Runner) liveFunc(ctx context.Context) func(n int) ([]int, error) {
	live := map[int][]int{}
	return func(n int) ([]int, error) {
		if b, ok := live[n]; ok {
			return b, nil
		}
		refs, err := r.BlockedBy(ctx, n)
		if err != nil {
			return nil, fmt.Errorf("blocked by %d: %w", n, err)
		}
		var out []int
		for _, ref := range refs {
			if ref.Repo == "" {
				out = append(out, ref.Number)
			}
		}
		live[n] = out
		return out, nil
	}
}

// Release reverses or drops the overlap and migration links ard set on issue n
// to blockers that are parked (ard:hold or ard:needs-human). Failures are
// logged and never returned: the gate must not fail on a missing release.
func (r *Runner) Release(ctx context.Context, n int) {
	if err := r.release(ctx, n); err != nil {
		slog.Warn("deps: release failed", "issue", n, "err", err)
	}
}

func (r *Runner) release(ctx context.Context, n int) error {
	issues, err := r.Issues(ctx)
	if err != nil {
		return fmt.Errorf("list issues: %w", err)
	}
	parkedIssue := map[int]bool{}
	for _, is := range issues {
		if !is.IsPR && is.State == github.StateOpen && parked(is.Labels) {
			parkedIssue[is.Number] = true
		}
	}
	liveOf := r.liveFunc(ctx)
	cur, err := liveOf(n)
	if err != nil {
		return err
	}
	in := Input{Current: map[int][]int{n: cur}, Removed: map[[2]int]bool{}}
	isParked := map[int]bool{}
	for _, b := range cur {
		if parkedIssue[b] {
			isParked[b] = true
		}
	}
	if len(isParked) == 0 {
		return nil
	}
	for _, num := range append([]int{n}, keys(isParked)...) {
		bs, err := liveOf(num)
		if err != nil {
			return err
		}
		in.Current[num] = bs
		if err := Sync(ctx, r.Store, num, bs); err != nil {
			return err
		}
		rows, err := r.Store.DepsOf(ctx, num)
		if err != nil {
			return err
		}
		for _, d := range rows {
			if d.State == state.DepRemoved {
				in.Removed[[2]int{d.Issue, d.Blocker}] = true
			}
		}
	}
	rows, err := r.Store.DepsOf(ctx, n)
	if err != nil {
		return err
	}
	moves := PlanRelease(n, isParked, rows, in)
	Release(ctx, r.Effects, r.Store, func(ctx context.Context, x int) ([]int, error) { return liveOf(x) }, moves)
	return nil
}

func keys(m map[int]bool) []int {
	out := make([]int, 0, len(m))
	for k := range m {
		out = append(out, k)
	}
	sort.Ints(out)
	return out
}

// Run suggests and sets the links for target. Failures are logged and never
// returned to the caller: a missing link must not fail a close-out.
func (r *Runner) Run(ctx context.Context, target int, suggested []closeout.BlockedBy) {
	if err := r.run(ctx, target, suggested); err != nil {
		slog.Warn("deps: run failed", "issue", target, "err", err)
	}
}

func (r *Runner) run(ctx context.Context, target int, suggested []closeout.BlockedBy) error {
	issues, err := r.Issues(ctx)
	if err != nil {
		return fmt.Errorf("list issues: %w", err)
	}
	liveOf := r.liveFunc(ctx)
	build := func(is github.Issue) (Candidate, error) {
		c := Candidate{Number: is.Number, Open: is.State == github.StateOpen && !is.IsPR, Labelled: hasARD(is.Labels), Parked: parked(is.Labels),
			Stage: stageOf(is.Labels), Priority: labels.Priority(is.Labels) + 1}
		text, ok, err := r.PlanText(ctx, is.Number)
		if err != nil {
			return c, fmt.Errorf("plan of %d: %w", is.Number, err)
		}
		if ok {
			c.Files, c.Migrations = FilesOf(text, func(p string) bool { return r.Exists(ctx, p) })
		}
		return c, nil
	}
	in := Input{Suggested: suggested, Current: map[int][]int{}, Removed: map[[2]int]bool{}}
	var found bool
	for _, is := range issues {
		if is.IsPR || is.State != github.StateOpen || !hasARD(is.Labels) {
			continue
		}
		if is.Number == target {
			if in.Target, err = build(is); err != nil {
				return err
			}
			found = true
			continue
		}
		if len(in.Candidates) >= MaxCandidates {
			continue
		}
		c, err := build(is)
		if err != nil {
			slog.Warn("deps: candidate skipped", "issue", is.Number, "err", err)
			continue
		}
		in.Candidates = append(in.Candidates, c)
	}
	if !found {
		return fmt.Errorf("issue %d is not open with an ard label", target)
	}
	// Candidates the engineer named that are not in the list are unknown to
	// Plan, which drops them with a note.
	for _, c := range append([]Candidate{in.Target}, in.Candidates...) {
		cur, err := liveOf(c.Number)
		if err != nil {
			return err
		}
		in.Current[c.Number] = cur
		if err := Sync(ctx, r.Store, c.Number, cur); err != nil {
			return err
		}
		rows, err := r.Store.DepsOf(ctx, c.Number)
		if err != nil {
			return err
		}
		for _, d := range rows {
			if d.State == state.DepRemoved {
				in.Removed[[2]int{d.Issue, d.Blocker}] = true
			}
		}
	}
	res := Plan(in)
	Apply(ctx, r.Effects, r.Store, func(ctx context.Context, n int) ([]int, error) { return liveOf(n) }, res)
	return nil
}
