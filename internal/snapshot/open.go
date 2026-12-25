package snapshot

import (
	"context"
	"fmt"
	"sort"
	"strings"
	"time"

	"github.com/albertcbrown/ard/internal/config"
	"github.com/albertcbrown/ard/internal/controller"
	"github.com/albertcbrown/ard/internal/hoststat"
	"github.com/albertcbrown/ard/internal/labels"
	"github.com/albertcbrown/ard/internal/mirror"
	"github.com/albertcbrown/ard/internal/state"
)

// recentJobsLimit bounds the jobs read for the per-issue timelines.
const recentJobsLimit = 500

// OutcomeSource is optionally implemented by the ControlSource;
// *controller.Controller satisfies it.
type OutcomeSource interface {
	Outcomes() map[string]controller.TickOutcome
}

// RecentJobsSource is optionally implemented by the StateSource;
// *state.Store satisfies it.
type RecentJobsSource interface {
	RecentJobs(ctx context.Context, limit int) ([]state.Job, error)
}

// OpenIssue is a cached open issue with its blocking reason (nil when
// nothing blocks it), its job timeline (oldest first) and last close-out.
type OpenIssue struct {
	Number int
	Title  string // raw; the UI cleans it
	Labels []string
	Body   string // raw; the UI cleans it
	Author string // reporter login; raw
	PR     int    // newest job's pull request; 0 when none
	// QueuePos is the PR's place in the merge queue (1 is the head); 0 when
	// the PR is not queued.
	QueuePos int
	Block    *BlockReason
	// Blockers are the native "Blocked by" issues, with their state, when the
	// issue is waiting on them.
	Blockers []Blocker
	Timeline []TimelineEntry
	Closeout Closeout
}

// PRHold is a PR the merger or a reviewer skipped on its last tick.
type PRHold struct {
	PR     int
	Issue  int    // the linked issue, from the PR's latest job; 0 when unknown
	Title  string // raw title of the linked issue when it is cached
	Loop   string
	Reason string
	Block  *BlockReason // nil for reasons with no glossary entry
}

// NeedsItem is something only a person can clear.
type NeedsItem struct {
	Code  string // "approval", "needs-human", "failed", "needs-approval", "host-untrusted", "disk-low"
	Issue int    // issue or PR number; 0 for a standing warning
	Title string // raw
	Text  string
	Clear string
}

// HostUntrustedMsg is the log message of the standing executor warning.
const HostUntrustedMsg = "executor.host_untrusted"

