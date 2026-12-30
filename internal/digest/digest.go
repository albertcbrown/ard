// Package digest posts the daily status-issue digest: queue depth by label,
// jobs run, failures and spend for the previous day in the display zone.
package digest

import (
	"context"
	"encoding/json"
	"fmt"
	"github.com/albertcbrown/ard/internal/timefmt"
	"log/slog"
	"sort"
	"strings"
	"sync"
	"time"

	"github.com/albertcbrown/ard/internal/closeout"
	"github.com/albertcbrown/ard/internal/config"
	"github.com/albertcbrown/ard/internal/controller"
	"github.com/albertcbrown/ard/internal/github"
	"github.com/albertcbrown/ard/internal/labels"
	"github.com/albertcbrown/ard/internal/mirror"
	"github.com/albertcbrown/ard/internal/state"
	"github.com/albertcbrown/ard/internal/triagelevel"
)

// Name is the digest loop's name, as --loops spells it.
const Name = "digest"

// Store is the part of *state.Store the loop uses.
type Store interface {
	AppendEvent(ctx context.Context, e state.Event) error
	Events(ctx context.Context, f state.EventFilter) ([]state.Event, error)
	CountEndedSince(ctx context.Context, since, until time.Time) (map[state.RoleKey]state.JobCounts, error)
	SpendBetween(ctx context.Context, from, to time.Time) (map[state.RoleKey]state.Spend, state.Spend, error)
	PRJobsBetween(ctx context.Context, from, to time.Time) ([]state.PRJob, error)
	IssueCost(ctx context.Context, issue int) (usd float64, unpriced int, err error)
}

// Mirror is the part of *mirror.Mirror the loop uses.
type Mirror interface {
	Open() []mirror.Item
	Closed() []mirror.Item
}

// Reader lists issues for the queue depth.
type Reader interface {
	ListIssues(ctx context.Context, o github.ListIssuesOpts) ([]github.Issue, error)
}

// Effects is the part of effects.Effects the loop uses.
type Effects interface {
	CreateComment(ctx context.Context, n int, body string) (github.Comment, error)
	DryRun() bool
}

// Deps are the loop's collaborators. StatusIssue returns 0 until the status
// issue is known. Now nil means time.Now; Log nil means slog.Default.
type Deps struct {
	Store       Store
	Reader      Reader
	Mirror      Mirror // nil: the Shipped and Waiting sections are empty
	Effects     Effects
	StatusIssue func() int
	Log         *slog.Logger
	Now         func() time.Time
}

// Loop posts one digest comment per display-zone day. The digest event written after
// the comment is the marker that keeps a restart from posting it again.
type Loop struct {
	d  Deps
	mu sync.Mutex
}

// NewLoop builds the digest loop.
func NewLoop(d Deps) *Loop {
	if d.Now == nil {
		d.Now = time.Now
	}
	if d.Log == nil {
		d.Log = slog.Default()
	}
	return &Loop{d: d}
}

// Name implements controller.Loop.
func (*Loop) Name() string { return Name }

// Interval implements controller.Loop.
func (*Loop) Interval(*config.Resolved) time.Duration { return 10 * time.Minute }

// Claims is false: the digest is bookkeeping and runs while paused.
func (*Loop) Claims() bool { return false }

var _ controller.Loop = (*Loop)(nil)

