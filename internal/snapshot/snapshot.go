// Package snapshot builds the in-process Snapshot behind the `ard serve`
// command center (and a later `ard top`): pool, running jobs, kill switches,
// usage limits, today's issues and spend, and recent log events.
//
// Taking a snapshot is cheap and local. It reads memory (pool, limits book,
// controller) and the SQLite state only; it makes no GitHub call and the
// package must not import internal/github (an import test enforces it).
package snapshot

import (
	"context"
	"fmt"
	"github.com/albertcbrown/ard/internal/timefmt"
	"math"
	"sort"
	"strings"
	"sync"
	"time"

	"github.com/albertcbrown/ard/internal/budget"
	"github.com/albertcbrown/ard/internal/config"
	"github.com/albertcbrown/ard/internal/controller"
	"github.com/albertcbrown/ard/internal/hoststat"
	"github.com/albertcbrown/ard/internal/labels"
	"github.com/albertcbrown/ard/internal/limits"
	"github.com/albertcbrown/ard/internal/pool"
	"github.com/albertcbrown/ard/internal/state"
)

// Waiting reasons.
const (
	ReasonSlot    = "slot"    // ready, waiting for a free slot
	ReasonLimited = "limited" // account or model family is out of quota
	ReasonBudget  = "budget"  // a daily cap is reached
	ReasonDisk    = "disk"    // free disk is low
)

// Snapshot is a point-in-time view. Errors holds one line per source that
// failed; the other fields are still filled.
type Snapshot struct {
	// RequireApproval is the config setting that a worker request needs ard:approved.
	RequireApproval bool
	TakenAt         time.Time
	Finished        []FinishedView // Done column: closed as completed in the last DoneWindow, newest closed first
	DayFrom         time.Time      // local midnight (display zone) of TakenAt's day
	// SessionFrom is when this serve session started; zero when unknown.
	SessionFrom time.Time
	// SessionJobs counts the jobs that ended this session, per role, sorted
	// by stage and role. Empty when SessionFrom is zero.
	SessionJobs []RoleJobs
	Pool        PoolView
	Running     []RunningJob
	Pause       []PauseView
	Ticks       []TickView
	// Scanners are the configured scanner roles with their schedule.
	Scanners []ScannerView
	Limits   LimitsView
	Issues   []IssueView
	Queue    []QueueItem // issues waiting for a human to add ard:approved
	Spend    SpendView
	Queued   []QueuedETAView // slot-waiting work with its estimated finish
	Paused   []PausedETA     // limit blocks and reached caps with their resume time
	Events   []Event
	Errors   []string
	// Starter is the drift of the .ard/ role files from the built-in starters.
	Starter StarterView

	// Open are the open issues from the loops' last searches, with their
	// blocking reason; OpenAsOf stamps the cache. Titles are raw.
	Open     []OpenIssue
	OpenAsOf time.Time
	// IssuesLoaded is false until the mirror's first full listing completes;
	// issue views show "loading" until then. MirrorInterval is the poll
	// interval the "as of" stamp is judged against.
	IssuesLoaded   bool
	MirrorInterval time.Duration
	// MirrorStale is true while claiming loops are paused because the last
	// successful poll is older than three poll intervals.
	MirrorStale bool
	// IssueList is the open and recently closed issues for view 6, by number.
	IssueList []ListedIssue
	// ClosedIssues are the closed-cache issues with their facts; ClosedWindow
	// is the mirror's age limit, so an issue beyond
	// them can be told from one that is simply unknown.
	ClosedIssues []ClosedIssue
	ClosedWindow time.Duration
	// PRHolds are the PRs the merger and reviewer last skipped, with the reason.
	PRHolds []PRHold
	// Idle is why ard is not starting work; meaningful when Running is empty.
	Idle Idle
	// NeedsYou are the items only a person can clear.
	NeedsYou []NeedsItem
	// Config is how this serve is set up; standing facts such as host mode
	// live here, not in NeedsYou.
	Config Config
	// Host is the machine's CPU, memory and disk readings; zero (all unknown)
	// when no HostSource is wired. Host.Hidden is set under executor k8s.
	Host hoststat.HostView
	// DockerDown is true while the local executor cannot reach the Docker
	// daemon. Always false when no DockerUp source is wired or under k8s.
	DockerDown bool
}

// PoolView is the slot pool.
type PoolView struct {
	Used, Max int
	ConfigMax int  // max_pods from config; 0 when no config has loaded
	Override  bool // Max is a runtime override
	Waiting   []Waiting
}

// Waiting is demand or refused candidates of one role with the reason.
type Waiting struct {
	Class  string
	Role   string
	Reason string // ReasonSlot, ReasonLimited, ReasonBudget or ReasonDisk
	Count  int
	Oldest time.Duration // slot waits only
	// Items are the waiting issues or PRs in start order (priority, then
	// oldest), at most maxWaitingItems; More counts those cut off.
	Items []WaitingItem
	More  int
}

// maxWaitingItems caps Waiting.Items per entry.
const maxWaitingItems = 50

// WaitingItem is one waiting issue (triage, worker) or PR (review).
type WaitingItem struct {
	Issue, PR int
	Since     time.Time // when it was first denied a slot or refused
	Priority  string    // p0..p3
}

