package closeout

import (
	"context"
	"fmt"
	"slices"

	"github.com/albertcbrown/ard/internal/github"
)

// maxCycleWalk bounds the cycle search over "Blocked by" links.
const maxCycleWalk = 50

// waitDecision decides whether a blocked triage role waits for its issue's
// open "Blocked by" links. It returns the open in-repo blockers (ascending)
// when the issue waits. Otherwise it returns no blockers and, when there is
// something to say, the comment line that says why ard will not wait. It
// reads the links live, also in dry-run. It never adds a link.
func waitDecision(ctx context.Context, j Job, rf RoleFile, d Deps, n int) ([]int, string) {
	if d.BlockedBy == nil {
		return nil, ""
	}
	refs, err := d.BlockedBy(ctx, n)
	if err != nil {
		d.log().Warn("closeout.blockedby_read_failed", "job", j.ID, "issue", n, "error", err)
		return nil, `ard will not wait: it could not read the "Blocked by" links.`
	}
	var open []int
	linked := map[int]bool{}
	for _, r := range refs {
		if r.Repo != "" {
			continue
		}
		linked[r.Number] = true
		switch {
		case r.State != github.StateClosed:
			open = append(open, r.Number)
		case r.StateReason == github.ReasonNotPlanned:
			return nil, fmt.Sprintf("ard will not wait: #%d was closed as not planned.", r.Number)
		case r.StateReason == github.ReasonDuplicate:
			return nil, fmt.Sprintf("ard will not wait: #%d was closed as duplicate.", r.Number)
		}
	}
	if len(open) == 0 {
		return nil, ""
	}
	slices.Sort(open)
	for _, b := range open {
		path, err := cyclePath(ctx, d.BlockedBy, n, b)
		if err != nil {
			d.log().Warn("closeout.blockedby_read_failed", "job", j.ID, "issue", b, "error", err)
			return nil, `ard will not wait: it could not read the "Blocked by" links.`
		}
		if path != nil {
			s := fmt.Sprintf("#%d", n)
			for _, p := range path {
				s += fmt.Sprintf(" → #%d", p)
			}
			return nil, `ard will not wait: the "Blocked by" links form a cycle: ` + s + "."
		}
	}
	if j.Role == "engineer" {
		for _, bb := range rf.BlockedBy {
			if bb.Kind == KindPrerequisite && !linked[bb.Issue] {
				return nil, fmt.Sprintf(`ard will not wait: #%d is a prerequisite but is not under "Blocked by".`, bb.Issue)
			}
		}
	}
	return open, ""
}

// cyclePath looks for a chain of "Blocked by" links from blocker back to
// issue. It returns the chain after issue (blocker first, ending in issue) or
// nil when there is none. A search that hits maxCycleWalk reads counts as no
// cycle.
func cyclePath(ctx context.Context, read func(context.Context, int) ([]github.IssueRef, error), issue, blocker int) ([]int, error) {
	visited := map[int]bool{}
	var walk func(cur int, path []int) ([]int, error)
	walk = func(cur int, path []int) ([]int, error) {
		path = append(slices.Clone(path), cur)
		if cur == issue {
			return path, nil
		}
		if visited[cur] || len(visited) >= maxCycleWalk {
			return nil, nil
		}
		visited[cur] = true
		refs, err := read(ctx, cur)
		if err != nil {
			return nil, err
		}
		for _, r := range refs {
			if r.Repo != "" || r.State == github.StateClosed {
				continue
			}
			if p, err := walk(r.Number, path); err != nil || p != nil {
				return p, err
			}
		}
		return nil, nil
	}
	return walk(blocker, nil)
}
