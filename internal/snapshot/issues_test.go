package snapshot

import (
	"context"
	"strings"
	"testing"
	"time"

	"github.com/albertcbrown/ard/internal/config"

	"github.com/albertcbrown/ard/internal/controller"
	"github.com/albertcbrown/ard/internal/state"
)

func TestIssueCacheBounded(t *testing.T) {
	c := NewIssueCache()
	var in []CachedIssue
	for i := 1; i <= IssueCacheCap+50; i++ {
		in = append(in, CachedIssue{Number: i, Title: "t"})
	}
	c.Add(now, in...)
	got, asOf := c.View(now)
	if len(got) != IssueCacheCap {
		t.Fatalf("len = %d, want %d", len(got), IssueCacheCap)
	}
	if got[0].Number != 51 {
		t.Fatalf("lowest kept = %d, want 51", got[0].Number)
	}
	if !asOf.Equal(now) {
		t.Fatalf("asOf = %v", asOf)
	}
}

func TestIssueCacheTitleBoundedAndExpiry(t *testing.T) {
	c := NewIssueCache()
	c.Add(now, CachedIssue{Number: 1, Title: strings.Repeat("x", 5000)}, CachedIssue{Number: 0})
	got, _ := c.View(now)
	if len(got) != 1 || len([]rune(got[0].Title)) != maxTitleRunes {
		t.Fatalf("got %+v", got)
	}
	if got, _ := c.View(now.Add(2 * time.Hour)); len(got) != 0 {
		t.Fatalf("stale entry kept: %+v", got)
	}
	c.Add(now, CachedIssue{Number: 2})
	c.Remove(2)
	if got, _ := c.View(now); len(got) != 0 {
		t.Fatalf("removed entry kept: %+v", got)
	}
}

func TestIssueCacheKeepsAndBoundsBody(t *testing.T) {
	c := NewIssueCache()
	c.Add(now, CachedIssue{Number: 1, Body: "hello"}, CachedIssue{Number: 2, Body: strings.Repeat("y", 40000)})
	got, _ := c.View(now)
	if got[0].Body != "hello" || len([]rune(got[1].Body)) != maxBodyRunes {
		t.Fatalf("bodies: %d %d", len(got[0].Body), len(got[1].Body))
	}
}

type outControl struct {
	fakeControl
	o map[string]controller.TickOutcome
}

func (f outControl) Outcomes() map[string]controller.TickOutcome { return f.o }

func TestTakeOpenIssuesBlockingAndNeedsYou(t *testing.T) {
	cache := NewIssueCache()
	cache.Add(now,
		CachedIssue{Number: 1, Title: "held one", Labels: []string{"ard:hold"}},
		CachedIssue{Number: 2, Title: "stuck", Labels: []string{"ard:needs-human"}},
		CachedIssue{Number: 3, Title: "fine", Body: "details"})
	st := &fakeState{}
	ring := NewRing(10)
	for i := 0; i < 2; i++ { // the warning is logged once per role; shown once
		ring.Append(Event{Time: now, Msg: HostUntrustedMsg})
	}
	oc := outControl{o: map[string]controller.TickOutcome{
		"merger": {At: now, Items: []controller.SkipItem{{Number: 9, Reason: "needs_approval"}, {Number: 10, Reason: "reviews_stale"}}},
	}}
	snap := taker(Sources{Issues: cache, State: st, Control: oc, Ring: ring, Approvals: fakeQueue{{Issue: 5, Title: "plan", Role: "engineer"}}}).Take(context.Background())

	if len(snap.Open) != 3 || snap.Open[0].Block == nil || snap.Open[0].Block.Code != BlockHeld || snap.Open[2].Block != nil {
		t.Fatalf("Open = %+v", snap.Open)
	}
	if snap.Open[2].Body != "details" {
		t.Fatalf("Body not copied: %+v", snap.Open[2])
	}
	if !snap.OpenAsOf.Equal(now) {
		t.Fatalf("OpenAsOf = %v", snap.OpenAsOf)
	}
	if len(snap.PRHolds) != 2 || snap.PRHolds[1].Block.Code != BlockReviewsStale {
		t.Fatalf("PRHolds = %+v", snap.PRHolds)
	}
	count := map[string]int{}
	for _, n := range snap.NeedsYou {
		count[n.Code]++
	}
	want := map[string]int{"needs-human": 1, "approval": 1, "needs-approval": 1}
	for k, v := range want {
		if count[k] != v {
			t.Errorf("NeedsYou %s = %d, want %d (%+v)", k, count[k], v, snap.NeedsYou)
		}
	}
	if count["host-untrusted"] != 0 || !snap.Config.HostUntrusted {
		t.Fatalf("host warning: NeedsYou %+v, Config.HostUntrusted %v", snap.NeedsYou, snap.Config.HostUntrusted)
	}
	// The flag stands after the event rolls out of the ring.
	tk := taker(Sources{Ring: ring})
	tk.Take(context.Background())
	tk.s.Ring = NewRing(10)
	if !tk.Take(context.Background()).Config.HostUntrusted {
		t.Fatal("sticky host flag lost")
	}
}