// waitingItems converts pool items; scanner runs and synthetic numbers are skipped.
func waitingItems(class pool.Class, items []pool.WaitItem) ([]WaitingItem, int) {
	var out []WaitingItem
	total := 0
	for _, it := range items {
		if it.Number <= 0 {
			continue
		}
		total++
		if len(out) >= maxWaitingItems {
			continue
		}
		w := WaitingItem{Since: it.Since, Priority: fmt.Sprintf("p%d", max(0, min(3, it.Priority)))}
		if class == pool.ClassReview {
			w.PR = it.Number
		} else {
			w.Issue = it.Number
		}
		out = append(out, w)
	}
	return out, max(0, total-len(out))
}

// RunningJob is one job holding a slot.
type RunningJob struct {
	JobID   string
	Issue   int // 0 for a scanner run
	PR      int
	Stage   string
	Role    string
	Model   string        // from the role config; "" is the agent's default
	Elapsed time.Duration // since the job was created
	Timeout time.Duration // from the role config; 0 when unknown
	// CPU is the job's share of the machine's CPU, in percent; valid only
	// when CPUKnown (the UI shows `-` otherwise).
	CPU      float64
	CPUKnown bool
	// Title is the issue title from Sources.Title; "" when unknown.
	Title string
	// LiveCostUSD is the cost of the steps recorded so far (RecordStepUsage
	// updates it as each step lands); nil before the first priced step, which
	// the UI shows as `-`, never `$0`. The running step contributes nothing
	// until it lands.
	LiveCostUSD *float64
	// FinishedCostUSD is the same value as LiveCostUSD, kept until the UI
	// slice drops it.
	FinishedCostUSD *float64
	// MedianDur is the median duration of the role's last 20 ended jobs;
	// MedianOK is false with fewer than 3 samples (shown as `?`).
	MedianDur time.Duration
	MedianOK  bool
	ETA       ETA // estimated end; Known is false when MedianOK is false
}

// PauseView is one active kill switch for one claiming loop.
type PauseView struct {
	Loop   string
	Reason controller.Reason
	Err    string
}

// TickView is the last tick of a loop.
type TickView struct {
	Loop       string
	Count      int
	Start, End time.Time
	Err        string
	NextAt     time.Time     // timer deadline; zero while a tick runs
	Backoff    bool          // the wait is an error backoff
	Active     bool          // a tick is running
	Overrun    time.Duration // the running tick passed its deadline plus grace; zero otherwise
}

// ScannerView is one scanner role's schedule. LastRun and NextDue are zero
// when the scanner never ran or no last-run source is wired.
type ScannerView struct {
	Name    string
	Every   time.Duration
	LastRun time.Time
	NextDue time.Time

	// LastOutcome is the outcome of the newest recorded run ("" when none or
	// no source is wired). MaxOpen is the role's max_open and Open the number
	// of its open issues (mirror issues that are not PRs and carry the
	// scanner's label, plus synthetic open issues under dry-run).
	LastOutcome string
	MaxOpen     int
	Open        int

	// Failure state: consecutive failed runs (outcome=error), the last
	// successful run (zero: none recorded) and the first line of the last
	// error. All zero when no health source is wired. Strings are untrusted.
	Failing   int
	LastOK    time.Time
	LastError string
}

// FailingThreshold is the number of consecutive failed runs at which a scanner
// is shown as failing (keep equal to scanner.FailingThreshold).
const FailingThreshold = 2

// ScannerHealth is one scanner's stored failure state.
type ScannerHealth struct {
	Failing   int
	LastOK    time.Time
	LastError string
}

// LimitsView holds the usage-limit readings and active blocks.
type LimitsView struct {
	Windows []WindowView
	Blocks  []BlockView
}

// WindowView is the latest reading of one subscription window.
type WindowView struct {
	Window      string
	Utilization float64 // normalised to 0..1
	Status      string
	ResetsAt    time.Time
	Age         time.Duration // now minus when it was observed
}

// BlockView is an active exhaustion block for a model family ("" = unknown).
type BlockView struct {
	Family string
	Until  time.Time
}

// IssueView is an issue with ard activity today.
type IssueView struct {
	Issue   int
	State   string // "<stage>:<role> running" or "<stage>:<role> done|failed" of the latest job
	Jobs    int
	CostUSD *float64 // total of all recorded steps; nil when none priced
	Period  string   // PeriodTotal: CostUSD is the all-time total
}

// DoneWindow is the rolling window of the Done column (view 2), measured from
// the snapshot time. It is not the display-zone day used by budget "today".
const DoneWindow = 24 * time.Hour

// FinishedView is an issue closed as completed within DoneWindow. Title is
// raw and untrusted: the UI cleans it.
type FinishedView struct {
	Issue      int
	Title      string
	Jobs       int
	StageJobs  map[string]int // job count per jobs.stage
	CostUSD    *float64       // the issue's total over every job and stage
	ClosedAt   time.Time
	FirstJobAt time.Time // zero when no job is recorded
	MergedPR   int       // 0: closed without a PR
}

