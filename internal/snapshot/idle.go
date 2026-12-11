package snapshot

import (
	"fmt"
	"github.com/albertcbrown/ard/internal/timefmt"
	"strings"
	"time"

	"github.com/albertcbrown/ard/internal/budget"
	"github.com/albertcbrown/ard/internal/controller"
	"github.com/albertcbrown/ard/internal/prgate"
)

// Idle-reason codes, in the order IdleReason tests them.
const (
	IdlePaused        = "paused"
	IdleUsageLimited  = "usage-limited"
	IdleSerial        = "serial"
	IdleBudget        = "budget-capped"
	IdlePoolFull      = "pool-full"
	IdlePoolDraining  = "pool-draining"
	IdleWaitingOnYou  = "waiting-on-you"
	IdleWaitingGitHub = "waiting-on-github"
	IdleIssueBusy     = "issue-busy"
	IdleHeld          = "held"
	IdleErrors        = "errors"
	IdleNothing       = "nothing-to-do"
)

// Idle is why ard is not starting work.
type Idle struct {
	Code string
	Text string
	// Source is the pause source (kill switch) for IdlePaused.
	Source string
	// Until is when a usage limit ends (IdleUsageLimited).
	Until time.Time
	// NextScan and NextTriage are the next scheduled ticks (IdleNothing).
	NextScan, NextTriage time.Time
	// Count is the number of items behind the reason; YouApprovals and
	// YouNeedsHuman split IdleWaitingOnYou.
	Count         int
	YouApprovals  int
	YouNeedsHuman int
}

// IdleInputs are everything IdleReason reads.
type IdleInputs struct {
	Pause      []PauseView
	Blocks     []BlockView
	CappedNow  []budget.Cap
	Pool       PoolView
	Outcomes   map[string]controller.TickOutcome
	Ticks      []TickView
	Approvals  int // issues in the approval queue
	NeedsHuman int // open issues labelled ard:needs-human
	Errors     []string
}

type skipClass int

const (
	classOther skipClass = iota
	classYou
	classGitHub
	classBusy
	classHeld
)

func classify(reason string) skipClass {
	switch reason {
	case controller.SkipAwaitingApproval, "needs_approval", "issue_closed_or_blocked", prgate.ReasonChanges, prgate.ReasonBlocked:
		return classYou
	case prgate.ReasonPending, prgate.ReasonRunning, prgate.ReasonNoReviews, prgate.ReasonStale, "checks_pending":
		return classGitHub
	case controller.SkipBusy, "job_running", "worker_running":
		return classBusy
	case controller.SkipHeld:
		return classHeld
	}
	return classOther
}

// IdleReason returns the first reason that applies, in the order of the
// command-center spec: paused, usage limit or serial mode, budget cap, pool
// full or draining, waiting on you, waiting on GitHub, issue busy, held,
// errors, nothing to do.
func IdleReason(in IdleInputs) Idle {
	if len(in.Pause) > 0 {
		p := in.Pause[0]
		return Idle{Code: IdlePaused, Source: string(p.Reason), Text: fmt.Sprintf("paused (%s)", p.Reason)}
	}
	var until time.Time
	for _, b := range in.Blocks {
		if b.Until.After(until) {
			until = b.Until
		}
	}
	if !until.IsZero() {
		return Idle{Code: IdleUsageLimited, Until: until, Text: "usage limited until " + timefmt.Current().Clock(until)}
	}
	slotWait := 0
	for _, w := range in.Pool.Waiting {
		if w.Reason == ReasonSlot {
			slotWait += w.Count
		}
	}
	if in.Pool.Max == 1 && slotWait > 0 {
		return Idle{Code: IdleSerial, Count: slotWait, Text: "serial mode: max_pods is 1, one job at a time"}
	}
	if len(in.CappedNow) > 0 {
		return Idle{Code: IdleBudget, Count: len(in.CappedNow), Text: "budget capped for today"}
	}
	if in.Pool.Used > in.Pool.Max && in.Pool.Max > 0 {
		return Idle{Code: IdlePoolDraining, Text: "pool draining to a lower max_pods"}
	}
	if in.Pool.Max > 0 && in.Pool.Used >= in.Pool.Max {
		return Idle{Code: IdlePoolFull, Count: slotWait, Text: fmt.Sprintf("pool full (%d/%d slots)", in.Pool.Used, in.Pool.Max)}
	}

	var counts [5]int
	for _, o := range in.Outcomes {
		for r, n := range o.Skips {
			counts[classify(r)] += n
		}
	}
	you := in.Approvals + in.NeedsHuman + counts[classYou]
	if you > 0 {
		return Idle{Code: IdleWaitingOnYou, Count: you, YouApprovals: in.Approvals, YouNeedsHuman: in.NeedsHuman,
			Text: fmt.Sprintf("waiting on you: %d approval, %d needs-human, %d other", in.Approvals, in.NeedsHuman, counts[classYou])}
	}
	if n := counts[classGitHub]; n > 0 {
		return Idle{Code: IdleWaitingGitHub, Count: n, Text: fmt.Sprintf("waiting on GitHub: %d PR (checks or reviews)", n)}
	}
	if n := counts[classBusy]; n > 0 {
		return Idle{Code: IdleIssueBusy, Count: n, Text: fmt.Sprintf("%d issue busy with another job", n)}
	}
	if n := counts[classHeld]; n > 0 {
		return Idle{Code: IdleHeld, Count: n, Text: fmt.Sprintf("%d issue held", n)}
	}
	var errs []string
	errs = append(errs, in.Errors...)
	for _, t := range in.Ticks {
		if t.Err != "" {
			errs = append(errs, t.Loop+": "+t.Err)
		}
	}
	for l, o := range in.Outcomes {
		if o.Err != "" {
			errs = append(errs, l+": "+o.Err)
		}
	}
	if len(errs) > 0 {
		return Idle{Code: IdleErrors, Count: len(errs), Text: "errors: " + strings.Join(errs[:1], "")}
	}
	idle := Idle{Code: IdleNothing, Text: "nothing to do"}
	for _, t := range in.Ticks {
		switch t.Loop {
		case "scanners":
			idle.NextScan = t.NextAt
		case "triage":
			idle.NextTriage = t.NextAt
		}
	}
	return idle
}