func TestHostModeNotInNeedsYou(t *testing.T) {
	info := func() Config {
		return Config{ExecutorMode: ModeHost, HostReach: []string{"~/.config/gh"}, Repo: "o/r"}
	}
	snap := taker(Sources{Info: info, Ring: NewRing(10)}).Take(context.Background())
	for _, n := range snap.NeedsYou {
		if n.Code == "host-untrusted" {
			t.Fatalf("NeedsYou has host-untrusted: %+v", snap.NeedsYou)
		}
	}
	c := snap.Config
	if !c.HostUntrusted || len(c.HostReach) == 0 || c.HostFix == "" || c.Repo != "o/r" {
		t.Fatalf("Config = %+v", c)
	}
	info = func() Config { return Config{ExecutorMode: ModeDocker} }
	if taker(Sources{Info: info}).Take(context.Background()).Config.HostUntrusted {
		t.Fatal("docker mode reports host")
	}
}

func TestConfigViewFromResolved(t *testing.T) {
	c := &config.Resolved{MaxPods: 3, Agent: "claude", Intervals: config.Intervals{Workers: config.Duration(5 * time.Minute)},
		Limits: config.Limits{StopWorkersPct: 75, StopAllPct: 90, WeeklyStopAllPct: 90},
		Roles: []config.Role{
			{Kind: config.KindScanner, Name: "sc", Every: time.Hour, MaxOpen: 5, ScanPath: "x"},
			{Kind: config.KindWorker, Name: "eng", Model: "m1", Dockerfile: "d"},
			{Kind: config.KindWorker, Name: "plain"},
		}}
	pl := fakePool{}
	snap := taker(Sources{Config: func() *config.Resolved { return c }, Info: func() Config { return Config{ExecutorMode: ModeHost} },
		Pool: func() PoolSource { return pl }, Override: func() (int, bool) { return 5, true }}).Take(context.Background())
	cv := snap.Config
	if cv.MaxPodsConfig != 3 || len(cv.Scanners) != 1 || cv.Scanners[0].MaxOpen != 5 || len(cv.Stages) != 2 {
		t.Fatalf("Config = %+v", cv)
	}
	if cv.Stages[1].Roles[0].Host || !cv.Stages[1].Roles[1].Host || cv.Stages[1].Roles[0].Model != "m1" || cv.Stages[1].Roles[1].Agent != "claude" {
		t.Fatalf("worker roles = %+v", cv.Stages[1].Roles)
	}
	last := cv.Intervals[len(cv.Intervals)-1]
	if last.Name != "issues" {
		t.Fatalf("last interval = %+v, want issues", last)
	}
	if cv.Intervals[2].D != 5*time.Minute || cv.Limits[0].Pct != "75%" {
		t.Fatalf("intervals/limits = %+v %+v", cv.Intervals, cv.Limits)
	}
}

