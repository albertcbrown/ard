package digest

import (
	"fmt"
	"github.com/albertcbrown/ard/internal/timefmt"
	"regexp"
	"sort"
	"strings"
	"time"

	"github.com/albertcbrown/ard/internal/state"
)

// Data is what one digest reports. Day is the display-zone day covered (2006-01-02).
type Data struct {
	Day   string
	Queue map[string]int
	// WaitingInputs counts open issues held for human-provided inputs.
	WaitingInputs int
	// Escalated counts open issues held by a triage.needs_human rule, by
	// gate reason (size, risk, area, no-size-risk).
	Escalated map[string]int
	// WaitingDeps counts open issues labelled ard:waiting (blocked by an open
	// dependency).
	WaitingDeps int
	Jobs        map[state.RoleKey]state.JobCounts
	Spend       map[state.RoleKey]state.Spend
	Total       state.Spend

	// Shipped lists the day's merged PRs and issues closed as completed, at
	// most maxRows; ShippedMore counts the rest.
	Shipped     []Row
	ShippedMore int
	// Waiting lists what waits on a person now, at most maxRows.
	Waiting     []WaitRow
	WaitingMore int
	// Merged counts ard's merged PRs of the day; MergedCostUSD is the total
	// cost of their issues. MedianPRSecs is nil when no PR opened that day.
	Merged        int
	MergedCostUSD float64
	MedianPRSecs  *int64
}

// maxRows caps the rows of the Shipped and Waiting on you sections.
const maxRows = 20

// Row is one shipped item: an issue, its PR (0 for none) and its total cost.
type Row struct {
	Issue, PR int
	CostUSD   float64
	Lines     int // changed lines of the PR; 0 when unknown
}

// WaitRow is one issue waiting on a person. Reason is a label or state name.
type WaitRow struct {
	Issue  int
	Reason string
	Waited time.Duration
}

func fmtWait(d time.Duration) string {
	if d < 0 {
		d = 0
	}
	m := int(d.Minutes())
	switch {
	case m >= 24*60:
		return fmt.Sprintf("%dd %dh", m/(24*60), m%(24*60)/60)
	case m >= 60:
		return fmt.Sprintf("%dh %dm", m/60, m%60)
	}
	return fmt.Sprintf("%dm", m)
}

func (d Data) counts() (jobs, failed int) {
	for _, c := range d.Jobs {
		jobs += c.Done + c.Failed
		failed += c.Failed
	}
	return
}

var safeName = regexp.MustCompile(`^[a-z0-9._/:-]+$`)

func safe(s string) string {
	if safeName.MatchString(s) {
		return s
	}
	return "?"
}

