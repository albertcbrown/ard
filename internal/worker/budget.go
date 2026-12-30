package worker

import (
	"context"
	"fmt"
	"path"
	"strings"

	"github.com/bmatcuk/doublestar/v4"

	"github.com/albertcbrown/ard/internal/closeout"
)

// Default per-issue budgets by planned size, in changed lines. L, XL and a
// missing size use the role's diff_max_lines.
const (
	budgetS = 200
	budgetM = 800

	// maxOutside caps the out-of-plan file names in a note.
	maxOutside = 20
)

// Budget returns the changed-line budget of a plan sized size. S and M come
// from override or the defaults; L, XL, a missing or an unknown size use the
// L override, else roleCap.
func Budget(size string, roleCap int, override map[string]int) int {
	pick := func(key string, def int) int {
		if v := override[key]; v > 0 {
			return v
		}
		return def
	}
	switch size {
	case "S":
		return pick("S", budgetS)
	case "M":
		return pick("M", budgetM)
	}
	return pick("L", roleCap)
}

// Scope is the controller's comparison of a change with its plan.
type Scope struct {
	Size   string
	Lines  int
	Budget int
	// Outside are changed paths no planned glob covers (tests and docs
	// excluded), at most maxOutside names, then "and N more".
	Outside []string
	// Over: Lines > Budget. Hold: Lines > 2*Budget under the role cap.
	Over, Hold bool
}

// Note is the one-line PR note, "larger than planned (S, 640 lines, budget
// 200)", or "" when the change is within budget.
func (s Scope) Note() string {
	if !s.Over {
		return ""
	}
	return fmt.Sprintf("larger than planned (%s, %d lines, budget %d)", s.Size, s.Lines, s.Budget)
}

// Empty reports whether there is nothing to tell reviewers.
func (s Scope) Empty() bool { return !s.Over && len(s.Outside) == 0 }

// CheckScope compares the change with the plan. It never decides a hard
// block above roleCap: the existing diff guard holds there first. A missing
// size gives no Over or Hold, since the plan promised nothing.
func CheckScope(size string, globs []string, changed []Change, prLines, roleCap int, override map[string]int) Scope {
	s := Scope{Size: size, Lines: prLines, Budget: Budget(size, roleCap, override)}
	sized := size == "S" || size == "M" || size == "L"
	if sized {
		s.Over = prLines > s.Budget
		s.Hold = prLines > 2*s.Budget && prLines <= roleCap
	}
	if len(globs) == 0 {
		return s
	}
	var out []string
	for _, c := range changed {
		if isTestOrDoc(c.Path) || matchesAny(globs, c.Path) {
			continue
		}
		out = append(out, c.Path)
	}
	if len(out) > maxOutside {
		more := len(out) - maxOutside
		out = append(out[:maxOutside:maxOutside], fmt.Sprintf("and %d more", more))
	}
	s.Outside = out
	return s
}

func matchesAny(globs []string, p string) bool {
	for _, g := range globs {
		if ok, _ := doublestar.Match(g, p); ok {
			return true
		}
	}
	return false
}

// isTestOrDoc is true for test files and documentation, which a plan does not
// list.
func isTestOrDoc(p string) bool {
	if strings.HasSuffix(p, "_test.go") || strings.HasSuffix(p, ".md") {
		return true
	}
	for _, seg := range strings.Split(path.Dir(p), "/") {
		switch seg {
		case "testdata", "test", "tests", "docs":
			return true
		}
	}
	return false
}

// checkScope compares the change with the triage plan's size and files, sets
// jb.scope (the latest round decides) and returns a hold reason when the
// change is over twice its budget. Without a plan record it does nothing.
func (jb *job) checkScope(ctx context.Context, changes []Change, prLines int) string {
	jb.scope, jb.lines = Scope{}, prLines
	a, _, ok, err := closeout.TriageOf(ctx, jb.l.d.Store, jb.is.Number)
	if err != nil {
		jb.log.Warn("worker.scope_failed", "error", err)
		return ""
	}
	if !ok {
		return ""
	}
	jb.scope = CheckScope(a.Size, a.Globs, changes, prLines, jb.role.DiffMaxLines, jb.role.SizeBudget)
	if jb.scope.Over || len(jb.scope.Outside) > 0 {
		jb.log.Info("worker.over_budget", "size", a.Size, "lines", prLines, "budget", jb.scope.Budget, "hold", jb.scope.Hold, "outside", len(jb.scope.Outside))
	}
	if jb.scope.Hold {
		return fmt.Sprintf("diff guard: over_plan_budget: %d changed lines, over twice the budget of %d for a plan sized %s", prLines, jb.scope.Budget, a.Size)
	}
	return ""
}