// QueueItem is an issue in the approval queue: triage finished and the gate
// is waiting for ard:approved. Strings are raw; the UI sanitises them.
type QueueItem struct {
	Issue   int
	Title   string
	Role    string // worker role that starts once approved
	PlanURL string
}

// QueueSource is the in-memory approval queue.
type QueueSource interface {
	Queue() []QueueItem
}

// Periods a cost figure covers. Every figure says its period.
const (
	PeriodSession = "session"
	PeriodToday   = "today"
	PeriodTotal   = "total"
	PeriodLast24h = "24h"
	PeriodLast7d  = "7d"
	PeriodLast30d = "30d"
)

// SpendPeriod is spend over one period. Any is false before the first step
// of the period was recorded (USD and Unpriced are both zero): show `-`.
type SpendPeriod struct {
	Period   string
	USD      float64
	Unpriced int
	Any      bool
}

func spendPeriod(period string, s state.Spend) SpendPeriod {
	return SpendPeriod{Period: period, USD: s.USD, Unpriced: s.Unpriced, Any: s.USD != 0 || s.Unpriced != 0}
}

// SpendView is spend for the session and today, against the daily caps.
type SpendView struct {
	RepoUSD float64 // today; same as Today.USD
	RepoCap float64 // effective daily cap (override applied); 0 when no config
	// RepoCapConfig is budget_usd_per_day from config; RepoCapOverride marks a
	// runtime override (RepoCap then differs from RepoCapConfig).
	RepoCapConfig   float64
	RepoCapOverride bool
	Unpriced        int // today
	Today           SpendPeriod
	Session         SpendPeriod // since serve start; zero value when the start is unknown
	Last24h         SpendPeriod // rolling, ending at TakenAt
	Last7d          SpendPeriod
	Last30d         SpendPeriod
	// Since30d is the time of the earliest recorded step when the data covers
	// less than 30 days; zero when it covers 30 days or more, or there is none.
	Since30d  time.Time
	Roles     []RoleSpend
	CappedNow []budget.Cap
}

// RoleJobs is the number of jobs of one role that ended this session.
type RoleJobs struct {
	Stage, Role  string
	Done, Failed int
}

// RoleSpend is one role's spend today and in this session.
type RoleSpend struct {
	Stage, Role string
	USD         float64 // today
	Today       SpendPeriod
	Session     SpendPeriod
	Last24h     SpendPeriod
	Last7d      SpendPeriod
	Last30d     SpendPeriod
}

// PoolSource is the slot pool; *pool.Pool satisfies it.
type PoolSource interface {
	Stats() pool.Stats
	HeldSlots() []pool.HeldInfo
}

// LimitSource is the limits book; *limits.Book satisfies it.
type LimitSource interface {
	Readings() []limits.Reading
	Until(family string) time.Time
}

// StateSource is the state store; *state.Store satisfies it.
type StateSource interface {
	RunningJobs(ctx context.Context) ([]state.Job, error)
	EndedSince(ctx context.Context, since time.Time) ([]state.Job, error)
	JobUsage(ctx context.Context, jobID string) (state.JobUsage, error)
	IssueUsage(ctx context.Context, issue int) (map[string]state.JobUsage, error)
	IssueJobStats(ctx context.Context, issue int) (state.IssueJobStats, error)
	SpendSince(ctx context.Context, dayStart time.Time) (map[state.RoleKey]state.Spend, state.Spend, error)
	SpendPeriods(ctx context.Context, bounds []state.PeriodBounds) (map[state.RoleKey][]state.Spend, []state.Spend, error)
	EarliestUsage(ctx context.Context) (time.Time, bool, error)
	CountEndedSince(ctx context.Context, since, until time.Time) (map[state.RoleKey]state.JobCounts, error)
	RoleDurations(ctx context.Context, k state.RoleKey, limit int) ([]time.Duration, error)
}

// ControlSource is the controller; *controller.Controller satisfies it.
type ControlSource interface {
	PauseStates() map[string]controller.PauseState
	Ticks() []controller.TickInfo
}

// CapSource lists the caps reached today; *budget.Gate satisfies it.
type CapSource interface {
	Capped(ctx context.Context) ([]budget.Cap, time.Time, error)
}