// deriveOpen fills Open, PRHolds, Idle and NeedsYou. It reads no GitHub.
func (t *Taker) deriveOpen(ctx context.Context, snap *Snapshot, outcomes map[string]controller.TickOutcome, recent []state.Job, cfg *config.Resolved, now time.Time) {
	var cached []CachedIssue
	if t.s.Mirror != nil {
		cached = t.openIssues()
		snap.OpenAsOf = t.s.Mirror.LastPoll()
		snap.IssuesLoaded = t.s.Mirror.Loaded()
	}
	if cfg != nil {
		snap.MirrorInterval = time.Duration(cfg.Intervals.Mirror)
		// Loops that claim stop while the last poll is older than three
		// intervals (the controller's stale pause).
		snap.MirrorStale = snap.MirrorInterval > 0 && !snap.OpenAsOf.IsZero() &&
			now.Sub(snap.OpenAsOf) > mirror.StaleAfter(snap.MirrorInterval)
	}
	byIssue := map[int][]state.Job{}
	for _, j := range recent {
		byIssue[j.Issue] = append(byIssue[j.Issue], j)
	}
	queued := map[int]bool{}
	for _, q := range snap.Queue {
		queued[q.Issue] = true
	}
	require := cfg != nil && cfg.RequireApproval
	snap.RequireApproval = require

	queuePos := map[int]int{}
	for _, it := range outcomes["merger"].Queue {
		queuePos[it.Number] = it.Position
	}
	needsHuman := 0
	for _, c := range cached {
		o := OpenIssue{Number: c.Number, Title: c.Title, Labels: c.Labels, Body: c.Body, Author: c.Author}
		o.Timeline, o.Closeout = Timeline(byIssue[c.Number])
		o.PR = latestPR(o.Timeline, c.PR)
		o.QueuePos = queuePos[o.PR]
		facts := IssueFacts{Labels: c.Labels, Queued: queued[c.Number], RequireApproval: require}
		for i := len(o.Timeline) - 1; i >= 0; i-- { // latest failure
			if o.Timeline[i].Status == string(state.StatusFailed) && o.Timeline[i].Cause != "" {
				facts.FailReason = o.Timeline[i].Cause
				break
			}
		}
		if b, ok := Blocking(facts); ok {
			o.Block = &b
		}
		if has(c.Labels, labels.Waiting) {
			o.Blockers = c.Blockers
			if o.Block != nil && o.Block.Code == BlockWaiting {
				b := *o.Block
				b.Text = waitingText(c.Blockers)
				o.Block = &b
			}
		}
		if has(c.Labels, labels.NeedsHuman) {
			needsHuman++
			b := glossary(BlockNeedsHuman)
			if o.Block != nil {
				b = *o.Block
			}
			snap.NeedsYou = append(snap.NeedsYou, NeedsItem{Code: "needs-human", Issue: c.Number, Title: c.Title, Text: b.Text, Clear: b.Clear})
		}
		snap.Open = append(snap.Open, o)
	}

	for _, q := range snap.Queue {
		g := glossary(BlockAwaiting)
		snap.NeedsYou = append(snap.NeedsYou, NeedsItem{Code: "approval", Issue: q.Issue, Title: q.Title, Text: g.Text, Clear: g.Clear})
	}
	// Failed jobs today whose issue has no later job.
	latest := map[int]state.Job{}
	for _, j := range recent {
		if l, ok := latest[j.Issue]; !ok || j.CreatedAt.After(l.CreatedAt) {
			latest[j.Issue] = j
		}
	}
	for n, j := range latest {
		if j.Status == state.StatusFailed && !j.LimitStop && !j.AutoRetry && !j.EndedAt.Before(snap.DayFrom) {
			snap.NeedsYou = append(snap.NeedsYou, NeedsItem{Code: "failed", Issue: n, Text: "last job failed: " + j.FailReason, Clear: "read the close-out comment, then fix the cause and re-label"})
		}
	}

	// prIssue links a PR to its issue through the newest job that has both.
	prIssue := map[int]int{}
	prAt := map[int]time.Time{}
	for _, j := range recent {
		if j.PR > 0 && j.Issue > 0 && !j.CreatedAt.Before(prAt[j.PR]) {
			prIssue[j.PR], prAt[j.PR] = j.Issue, j.CreatedAt
		}
	}
	titleOf := map[int]string{}
	for _, c := range cached {
		titleOf[c.Number] = c.Title
	}

	loops := make([]string, 0, len(outcomes))
	for l := range outcomes {
		loops = append(loops, l)
	}
	sort.Strings(loops)
	for _, l := range loops {
		if l != "merger" && l != "reviewers" {
			continue
		}
		for _, it := range outcomes[l].Items {
			h := PRHold{PR: it.Number, Loop: l, Reason: it.Reason, Issue: prIssue[it.Number]}
			if h.Issue > 0 {
				h.Title = titleOf[h.Issue]
			}
			if b, ok := Blocking(IssueFacts{MergeReason: it.Reason}); ok {
				h.Block = &b
			} else if it.Reason == "needs_approval" {
				b := glossary(BlockNeedsApproval)
				h.Block = &b
			}
			snap.PRHolds = append(snap.PRHolds, h)
			if it.Reason == "needs_approval" {
				snap.NeedsYou = append(snap.NeedsYou, NeedsItem{Code: "needs-approval", Issue: it.Number, Text: glossary(BlockNeedsApproval).Text, Clear: glossary(BlockNeedsApproval).Clear})
			}
		}
	}

	t.mu.Lock()
	for _, e := range snap.Events {
		if strings.HasPrefix(e.Msg, HostUntrustedMsg) && !strings.HasPrefix(e.Msg, HostUntrustedMsg+"_not_recorded") {
			t.hostUntrusted = true
		}
	}
	host := t.hostUntrusted
	t.mu.Unlock()
	snap.Config = t.configView(snap, cfg, host)
	t.deriveHost(snap)
	t.deriveDisk(snap)
	if t.s.DockerUp != nil && snap.Config.ExecutorMode != ModeK8s {
		if up, known := t.s.DockerUp(); known && !up {
			snap.DockerDown = true
		}
	}

	snap.NeedsYou = sortNeeds(snap.NeedsYou)

	snap.Idle = IdleReason(IdleInputs{Pause: snap.Pause, Blocks: snap.Limits.Blocks, CappedNow: snap.Spend.CappedNow,
		Pool: snap.Pool, Outcomes: outcomes, Ticks: snap.Ticks, Approvals: len(snap.Queue), NeedsHuman: needsHuman, Errors: snap.Errors})
}