// Render is the digest comment. It holds only numbers, the day and label and
// role names; no agent text, no issue titles and no "@".
func Render(d Data) string {
	var b strings.Builder
	fmt.Fprintf(&b, "<!-- ard:digest day=%s -->\n", safe(d.Day))
	fmt.Fprintf(&b, "**ard · daily digest for %s (%s)**\n\n", safe(d.Day), timefmt.Current().DayAbbr(d.Day))

	b.WriteString("**Queue depth** (open issues by label)\n\n")
	if len(d.Queue) == 0 {
		b.WriteString("No open issue carries an `ard:` label.\n")
	} else {
		b.WriteString("| Label | Issues |\n|---|---|\n")
		names := make([]string, 0, len(d.Queue))
		for n := range d.Queue {
			names = append(names, n)
		}
		sort.Strings(names)
		for _, n := range names {
			fmt.Fprintf(&b, "| `%s` | %d |\n", safe(n), d.Queue[n])
		}
	}

	if d.WaitingInputs > 0 {
		fmt.Fprintf(&b, "\n**Waiting for inputs:** %d\n", d.WaitingInputs)
	}

	if len(d.Escalated) > 0 {
		var parts []string
		for _, r := range []string{"size", "risk", "area", "no-size-risk"} {
			if d.Escalated[r] > 0 {
				parts = append(parts, fmt.Sprintf("%s %d", r, d.Escalated[r]))
			}
		}
		fmt.Fprintf(&b, "\n**Held for a human by triage rules:** %s\n", strings.Join(parts, ", "))
	}

	if d.WaitingDeps > 0 {
		fmt.Fprintf(&b, "\n**Waiting on dependencies:** %d\n", d.WaitingDeps)
	}

	jobs, failed := d.counts()
	fmt.Fprintf(&b, "\n**Jobs run:** %d\n\n**Failures:** %d\n", jobs, failed)
	keys := make([]state.RoleKey, 0, len(d.Jobs))
	for k, c := range d.Jobs {
		if c.Failed > 0 {
			keys = append(keys, k)
		}
	}
	sort.Slice(keys, func(i, j int) bool {
		if keys[i].Stage != keys[j].Stage {
			return keys[i].Stage < keys[j].Stage
		}
		return keys[i].Role < keys[j].Role
	})
	if len(keys) > 0 {
		b.WriteString("\n| Role | Failed |\n|---|---|\n")
		for _, k := range keys {
			fmt.Fprintf(&b, "| %s/%s | %d |\n", safe(k.Stage), safe(k.Role), d.Jobs[k].Failed)
		}
	}

	fmt.Fprintf(&b, "\n**Spend:** $%.2f", d.Total.USD)
	if d.Total.Unpriced > 0 {
		fmt.Fprintf(&b, " (%d steps reported no cost and count as $0)", d.Total.Unpriced)
	}
	b.WriteString("\n\n**Shipped**\n\n")
	if len(d.Shipped) == 0 {
		b.WriteString("none\n")
	}
	for i, r := range d.Shipped {
		if i >= maxRows {
			break
		}
		b.WriteString("- ")
		if r.Issue > 0 {
			fmt.Fprintf(&b, "#%d", r.Issue)
		}
		if r.PR > 0 {
			if r.Issue > 0 {
				b.WriteString(" · ")
			}
			fmt.Fprintf(&b, "PR #%d", r.PR)
		}
		if r.Lines > 0 {
			fmt.Fprintf(&b, " · %d lines", r.Lines)
		}
		fmt.Fprintf(&b, " · $%.2f\n", r.CostUSD)
	}
	if more := d.ShippedMore + max(len(d.Shipped)-maxRows, 0); more > 0 {
		fmt.Fprintf(&b, "- and %d more\n", more)
	}

	b.WriteString("\n**Waiting on you**\n\n")
	if len(d.Waiting) == 0 {
		b.WriteString("none\n")
	}
	for i, r := range d.Waiting {
		if i >= maxRows {
			break
		}
		fmt.Fprintf(&b, "- #%d · %s · %s\n", r.Issue, safe(r.Reason), fmtWait(r.Waited))
	}
	if more := d.WaitingMore + max(len(d.Waiting)-maxRows, 0); more > 0 {
		fmt.Fprintf(&b, "- and %d more\n", more)
	}

	b.WriteString("\n**Progress**\n\n")
	fmt.Fprintf(&b, "- Merged PRs: %d\n", d.Merged)
	if d.Merged > 0 {
		fmt.Fprintf(&b, "- Cost per merged PR: $%.2f\n", d.MergedCostUSD/float64(d.Merged))
	} else {
		b.WriteString("- Cost per merged PR: n/a\n")
	}
	if d.MedianPRSecs != nil {
		fmt.Fprintf(&b, "- Median time from `ard:pending` to PR opened: %s\n", fmtWait(time.Duration(*d.MedianPRSecs)*time.Second))
	} else {
		b.WriteString("- Median time from `ard:pending` to PR opened: n/a\n")
	}

	b.WriteString("\nOn a subscription the dollar figure is an estimate.\n")
	return b.String()
}