// Sources are what a Taker reads. Pool, Limits, Control and Caps may be nil
// (or return nil), for example before startup hooks have run; Config may
// return nil.
type Sources struct {
	// Starter reports the starter drift for Snapshot.Starter (optional).
	Starter func() StarterView
	Pool    func() PoolSource
	Limits  func() LimitSource
	State   StateSource
	Control ControlSource
	Caps    CapSource
	Config  func() *config.Resolved
	// Info returns the static host facts (repo, version, executor mode and
	// so on) for Snapshot.Config; optional. It must not return secret values.
	Info func() Config
	// Override reports the runtime max_pods override, if any (optional).
	Override func() (int, bool)
	// BudgetCap reports the effective repo daily cap, the configured cap and
	// whether a runtime override is active (optional).
	BudgetCap func() (eff, cfgCap float64, override bool)
	Ring      *Ring
	Approvals QueueSource // may be nil
	// Mirror is the issue mirror the poller fills (optional).
	Mirror MirrorSource
	// SessionStart is when this serve session started (the session spend
	// baseline); zero means unknown.
	SessionStart time.Time
	// Title returns an issue's title, or "" (optional).
	Title func(issue int) string
	// ScannerLast returns when a scanner last started a run (optional).
	// It also returns the outcome of that run.
	ScannerLast func(ctx context.Context, name string) (time.Time, string, bool)
	// ScannerSyntheticOpen returns how many synthetic (dry-run) issues a
	// scanner has open (optional; nil outside dry-run).
	ScannerSyntheticOpen func(ctx context.Context, name string) int
	// ScannerHealth returns a scanner's failure state (optional).
	ScannerHealth func(ctx context.Context, name string) (ScannerHealth, bool)
	Now           func() time.Time
	// Host supplies host CPU, memory and disk readings (optional).
	Host HostSource
	// Disk reports the low-disk pool gate (optional).
	Disk DiskSource
	// DockerUp reports the executor's cached Docker daemon state; known is
	// false when the executor has none (k8s). It must not block (optional).
	DockerUp func() (up, known bool)
}

// DiskSource reports whether the pool has paused new jobs for low disk, with
// the lowest free bytes and that volume's path. It must not block long.
type DiskSource interface {
	DiskPaused() (paused bool, free uint64, path string)
}

// HostSource gives the latest host readings. Host must never block.
type HostSource interface{ Host() hoststat.HostView }

// Taker takes snapshots. It is safe for concurrent use.
type Taker struct {
	s Sources

	mu    sync.Mutex
	cache map[int]cachedUsage
	// hostUntrusted is sticky: that a host-mode warning was seen stands
	// even after it rolls out of the event ring. It feeds Config.HostUntrusted
	// when Info does not say the executor mode.
	hostUntrusted bool
}

type cachedUsage struct {
	key   string
	total *float64
}

// New returns a Taker over s.
func New(s Sources) *Taker {
	if s.Now == nil {
		s.Now = time.Now
	}
	return &Taker{s: s, cache: map[int]cachedUsage{}}
}

// Invalidate drops the cached cost of issue (close-out may call it). The
// cache also invalidates itself when the issue's jobs change.
func (t *Taker) Invalidate(issue int) {
	t.mu.Lock()
	delete(t.cache, issue)
	t.mu.Unlock()
}