// Tick posts today's digest when it is not yet posted.
func (l *Loop) Tick(ctx context.Context, env controller.Env) error {
	l.mu.Lock()
	defer l.mu.Unlock()
	issue := l.d.StatusIssue()
	if issue == 0 {
		return nil
	}
	zone := timefmt.Current()
	today := zone.DayStart(l.d.Now())
	from := zone.DayStart(today.Add(-time.Hour))
	day := zone.Day(from)

	evs, err := l.d.Store.Events(ctx, state.EventFilter{Kind: state.EventDigest, Since: today})
	if err != nil {
		return fmt.Errorf("digest: read events: %w", err)
	}
	for _, e := range evs {
		var d struct {
			Day string `json:"day"`
		}
		if json.Unmarshal(e.Data, &d) == nil && d.Day == day {
			return nil
		}
	}

	issues, err := l.d.Reader.ListIssues(ctx, github.ListIssuesOpts{State: github.StateOpen})
	if err != nil {
		return fmt.Errorf("digest: list issues: %w", err)
	}
	queue := map[string]int{}
	waiting, err := l.waitingInputs(ctx)
	if err != nil {
		return err
	}
	held, err := l.heldByRule(ctx)
	if err != nil {
		return err
	}
	nWaiting, nDeps := 0, 0
	var escalated map[string]int
	for _, is := range issues {
		if is.IsPR {
			continue
		}
		if r := held[is.Number]; r != "" && hasLabel(is.Labels, labels.NeedsHuman) {
			if escalated == nil {
				escalated = map[string]int{}
			}
			escalated[r]++
		}
		if waiting[is.Number] {
			nWaiting++
		}
		for _, lb := range is.Labels {
			if lb == labels.Waiting {
				nDeps++
			}
			if strings.HasPrefix(lb, labels.Prefix) {
				queue[lb]++
			}
		}
	}
	jobs, err := l.d.Store.CountEndedSince(ctx, from, today)
	if err != nil {
		return fmt.Errorf("digest: count jobs: %w", err)
	}
	perSpend, spend, err := l.d.Store.SpendBetween(ctx, from, today)
	if err != nil {
		return fmt.Errorf("digest: read spend: %w", err)
	}
	data := Data{Day: day, Queue: queue, WaitingInputs: nWaiting, Escalated: escalated, WaitingDeps: nDeps, Jobs: jobs, Spend: perSpend, Total: spend}
	if err := l.fillSections(ctx, &data, from, today, env.Cfg != nil && env.Cfg.RequireApproval); err != nil {
		return err
	}
	if l.d.Effects.DryRun() {
		l.d.Log.Info("digest.notice", "day", day)
		return nil
	}
	if _, err := l.d.Effects.CreateComment(ctx, issue, Render(data)); err != nil {
		l.d.Log.Error("digest.post_failed", "day", day, "error", err)
		return nil
	}
	nJobs, nFail := data.counts()
	ev, _ := json.Marshal(map[string]any{
		"day": day, "jobs": nJobs, "failures": nFail, "spend_usd": spend.USD, "unpriced": spend.Unpriced,
		"shipped": len(data.Shipped) + data.ShippedMore, "waiting": len(data.Waiting) + data.WaitingMore, "merged": data.Merged,
	})
	if err := l.d.Store.AppendEvent(ctx, state.Event{At: l.d.Now(), Kind: state.EventDigest, Data: ev}); err != nil {
		l.d.Log.Error("digest.unrecorded", "day", day, "error", err)
	}
	return nil
}

// waitingInputs returns the issues whose newest gate event says the triage gate
// is waiting for human-provided inputs.
func (l *Loop) waitingInputs(ctx context.Context) (map[int]bool, error) {
	es, err := l.d.Store.Events(ctx, state.EventFilter{Kind: state.EventGate})
	if err != nil {
		return nil, fmt.Errorf("digest: read gate events: %w", err)
	}
	waiting := map[int]bool{}
	for _, e := range es {
		var d struct {
			Reason string `json:"reason"`
		}
		_ = json.Unmarshal(e.Data, &d)
		waiting[e.Issue] = d.Reason == "waiting-for-inputs"
	}
	return waiting, nil
}

// heldByRule returns, per issue, the triage.needs_human reason of its newest
// escalation gate event ("" when none). The caller counts only issues that
// still carry ard:needs-human.
func (l *Loop) heldByRule(ctx context.Context) (map[int]string, error) {
	es, err := l.d.Store.Events(ctx, state.EventFilter{Kind: state.EventGate})
	if err != nil {
		return nil, fmt.Errorf("digest: read gate events: %w", err)
	}
	held := map[int]string{}
	for _, e := range es {
		var d struct {
			Reason string `json:"reason"`
		}
		_ = json.Unmarshal(e.Data, &d)
		held[e.Issue] = ""
		if triagelevel.IsEscalation(d.Reason) {
			held[e.Issue] = d.Reason
		}
	}
	return held, nil
}

func hasLabel(ls []string, want string) bool {
	for _, l := range ls {
		if l == want {
			return true
		}
	}
	return false
}