func TestConfigViewDockerRoleHost(t *testing.T) {
	c := &config.Resolved{Agent: "claude", Roles: []config.Role{
		{Kind: config.KindScanner, Name: "det", ScanPath: "x"},
		{Kind: config.KindScanner, Name: "llm"},
		{Kind: config.KindWorker, Name: "plain"},
	}}
	snap := taker(Sources{Config: func() *config.Resolved { return c },
		Info: func() Config { return Config{ExecutorMode: ModeDocker} }}).Take(context.Background())
	sc := snap.Config.Stages[0].Roles
	wk := snap.Config.Stages[1].Roles
	if !sc[0].Host || sc[1].Host || wk[0].Host {
		t.Fatalf("docker-mode host flags: %+v %+v", sc, wk)
	}
}

type recentState struct {
	fakeState
	jobs []state.Job
}

func (f *recentState) RecentJobs(context.Context, int) ([]state.Job, error) { return f.jobs, nil }

func TestTakeTimelineAndFailedNeedsYou(t *testing.T) {
	cache := NewIssueCache()
	cache.Add(now, CachedIssue{Number: 7, Title: "x", Labels: []string{"ard:tests:failed"}})
	st := &recentState{jobs: []state.Job{{ID: "j1", Issue: 7, Stage: "worker", Role: "engineer", Status: state.StatusFailed,
		FailReason: "tests failed", CreatedAt: now.Add(-time.Hour), EndedAt: now.Add(-time.Minute)}}}
	snap := taker(Sources{Issues: cache, State: st}).Take(context.Background())
	if len(snap.Open) != 1 || len(snap.Open[0].Timeline) != 1 || snap.Open[0].Closeout.Reason != "tests failed" {
		t.Fatalf("Open = %+v", snap.Open)
	}
	if snap.Open[0].Block == nil || snap.Open[0].Block.Code != BlockTestsFailed {
		t.Fatalf("Block = %+v", snap.Open[0].Block)
	}
	found := false
	for _, n := range snap.NeedsYou {
		found = found || n.Code == "failed" && n.Issue == 7
	}
	if !found {
		t.Fatalf("no failed item: %+v", snap.NeedsYou)
	}
}

func TestTakeIdleFromOutcomes(t *testing.T) {
	oc := outControl{o: map[string]controller.TickOutcome{"workers": {At: now, Skips: map[string]int{controller.SkipBusy: 2}}}}
	if snap := taker(Sources{Control: oc}).Take(context.Background()); snap.Idle.Code != IdleIssueBusy {
		t.Fatalf("Idle = %+v", snap.Idle)
	}
}

func TestReplaceDropsMissingAndBounds(t *testing.T) {
	now := time.Date(2026, 12, 10, 10, 0, 0, 0, time.UTC)
	c := NewIssueCache()
	c.Add(now, CachedIssue{Number: 1}, CachedIssue{Number: 2})
	var in []CachedIssue
	for i := 2; i < 2+IssueCacheCap+5; i++ {
		in = append(in, CachedIssue{Number: i, Title: "t"})
	}
	later := now.Add(time.Minute)
	c.Replace(later, in)
	got, asOf := c.View(later)
	if len(got) != IssueCacheCap || got[0].Number != 7 || !asOf.Equal(later) {
		t.Fatalf("got %d issues from #%d as of %v", len(got), got[0].Number, asOf)
	}
}

// The issues loop's listing carries no blockers: Replace keeps the ones the
// triage gate recorded, as Add does.
func TestReplaceKeepsRecordedBlockers(t *testing.T) {
	now := time.Date(2026, 12, 10, 10, 0, 0, 0, time.UTC)
	c := NewIssueCache()
	c.SetBlockers(5, []Blocker{{Name: "#4", State: "open"}})
	c.Replace(now, []CachedIssue{{Number: 5}, {Number: 6}})
	got, _ := c.View(now)
	if len(got) != 2 || len(got[0].Blockers) != 1 || got[0].Blockers[0].Name != "#4" || got[1].Blockers != nil {
		t.Fatalf("got %+v, want #5 blocked by #4 and #6 with none", got)
	}
}