// Take builds a snapshot. It makes no GitHub call.
func (t *Taker) Take(ctx context.Context) Snapshot {
	now := t.s.Now().UTC()
	snap := Snapshot{TakenAt: now, DayFrom: timefmt.Current().DayStart(now)}
	if !t.s.SessionStart.IsZero() {
		snap.SessionFrom = t.s.SessionStart.UTC()
	}
	cfg := (*config.Resolved)(nil)
	if t.s.Config != nil {
		cfg = t.s.Config()
	}
	if t.s.Starter != nil {
		snap.Starter = t.s.Starter()
	}
	fail := func(what string, err error) { snap.Errors = append(snap.Errors, fmt.Sprintf("%s: %v", what, err)) }

	var held []pool.HeldInfo
	if t.s.Pool != nil {
		if p := t.s.Pool(); p != nil {
			snap.Pool, held = poolView(p.Stats()), p.HeldSlots()
			t.addOverride(&snap.Pool)
			snap.Pool.Used = len(held)
		}
	}
	if t.s.Control != nil {
		snap.Pause = pauseViews(t.s.Control.PauseStates())
		for _, k := range t.s.Control.Ticks() {
			snap.Ticks = append(snap.Ticks, TickView{Loop: k.Loop, Count: k.Count, Start: k.Start, End: k.End, Err: k.Err, NextAt: k.NextAt, Backoff: k.Backoff, Active: k.Active, Overrun: k.Overrun})
		}
	}
	if cfg != nil {
		openCounts := t.scannerOpenCounts()
		for _, r := range cfg.RolesOf(config.KindScanner) {
			v := ScannerView{Name: r.Name, Every: r.Every, MaxOpen: r.MaxOpen, Open: openCounts[labels.Scanner(r.Name)]}
			if t.s.ScannerSyntheticOpen != nil {
				v.Open += t.s.ScannerSyntheticOpen(ctx, r.Name)
			}
			if t.s.ScannerLast != nil {
				if last, outcome, ok := t.s.ScannerLast(ctx, r.Name); ok {
					v.LastRun, v.NextDue, v.LastOutcome = last, last.Add(r.Every), outcome
				}
			}
			if t.s.ScannerHealth != nil {
				if h, ok := t.s.ScannerHealth(ctx, r.Name); ok {
					v.Failing, v.LastOK, v.LastError = h.Failing, h.LastOK, h.LastError
				}
			}
			snap.Scanners = append(snap.Scanners, v)
		}
	}
	if t.s.Limits != nil {
		if l := t.s.Limits(); l != nil {
			snap.Limits = limitsView(l, now)
		}
	}
	if t.s.Approvals != nil {
		snap.Queue = t.s.Approvals.Queue()
	}
	if t.s.Ring != nil {
		snap.Events = t.s.Ring.Events()
	}
	var outcomes map[string]controller.TickOutcome
	if oc, ok := t.s.Control.(OutcomeSource); ok && oc != nil {
		outcomes = oc.Outcomes()
	}
	if t.s.State == nil {
		t.deriveOpen(ctx, &snap, outcomes, nil, cfg, now)
		t.fillIssueList(ctx, &snap, now, fail)
		return snap
	}

	running, err := t.s.State.RunningJobs(ctx)
	if err != nil {
		fail("running jobs", err)
	}
	medians := t.medians(ctx, running, cfg, fail)
	snap.Running = t.runningViews(ctx, running, held, cfg, now, medians, fail)

	ended, err := t.s.State.EndedSince(ctx, snap.DayFrom)
	if err != nil {
		fail("ended jobs", err)
	}
	snap.Issues = t.issueViews(ctx, running, ended, fail)

	snap.Finished = t.finishedViews(ctx, now, fail)

	per, repo, err := t.s.State.SpendSince(ctx, snap.DayFrom)
	if err != nil {
		fail("spend", err)
	} else {
		snap.Spend = spendView(per, repo, cfg)
		if t.s.BudgetCap != nil && cfg != nil {
			snap.Spend.RepoCap, snap.Spend.RepoCapConfig, snap.Spend.RepoCapOverride = t.s.BudgetCap()
		}
		if !snap.SessionFrom.IsZero() {
			sper, srepo, err := t.s.State.SpendSince(ctx, snap.SessionFrom)
			if err != nil {
				fail("session spend", err)
			} else {
				addSession(&snap.Spend, sper, srepo)
			}
		}
	}
	if !snap.SessionFrom.IsZero() {
		counts, err := t.s.State.CountEndedSince(ctx, snap.SessionFrom, snap.TakenAt.Add(time.Second))
		if err != nil {
			fail("session jobs", err)
		}
		for k, c := range counts {
			snap.SessionJobs = append(snap.SessionJobs, RoleJobs{Stage: k.Stage, Role: k.Role, Done: c.Done, Failed: c.Failed})
		}
		sort.Slice(snap.SessionJobs, func(i, j int) bool {
			a, b := snap.SessionJobs[i], snap.SessionJobs[j]
			if a.Stage != b.Stage {
				return a.Stage < b.Stage
			}
			return a.Role < b.Role
		})
	}
	if err == nil {
		t.addRolling(ctx, &snap, fail)
	}
	if t.s.Caps != nil {
		caps, _, err := t.s.Caps.Capped(ctx)
		if err != nil {
			fail("caps", err)
		}
		snap.Spend.CappedNow = caps
	}
	snap.Queued = queuedViews(snap.Pool.Waiting, snap.Ticks, cfg, medians, now)
	snap.Paused = ResumeAt(snap.Limits.Blocks, snap.Spend.CappedNow, snap.DayFrom)
	var recent []state.Job
	if rj, ok := t.s.State.(RecentJobsSource); ok {
		if recent, err = rj.RecentJobs(ctx, recentJobsLimit); err != nil {
			fail("recent jobs", err)
		}
	}
	t.deriveOpen(ctx, &snap, outcomes, recent, cfg, now)
	t.fillIssueList(ctx, &snap, now, fail)
	return snap
}

func poolView(st pool.Stats) PoolView {
	v := PoolView{Used: st.Held, Max: st.Max}
	for _, w := range st.WaitingRoles {
		x := Waiting{Class: w.Class.String(), Role: w.Role, Reason: ReasonSlot, Count: w.Count, Oldest: w.Oldest}
		x.Items, x.More = waitingItems(w.Class, w.Items)
		v.Waiting = append(v.Waiting, x)
	}
	for c, rs := range st.RefusedBy {
		for _, r := range rs {
			reason := ReasonLimited
			switch r.Reason {
			case pool.DeniedBudget:
				reason = ReasonBudget
			case pool.DeniedDisk:
				reason = ReasonDisk
			}
			x := Waiting{Class: c.String(), Role: r.Role, Reason: reason, Count: r.Count}
			x.Items, x.More = waitingItems(c, r.Items)
			v.Waiting = append(v.Waiting, x)
		}
	}
	sort.Slice(v.Waiting, func(i, j int) bool {
		a, b := v.Waiting[i], v.Waiting[j]
		if a.Class != b.Class {
			return a.Class < b.Class
		}
		if a.Role != b.Role {
			return a.Role < b.Role
		}
		return a.Reason < b.Reason
	})
	return v
}

func pauseViews(m map[string]controller.PauseState) []PauseView {
	var out []PauseView
	for loop, st := range m {
		if !st.Paused {
			continue
		}
		v := PauseView{Loop: loop, Reason: st.Reason}
		if st.Err != nil {
			v.Err = st.Err.Error()
		}
		out = append(out, v)
	}
	sort.Slice(out, func(i, j int) bool { return out[i].Loop < out[j].Loop })
	return out
}

// NormalizeUtilization maps a reported utilization to 0..1. Streams report
// either a fraction or a percentage; values above 1 are read as percent.
func NormalizeUtilization(u float64) float64 {
	if u > 1 {
		u /= 100
	}
	return math.Min(math.Max(u, 0), 1)
}

