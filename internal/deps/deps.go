// Package deps decides which "Blocked by" links ard sets between open issues
// and applies them. The core is pure: Plan merges the engineer's suggestions
// with deterministic file-overlap and migration detection; Apply sets the
// links through an effects writer, remembers them and posts one comment.
package deps

import (
	"fmt"
	"regexp"
	"sort"
	"strings"

	"github.com/albertcbrown/ard/internal/closeout"
	"github.com/albertcbrown/ard/internal/state"
)

// Stage ranks how far along an issue is. Higher goes first.
const (
	StageOther    = 0
	StageApproved = 1
	StageInWork   = 2
	StageInReview = 3
)

// Candidate is an open issue as Plan sees it.
type Candidate struct {
	Number   int
	Open     bool
	Labelled bool // carries an ard: label
	Parked   bool // carries ard:hold or ard:needs-human
	Stage    int
	Priority int // the N of ard:pN; 0 when it has none
	// Files are the repository paths the issue's plan names. Migrations are
	// the new files under a migrations directory that it adds.
	Files      []string
	Migrations []string
}

// Input is everything Plan needs.
type Input struct {
	Target     Candidate
	Suggested  []closeout.BlockedBy // the engineer's list for Target
	Candidates []Candidate          // other issues; Target is skipped if present
	// Current maps an issue to the blockers it has on GitHub now.
	Current map[int][]int
	// Removed holds pairs a person removed: Removed[[2]int{issue, blocker}].
	Removed map[[2]int]bool
}

// Edge says Issue is blocked by Blocker.
type Edge struct {
	Issue, Blocker int
	Kind, Why      string
}

// Result is what Plan decided.
type Result struct {
	Edges []Edge
	Notes []string // dropped suggestions and why, for the log
	// Skipped says which overlap or migration links were not set because the
	// blocker is parked; the deps comment repeats them.
	Skipped []string
	Target  int // the issue Skipped is about
}

// Ignored reports whether a path says nothing about conflicts: agent
// bookkeeping and docs every issue touches.
func Ignored(p string) bool {
	if strings.HasPrefix(p, ".ard/") || strings.HasPrefix(p, ".ard-input/") || strings.HasPrefix(p, "docs/site/") {
		return true
	}
	switch p {
	case "docs/proposal.md", "docs/layout.md", "README.md", "CLAUDE.md", "AGENTS.md", "go.mod", "go.sum":
		return true
	}
	return false
}

func priority(c Candidate) int {
	if c.Priority <= 0 {
		return 1 << 20
	}
	return c.Priority
}

// Order reports whether a goes before b: further along first (in review, in
// work, approved), then the lower ard:p number, then the older issue.
func Order(a, b Candidate) bool {
	if a.Stage != b.Stage {
		return a.Stage > b.Stage
	}
	if pa, pb := priority(a), priority(b); pa != pb {
		return pa < pb
	}
	return a.Number < b.Number
}

func shared(a, b []string, skip func(string) bool) []string {
	in := map[string]bool{}
	for _, p := range a {
		in[p] = true
	}
	var out []string
	for _, p := range b {
		if in[p] && (skip == nil || !skip(p)) {
			out = append(out, p)
			delete(in, p)
		}
	}
	sort.Strings(out)
	return out
}