// fillSections adds the Shipped, Waiting on you and Progress data, built from
// local state and the mirror only.
func (l *Loop) fillSections(ctx context.Context, data *Data, from, today time.Time, requireApproval bool) error {
	merges, err := l.d.Store.Events(ctx, state.EventFilter{Kind: state.EventMerge, Since: from, Until: today})
	if err != nil {
		return fmt.Errorf("digest: read merge events: %w", err)
	}
	prOf := map[int]int{} // issue -> merged PR
	merged := map[int]bool{}
	for _, e := range merges {
		var d struct {
			PR    int    `json:"pr"`
			Actor string `json:"actor"`
		}
		if json.Unmarshal(e.Data, &d) != nil || d.Actor != "" {
			continue // a human merge
		}
		merged[e.Issue] = true
		prOf[e.Issue] = d.PR
	}
	shipped := map[int]bool{}
	for n := range merged {
		shipped[n] = true
	}
	if m := l.d.Mirror; m != nil {
		for _, it := range m.Closed() {
			if !it.IsPR && it.StateReason == "completed" && !it.ClosedAt.Before(from) && it.ClosedAt.Before(today) {
				shipped[it.Number] = true
			}
		}
	}
	nums := make([]int, 0, len(shipped))
	for n := range shipped {
		nums = append(nums, n)
	}
	sort.Ints(nums)
	for i, n := range nums {
		if i >= maxRows {
			data.ShippedMore = len(nums) - maxRows
		}
		if i < maxRows || merged[n] {
			usd, _, err := l.d.Store.IssueCost(ctx, n)
			if err != nil {
				return fmt.Errorf("digest: %w", err)
			}
			if i < maxRows {
				data.Shipped = append(data.Shipped, Row{Issue: n, PR: prOf[n], CostUSD: usd, Lines: l.linesOf(ctx, n)})
			}
			if merged[n] {
				data.MergedCostUSD += usd
			}
		}
	}
	data.Merged = len(merged)

	prs, err := l.d.Store.PRJobsBetween(ctx, from, today)
	if err != nil {
		return fmt.Errorf("digest: %w", err)
	}
	first := map[int]state.PRJob{}
	for _, p := range prs {
		if q, ok := first[p.PR]; !ok || p.Opened.Before(q.Opened) {
			first[p.PR] = p
		}
	}
	var secs []int64
	for _, p := range first {
		if !p.FirstTriageAt.IsZero() && !p.Opened.Before(p.FirstTriageAt) {
			secs = append(secs, int64(p.Opened.Sub(p.FirstTriageAt).Seconds()))
		}
	}
	if len(secs) > 0 {
		sort.Slice(secs, func(i, j int) bool { return secs[i] < secs[j] })
		med := secs[len(secs)/2]
		if len(secs)%2 == 0 {
			med = (secs[len(secs)/2-1] + secs[len(secs)/2]) / 2
		}
		data.MedianPRSecs = &med
	}

	if l.d.Mirror != nil {
		now := l.d.Now()
		var rows []WaitRow
		for _, it := range l.d.Mirror.Open() {
			reason := waitReason(it, requireApproval)
			if reason == "" {
				continue
			}
			rows = append(rows, WaitRow{Issue: it.Number, Reason: reason, Waited: now.Sub(it.UpdatedAt)})
		}
		sort.Slice(rows, func(i, j int) bool {
			if rows[i].Waited != rows[j].Waited {
				return rows[i].Waited > rows[j].Waited
			}
			return rows[i].Issue < rows[j].Issue
		})
		if len(rows) > maxRows {
			data.WaitingMore = len(rows) - maxRows
			rows = rows[:maxRows]
		}
		data.Waiting = rows
	}
	return nil
}

// waitReason is the one label or state name that says why an open item waits
// on a person, by priority; "" when it does not.
func waitReason(it mirror.Item, requireApproval bool) string {
	has := func(l string) bool {
		for _, x := range it.Labels {
			if x == l {
				return true
			}
		}
		return false
	}
	switch {
	case has(labels.NeedsHuman):
		return labels.NeedsHuman
	case has(labels.ExecutorFailed):
		return labels.ExecutorFailed
	case has(labels.NeedsApproval):
		return labels.NeedsApproval
	case requireApproval && !it.IsPR && !has(labels.Approved):
		for _, x := range it.Labels {
			if p, ok := labels.Parse(x); ok && p.Stage == labels.StageWorker && p.State == labels.StateRequest {
				return "awaiting-" + labels.Approved
			}
		}
	}
	return ""
}

// linesOf is the changed lines the issue's worker recorded, 0 when unknown or
// when the store cannot list close-outs.
func (l *Loop) linesOf(ctx context.Context, issue int) int {
	s, ok := l.d.Store.(interface {
		CloseoutsOf(ctx context.Context, issue int, stage string) ([]state.Job, error)
	})
	if !ok {
		return 0
	}
	n, _, err := closeout.LinesOf(ctx, s, issue)
	if err != nil {
		return 0
	}
	return n
}