// sortNeeds orders items by code then issue and drops repeats of one code for
// one issue, so the list does not flicker with map iteration order.
func sortNeeds(in []NeedsItem) []NeedsItem {
	sort.SliceStable(in, func(i, j int) bool {
		if in[i].Code != in[j].Code {
			return in[i].Code < in[j].Code
		}
		return in[i].Issue < in[j].Issue
	})
	out := in[:0]
	for i, it := range in {
		if i > 0 && it.Code == in[i-1].Code && it.Issue == in[i-1].Issue {
			continue
		}
		out = append(out, it)
	}
	return out
}

// deriveHost fills snap.Host. Under executor k8s the meters are hidden (the
// host is not where jobs run). A red disk adds a disk-low NeedsYou item;
// CPU and RAM never do.
func (t *Taker) deriveHost(snap *Snapshot) {
	if t.s.Host == nil {
		return
	}
	snap.Host = t.s.Host.Host()
	if snap.Config.ExecutorMode == ModeK8s {
		snap.Host.Hidden = true
		snap.Host.Jobs, snap.Host.ArdCPUOK = nil, false
		return
	}
	if snap.Host.Disk == hoststat.LevelCrit {
		if v, ok := snap.Host.WorstVolume(); ok {
			snap.NeedsYou = append(snap.NeedsYou, NeedsItem{Code: "disk-low", Title: v.Path,
				Text:  fmt.Sprintf("disk almost full: %.1f GiB free on %s", float64(v.Free)/hoststat.GiB, v.Path),
				Clear: "free disk space (old worktrees, Docker images, logs under ~/.ard)"})
		}
	}
}

// deriveDisk adds the disk-paused NeedsYou item while the pool's low-disk gate
// is closed. It runs under executor k8s too: the gate then watches the
// controller's own volume.
func (t *Taker) deriveDisk(snap *Snapshot) {
	if t.s.Disk == nil {
		return
	}
	if paused, _, _ := t.s.Disk.DiskPaused(); paused {
		snap.NeedsYou = append(snap.NeedsYou, NeedsItem{Code: "disk-paused",
			Text:  "disk low: ard paused new jobs",
			Clear: "free disk space (old worktrees, Docker images, logs under ~/.ard); jobs resume above 3 GiB free"})
		snap.NeedsYou = sortNeeds(snap.NeedsYou)
	}
}

// latestPR is the PR of the newest job in the timeline (oldest first) that
// has one, else fallback.
func latestPR(tl []TimelineEntry, fallback int) int {
	for i := len(tl) - 1; i >= 0; i-- {
		if tl[i].PR > 0 {
			return tl[i].PR
		}
	}
	return fallback
}