func limitsView(l LimitSource, now time.Time) LimitsView {
	var v LimitsView
	for _, r := range l.Readings() {
		v.Windows = append(v.Windows, WindowView{Window: r.Window, Utilization: NormalizeUtilization(r.Utilization),
			Status: r.Status, ResetsAt: r.ResetsAt, Age: max(0, now.Sub(r.ObservedAt))})
	}
	// Until("") is blocked by every entry; named families only by their own
	// and by unknown-family entries, so check each.
	for _, fam := range []string{"opus", "sonnet", "haiku", ""} {
		if u := l.Until(fam); now.Before(u) {
			v.Blocks = append(v.Blocks, BlockView{Family: fam, Until: u})
		}
	}
	return v
}

func (t *Taker) runningViews(ctx context.Context, jobs []state.Job, held []pool.HeldInfo, cfg *config.Resolved, now time.Time, medians map[state.RoleKey]median, fail func(string, error)) []RunningJob {
	_ = held // the state record is the source of truth; held slots only drive Pool.Used
	var out []RunningJob
	for _, j := range jobs {
		rj := RunningJob{JobID: j.ID, Issue: j.Issue, PR: j.PR, Stage: j.Stage, Role: j.Role, Elapsed: max(0, now.Sub(j.CreatedAt))}
		if cfg != nil {
			for _, r := range cfg.Roles {
				if r.Name == j.Role && stageMatches(r.Kind, j.Stage) {
					rj.Model, rj.Timeout = r.Model, r.Timeout
					break
				}
			}
		}
		if t.s.Host != nil {
			if c, ok := t.s.Host.Host().Jobs[j.ID]; ok && c.OK {
				rj.CPU, rj.CPUKnown = c.Pct, true
			}
		}
		if t.s.Title != nil && j.Issue > 0 {
			rj.Title = t.s.Title(j.Issue)
		}
		if m, ok := medians[state.RoleKey{Stage: j.Stage, Role: j.Role}]; ok {
			rj.MedianDur, rj.MedianOK = m.d, m.ok
		}
		rj.ETA = RunningETA(now, rj.MedianDur, rj.MedianOK, rj.Elapsed)
		u, err := t.s.State.JobUsage(ctx, j.ID)
		if err != nil {
			fail("job usage "+j.ID, err)
		} else {
			rj.LiveCostUSD, rj.FinishedCostUSD = u.CostUSD, u.CostUSD
		}
		out = append(out, rj)
	}
	return out
}

func stageMatches(k config.Kind, stage string) bool {
	switch k {
	case config.KindScanner:
		return stage == "scanner"
	case config.KindTriage:
		return stage == "triage"
	case config.KindWorker:
		return stage == "worker"
	case config.KindReviewer:
		return stage == "review"
	}
	return false
}

// issueViews lists issues with a running job or a job that ended today (display zone).
func (t *Taker) issueViews(ctx context.Context, running, ended []state.Job, fail func(string, error)) []IssueView {
	type agg struct {
		jobs   int
		latest state.Job
		key    string
	}
	by := map[int]*agg{}
	add := func(j state.Job) {
		if j.Issue == 0 {
			return
		}
		a := by[j.Issue]
		if a == nil {
			a = &agg{}
			by[j.Issue] = a
		}
		a.jobs++
		if j.UpdatedAt.After(a.latest.UpdatedAt) || a.latest.ID == "" {
			a.latest = j
		}
		a.key += fmt.Sprintf("%s@%d;", j.ID, j.UpdatedAt.UnixNano())
	}
	for _, j := range ended {
		add(j)
	}
	for _, j := range running {
		add(j)
	}
	var out []IssueView
	for n, a := range by {
		v := IssueView{Issue: n, Period: PeriodTotal, Jobs: a.jobs, State: fmt.Sprintf("%s:%s %s", a.latest.Stage, a.latest.Role, a.latest.Status)}
		v.CostUSD = t.issueCost(ctx, n, a.key, a.latest.Status != state.StatusRunning, fail)
		out = append(out, v)
	}
	sort.Slice(out, func(i, j int) bool { return out[i].Issue < out[j].Issue })
	return out
}

// issueCost is the issue's total cost, served from the cache when cacheable
// (running jobs change cost without touching the job row) and key matches.
func (t *Taker) issueCost(ctx context.Context, n int, key string, cacheable bool, fail func(string, error)) *float64 {
	t.mu.Lock()
	c, hit := t.cache[n]
	t.mu.Unlock()
	if cacheable && hit && c.key == key {
		return c.total
	}
	usage, err := t.s.State.IssueUsage(ctx, n)
	if err != nil {
		fail(fmt.Sprintf("issue usage #%d", n), err)
		return nil
	}
	total := sumCost(usage)
	if cacheable {
		t.mu.Lock()
		t.cache[n] = cachedUsage{key: key, total: total}
		t.mu.Unlock()
	}
	return total
}