func TestReplaceClosedBounded(t *testing.T) {
	c := NewIssueCache()
	var in []CachedIssue
	for i := 1; i <= IssueCacheCap+3; i++ {
		in = append(in, CachedIssue{Number: i})
	}
	c.ReplaceClosed(in)
	got := c.Closed()
	if len(got) != IssueCacheCap || got[0].Number != 4 {
		t.Fatalf("closed = %d from #%d", len(got), got[0].Number)
	}
	c.ReplaceClosed(nil)
	if len(c.Closed()) != 0 {
		t.Error("closed not replaced")
	}
}

func TestPRHoldsLinkIssue(t *testing.T) {
	cache := NewIssueCache()
	cache.Add(now, CachedIssue{Number: 742, Title: "T"})
	st := &recentState{jobs: []state.Job{{ID: "a", Issue: 742, PR: 761, CreatedAt: now}}}
	oc := outControl{o: map[string]controller.TickOutcome{
		"merger": {At: now, Items: []controller.SkipItem{{Number: 761, Reason: "checks_pending"}, {Number: 800, Reason: "checks_pending"}}},
	}}
	snap := taker(Sources{Issues: cache, State: st, Control: oc, Ring: NewRing(10)}).Take(context.Background())
	if len(snap.PRHolds) != 2 {
		t.Fatalf("PRHolds = %+v", snap.PRHolds)
	}
	if h := snap.PRHolds[0]; h.PR != 761 || h.Issue != 742 || h.Title != "T" {
		t.Errorf("linked hold = %+v", h)
	}
	if h := snap.PRHolds[1]; h.Issue != 0 || h.Title != "" {
		t.Errorf("unlinked hold = %+v", h)
	}
}

func TestReplaceClosedKeepsCloseFields(t *testing.T) {
	c := NewIssueCache()
	at := time.Date(2026, 3, 10, 1, 2, 3, 0, time.UTC)
	c.ReplaceClosed([]CachedIssue{{Number: 5, ClosedAt: at, StateReason: "completed"}})
	got := c.Closed()
	if len(got) != 1 || !got[0].ClosedAt.Equal(at) || got[0].StateReason != "completed" {
		t.Fatalf("closed = %+v", got)
	}
}

func TestIssueCacheKeepsAuthorAndPR(t *testing.T) {
	long := strings.Repeat("a", 300)
	c := NewIssueCache()
	c.Add(now, CachedIssue{Number: 1, Author: "al", PR: 4})
	c.Replace(now, []CachedIssue{{Number: 2, Author: long, PR: 5}})
	c.ReplaceClosed([]CachedIssue{{Number: 3, Author: "zed", PR: 6}})
	open, _ := c.View(now)
	if len(open) != 1 || open[0].PR != 5 || len([]rune(open[0].Author)) != maxAuthorRunes {
		t.Errorf("open = %+v", open)
	}
	if cl := c.Closed(); len(cl) != 1 || cl[0].Author != "zed" || cl[0].PR != 6 {
		t.Errorf("closed = %+v", cl)
	}
	c.Add(now, CachedIssue{Number: 7, Author: "al", PR: 4})
	if open, _ = c.View(now); open[len(open)-1].Author != "al" || open[len(open)-1].PR != 4 {
		t.Errorf("Add lost fields: %+v", open)
	}
}

func TestReplaceClosedKeepsBlockers(t *testing.T) {
	c := NewIssueCache()
	c.Add(now, CachedIssue{Number: 5, Title: "t"})
	c.SetBlockers(5, []Blocker{{Name: "#2"}})
	c.Remove(5)
	c.ReplaceClosed([]CachedIssue{{Number: 5, Title: "t"}})
	got := c.Closed()
	if len(got) != 1 || len(got[0].Blockers) != 1 || got[0].Blockers[0].Name != "#2" {
		t.Fatalf("closed = %+v", got)
	}
}