// Plan returns the links to add. It drops self references, closed and
// unlabelled issues, removed pairs and links that exist; it orders overlap
// and migration pairs; it caps each issue at closeout.MaxBlockedBy blockers.
// Cycle checks need GitHub state and are the caller's (see WouldCycle).
func Plan(in Input) Result {
	res := Result{Target: in.Target.Number}
	cands := map[int]Candidate{}
	for _, c := range in.Candidates {
		if c.Number != in.Target.Number {
			cands[c.Number] = c
		}
	}
	seen := map[[2]int]bool{}
	count := map[int]int{}
	for n, bs := range in.Current {
		count[n] = len(bs)
	}
	has := func(issue, blocker int) bool {
		for _, b := range in.Current[issue] {
			if b == blocker {
				return true
			}
		}
		return false
	}
	parked := map[int]bool{in.Target.Number: in.Target.Parked}
	for n, c := range cands {
		parked[n] = c.Parked
	}
	add := func(issue, blocker int, kind, why string) {
		key := [2]int{issue, blocker}
		switch {
		case parked[blocker] && (kind == closeout.KindOverlap || kind == closeout.KindMigration):
			if seen[key] || has(issue, blocker) {
				return
			}
			seen[key] = true
			note := fmt.Sprintf("not linked to #%d: on hold", blocker)
			if issue == in.Target.Number {
				res.Skipped = append(res.Skipped, note)
			}
			res.Notes = append(res.Notes, fmt.Sprintf("#%d<-#%d skipped: on hold", issue, blocker))
		case seen[key] || has(issue, blocker):
			return
		case has(blocker, issue):
			res.Notes = append(res.Notes, fmt.Sprintf("#%d<-#%d skipped: reverse link exists", issue, blocker))
		case in.Removed[key]:
			res.Notes = append(res.Notes, fmt.Sprintf("#%d<-#%d skipped: a person removed it", issue, blocker))
		case count[issue] >= closeout.MaxBlockedBy:
			res.Notes = append(res.Notes, fmt.Sprintf("#%d<-#%d skipped: %d blockers already", issue, blocker, closeout.MaxBlockedBy))
		default:
			seen[key] = true
			seen[[2]int{blocker, issue}] = true
			count[issue]++
			res.Edges = append(res.Edges, Edge{Issue: issue, Blocker: blocker, Kind: kind, Why: why})
		}
	}
	t := in.Target
	// The engineer's list first: the target is blocked by the suggestion.
	for _, s := range in.Suggested {
		c, ok := cands[s.Issue]
		switch {
		case s.Issue == t.Number:
			res.Notes = append(res.Notes, fmt.Sprintf("suggestion #%d dropped: self reference", s.Issue))
		case !ok || !c.Open:
			res.Notes = append(res.Notes, fmt.Sprintf("suggestion #%d dropped: not an open issue", s.Issue))
		case !c.Labelled:
			res.Notes = append(res.Notes, fmt.Sprintf("suggestion #%d dropped: no ard label", s.Issue))
		default:
			add(t.Number, s.Issue, s.Kind, s.Why)
		}
	}
	nums := make([]int, 0, len(cands))
	for n := range cands {
		nums = append(nums, n)
	}
	sort.Ints(nums)
	for _, n := range nums {
		c := cands[n]
		if !c.Open || !c.Labelled {
			continue
		}
		kind, why := "", ""
		if len(t.Migrations) > 0 && len(c.Migrations) > 0 {
			kind, why = closeout.KindMigration, "both add a database migration"
		} else if fs := shared(t.Files, c.Files, Ignored); len(fs) > 0 {
			kind, why = closeout.KindOverlap, "both edit "+fs[0]
			if len(fs) > 1 {
				why += fmt.Sprintf(" and %d more", len(fs)-1)
			}
		}
		if kind == "" {
			continue
		}
		if Order(c, t) {
			add(t.Number, c.Number, kind, why)
		} else {
			add(c.Number, t.Number, kind, why)
		}
	}
	return res
}

var pathRe = regexp.MustCompile("`([A-Za-z0-9_./-]+)`")

// FilesOf extracts the repository paths a plan names in backticks. exists says
// whether a path is in the tree; a path that is not, under a migrations
// directory, is a new migration. Other unknown paths are ignored.
func FilesOf(plan string, exists func(string) bool) (files, migrations []string) {
	seen := map[string]bool{}
	for _, m := range pathRe.FindAllStringSubmatch(plan, -1) {
		p := strings.TrimPrefix(m[1], "./")
		if seen[p] || !strings.Contains(p, "/") && !strings.Contains(p, ".") {
			continue
		}
		seen[p] = true
		switch {
		case exists(p):
			files = append(files, p)
		case isMigration(p):
			migrations = append(migrations, p)
		}
	}
	sort.Strings(files)
	sort.Strings(migrations)
	return files, migrations
}

func isMigration(p string) bool {
	if !strings.HasSuffix(p, ".sql") {
		return false
	}
	for _, seg := range strings.Split(p, "/")[:strings.Count(p, "/")] {
		if seg == "migrations" {
			return true
		}
	}
	return false
}

// Move is one link PlanRelease wants to change: Issue is blocked by the parked
// Blocker. Reverse makes Blocker wait on Issue instead; otherwise the link is
// only dropped. Reason says why a link is dropped without a reverse.
type Move struct {
	Issue, Blocker int
	Kind, Why      string
	Reverse        bool
	Reason         string
}

// PlanRelease decides what to do with the links of issue to parked blockers.
// Only links ard set (rows in state added, kind overlap or migration) that are
// still live qualify; prerequisite and naming links, and links with no row
// (added by a person), are never touched. The cycle check needs GitHub state
// and is the caller's (see Release).
func PlanRelease(issue int, parked map[int]bool, rows []state.Dep, in Input) []Move {
	count := map[int]int{}
	for n, bs := range in.Current {
		count[n] = len(bs)
	}
	live := func(a, b int) bool {
		for _, x := range in.Current[a] {
			if x == b {
				return true
			}
		}
		return false
	}
	var out []Move
	for _, d := range rows {
		if d.Issue != issue || d.State != state.DepAdded || !parked[d.Blocker] || !live(issue, d.Blocker) ||
			(d.Kind != closeout.KindOverlap && d.Kind != closeout.KindMigration) {
			continue
		}
		m := Move{Issue: issue, Blocker: d.Blocker, Kind: d.Kind, Why: d.Why}
		switch {
		case in.Removed[[2]int{d.Blocker, issue}]:
			m.Reason = "a person removed the reverse link"
		case live(d.Blocker, issue):
			m.Reason = "the reverse link exists"
		case count[d.Blocker] >= closeout.MaxBlockedBy:
			m.Reason = fmt.Sprintf("it has %d blockers already", closeout.MaxBlockedBy)
		default:
			m.Reverse = true
			count[d.Blocker]++
		}
		out = append(out, m)
	}
	sort.Slice(out, func(i, j int) bool { return out[i].Blocker < out[j].Blocker })
	return out
}