// finishedViews lists issues closed as completed within the window ending at
// now, newest closed first. An issue counts when it carries an ard: label or
// has job records. Cost is the issue's total over all jobs and stages.
func (t *Taker) finishedViews(ctx context.Context, now time.Time, fail func(string, error)) []FinishedView {
	if t.s.Mirror == nil {
		return nil
	}
	var out []FinishedView
	for _, c := range t.closedIssues() {
		if c.StateReason != "completed" || c.ClosedAt.IsZero() ||
			!c.ClosedAt.After(now.Add(-DoneWindow)) || c.ClosedAt.After(now) {
			continue
		}
		st, err := t.s.State.IssueJobStats(ctx, c.Number)
		if err != nil {
			fail(fmt.Sprintf("job stats #%d", c.Number), err)
			continue
		}
		if len(c.Labels) == 0 && st.Total == 0 {
			continue
		}
		key := fmt.Sprintf("closed:%d@%d", st.Total, st.FirstAt.UnixNano())
		out = append(out, FinishedView{Issue: c.Number, Title: c.Title, Jobs: st.Total, StageJobs: st.ByStage,
			CostUSD: t.issueCost(ctx, c.Number, key, true, fail), ClosedAt: c.ClosedAt, FirstJobAt: st.FirstAt, MergedPR: st.PR})
	}
	sort.Slice(out, func(i, j int) bool {
		if !out[i].ClosedAt.Equal(out[j].ClosedAt) {
			return out[i].ClosedAt.After(out[j].ClosedAt)
		}
		return out[i].Issue < out[j].Issue
	})
	return out
}

func sumCost(m map[string]state.JobUsage) *float64 {
	var total float64
	var any bool
	for _, u := range m {
		if u.CostUSD != nil {
			total += *u.CostUSD
			any = true
		}
	}
	if !any {
		return nil
	}
	return &total
}

func spendView(per map[state.RoleKey]state.Spend, repo state.Spend, cfg *config.Resolved) SpendView {
	v := SpendView{RepoUSD: repo.USD, Unpriced: repo.Unpriced, Today: spendPeriod(PeriodToday, repo)}
	if cfg != nil {
		v.RepoCap = cfg.BudgetUSDPerDay
		v.RepoCapConfig = cfg.BudgetUSDPerDay
	}
	for k, s := range per {
		v.Roles = append(v.Roles, RoleSpend{Stage: k.Stage, Role: k.Role, USD: s.USD, Today: spendPeriod(PeriodToday, s)})
	}
	sort.Slice(v.Roles, func(i, j int) bool {
		if v.Roles[i].Stage != v.Roles[j].Stage {
			return v.Roles[i].Stage < v.Roles[j].Stage
		}
		return v.Roles[i].Role < v.Roles[j].Role
	})
	return v
}

// addOverride fills the config max and the override flag of the pool view.
func (t *Taker) addOverride(v *PoolView) {
	if t.s.Config != nil {
		if c := t.s.Config(); c != nil {
			v.ConfigMax = c.MaxPods
		}
	}
	if t.s.Override != nil {
		_, v.Override = t.s.Override()
	}
}

// addRolling fills the rolling 24h, 7d and 30d figures and the partial-30d
// marker, from one SpendPeriods query.
func (t *Taker) addRolling(ctx context.Context, snap *Snapshot, fail func(string, error)) {
	now := snap.TakenAt
	bounds := []state.PeriodBounds{
		{Name: PeriodLast24h, From: now.Add(-24 * time.Hour)},
		{Name: PeriodLast7d, From: now.Add(-7 * 24 * time.Hour)},
		{Name: PeriodLast30d, From: now.Add(-30 * 24 * time.Hour)},
	}
	per, repo, err := t.s.State.SpendPeriods(ctx, bounds)
	if err != nil {
		fail("rolling spend", err)
		return
	}
	addPeriods(&snap.Spend, bounds, per, repo)
	first, ok, err := t.s.State.EarliestUsage(ctx)
	if err != nil {
		fail("earliest usage", err)
		return
	}
	if ok && first.After(bounds[2].From) {
		snap.Spend.Since30d = first.UTC()
	}
}

// addPeriods fills the rolling figures of v. A role with no spend today or in
// the session but some in a rolling period is added.
func addPeriods(v *SpendView, bounds []state.PeriodBounds, per map[state.RoleKey][]state.Spend, repo []state.Spend) {
	set := func(dst *[3]*SpendPeriod, sp []state.Spend) {
		for i, d := range dst {
			if d != nil && i < len(sp) {
				*d = spendPeriod(bounds[i].Name, sp[i])
			}
		}
	}
	set(&[3]*SpendPeriod{&v.Last24h, &v.Last7d, &v.Last30d}, repo)
	idx := map[state.RoleKey]int{}
	for i, r := range v.Roles {
		idx[state.RoleKey{Stage: r.Stage, Role: r.Role}] = i
	}
	for k, sp := range per {
		i, ok := idx[k]
		if !ok {
			v.Roles = append(v.Roles, RoleSpend{Stage: k.Stage, Role: k.Role, Today: spendPeriod(PeriodToday, state.Spend{})})
			i = len(v.Roles) - 1
		}
		r := &v.Roles[i]
		set(&[3]*SpendPeriod{&r.Last24h, &r.Last7d, &r.Last30d}, sp)
	}
	sort.Slice(v.Roles, func(i, j int) bool {
		if v.Roles[i].Stage != v.Roles[j].Stage {
			return v.Roles[i].Stage < v.Roles[j].Stage
		}
		return v.Roles[i].Role < v.Roles[j].Role
	})
}

// addSession fills the session figures of v from the session's SpendSince
// result. A role with no spend today but some this session is added.
func addSession(v *SpendView, per map[state.RoleKey]state.Spend, repo state.Spend) {
	v.Session = spendPeriod(PeriodSession, repo)
	idx := map[state.RoleKey]int{}
	for i, r := range v.Roles {
		idx[state.RoleKey{Stage: r.Stage, Role: r.Role}] = i
	}
	for k, sp := range per {
		if i, ok := idx[k]; ok {
			v.Roles[i].Session = spendPeriod(PeriodSession, sp)
			continue
		}
		v.Roles = append(v.Roles, RoleSpend{Stage: k.Stage, Role: k.Role,
			Today: spendPeriod(PeriodToday, state.Spend{}), Session: spendPeriod(PeriodSession, sp)})
	}
	sort.Slice(v.Roles, func(i, j int) bool {
		if v.Roles[i].Stage != v.Roles[j].Stage {
			return v.Roles[i].Stage < v.Roles[j].Stage
		}
		return v.Roles[i].Role < v.Roles[j].Role
	})
}

type median struct {
	d  time.Duration
	ok bool
}

// medians reads the duration median of every distinct (stage, role) that has
// a running job or a configured role, once per Take, not once per job.
func (t *Taker) medians(ctx context.Context, running []state.Job, cfg *config.Resolved, fail func(string, error)) map[state.RoleKey]median {
	out := map[state.RoleKey]median{}
	keys := map[state.RoleKey]bool{}
	if cfg != nil {
		for _, r := range cfg.Roles {
			for _, st := range []string{"scanner", "triage", "worker", "review"} {
				if stageMatches(r.Kind, st) {
					keys[state.RoleKey{Stage: st, Role: r.Name}] = true
				}
			}
		}
	}
	for _, j := range running {
		keys[state.RoleKey{Stage: j.Stage, Role: j.Role}] = true
	}
	for k := range keys {
		ds, err := t.s.State.RoleDurations(ctx, k, etaSamples)
		if err != nil {
			fail(fmt.Sprintf("durations %s:%s", k.Stage, k.Role), err)
			continue
		}
		d, ok := Median(ds)
		out[k] = median{d, ok}
	}
	return out
}

// loopOfClass maps a pool class to the loop that claims it.
var loopOfClass = map[string]string{"review": "reviewers", "worker": "workers", "triage": "triage", "scanner": "scanners"}

func loopInterval(iv config.Intervals, loop string) time.Duration {
	switch loop {
	case "reviewers":
		return time.Duration(iv.Reviewers)
	case "workers":
		return time.Duration(iv.Workers)
	case "triage":
		return time.Duration(iv.Triage)
	case "scanners":
		return time.Duration(iv.Scanners)
	}
	return 0
}

// queuedViews estimates slot-waiting work: the claiming loop's next tick (its
// last start plus its interval) plus the role's median duration.
func queuedViews(waiting []Waiting, ticks []TickView, cfg *config.Resolved, medians map[state.RoleKey]median, now time.Time) []QueuedETAView {
	var out []QueuedETAView
	for _, w := range waiting {
		if w.Reason != ReasonSlot {
			continue
		}
		v := QueuedETAView{Class: w.Class, Role: w.Role, Count: w.Count}
		if cfg != nil {
			loop := loopOfClass[w.Class]
			if iv := loopInterval(cfg.Intervals, loop); iv > 0 {
				for _, tk := range ticks {
					if tk.Loop == loop && !tk.Start.IsZero() {
						v.NextTick = tk.Start.Add(iv)
					}
				}
			}
		}
		m := medians[state.RoleKey{Stage: w.Class, Role: w.Role}]
		v.Median, v.MedianOK = m.d, m.ok
		v.ETA = QueuedETA(now, v.NextTick, v.Median, v.MedianOK)
		out = append(out, v)
	}
	return out
}

// scannerOpenCounts counts the mirror's open issues (not PRs) per ard:scanner:
// label, the same set the scanner's backpressure counts.
func (t *Taker) scannerOpenCounts() map[string]int {
	out := map[string]int{}
	if t.s.Mirror == nil {
		return out
	}
	for _, it := range t.s.Mirror.Open() {
		if it.IsPR || it.State != "open" {
			continue
		}
		for _, l := range it.Labels {
			if strings.HasPrefix(l, labels.Prefix+"scanner:") {
				out[l]++
			}
		}
	}
	return out
}

// StarterView is the starter drift the command center shows. Pure data, so
// the UI does not depend on the drift checker.
type StarterView struct {
	Drifted     int      // files not current
	Warnings    int      // of those, warnings
	Warn        []string // one line per warning, "scanners/cve: scan is behind the starter"
	BinaryOlder bool     // ard is older than .ard/ard-init.lock: no per-file drift
	Proposed    int      // number of the open ard-init PR this session proposed; 0 none
}
