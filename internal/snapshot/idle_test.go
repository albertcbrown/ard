package snapshot

import (
	"testing"
	"time"

	"github.com/albertcbrown/ard/internal/budget"
	"github.com/albertcbrown/ard/internal/controller"
)

func skips(m map[string]int) map[string]controller.TickOutcome {
	return map[string]controller.TickOutcome{"workers": {Skips: m, At: now}}
}

func TestIdleReasonEvery(t *testing.T) {
	until := now.Add(time.Hour)
	next := now.Add(5 * time.Minute)
	for _, c := range []struct {
		name string
		in   IdleInputs
		code string
	}{
		{"paused", IdleInputs{Pause: []PauseView{{Loop: "workers", Reason: controller.ReasonLabel}}}, IdlePaused},
		{"usage-limited", IdleInputs{Blocks: []BlockView{{Family: "opus", Until: until}}}, IdleUsageLimited},
		{"serial", IdleInputs{Pool: PoolView{Max: 1, Used: 1, Waiting: []Waiting{{Reason: ReasonSlot, Count: 2}}}}, IdleSerial},
		{"budget", IdleInputs{CappedNow: []budget.Cap{{Scope: "repo"}}}, IdleBudget},
		{"pool-full", IdleInputs{Pool: PoolView{Max: 3, Used: 3}}, IdlePoolFull},
		{"pool-draining", IdleInputs{Pool: PoolView{Max: 2, Used: 3}}, IdlePoolDraining},
		{"waiting-on-you", IdleInputs{Approvals: 2, NeedsHuman: 1}, IdleWaitingOnYou},
		{"waiting-on-you-skip", IdleInputs{Outcomes: skips(map[string]int{controller.SkipAwaitingApproval: 1})}, IdleWaitingOnYou},
		{"waiting-on-github", IdleInputs{Outcomes: skips(map[string]int{"checks_pending": 1})}, IdleWaitingGitHub},
		{"issue-busy", IdleInputs{Outcomes: skips(map[string]int{controller.SkipBusy: 1})}, IdleIssueBusy},
		{"held", IdleInputs{Outcomes: skips(map[string]int{controller.SkipHeld: 1})}, IdleHeld},
		{"errors", IdleInputs{Ticks: []TickView{{Loop: "triage", Err: "boom"}}}, IdleErrors},
		{"config-error", IdleInputs{Errors: []string{"spend: x"}}, IdleErrors},
		{"nothing", IdleInputs{Ticks: []TickView{{Loop: "scanners", NextAt: next}, {Loop: "triage", NextAt: next.Add(time.Minute)}}}, IdleNothing},
	} {
		t.Run(c.name, func(t *testing.T) {
			got := IdleReason(c.in)
			if got.Code != c.code || got.Text == "" {
				t.Fatalf("IdleReason = %+v, want %s", got, c.code)
			}
		})
	}
}

func TestIdleDetails(t *testing.T) {
	until := now.Add(time.Hour)
	if g := IdleReason(IdleInputs{Pause: []PauseView{{Reason: controller.ReasonPauseFile}}}); g.Source != "pause-file" {
		t.Fatalf("source = %q", g.Source)
	}
	if g := IdleReason(IdleInputs{Blocks: []BlockView{{Until: now}, {Until: until}}}); !g.Until.Equal(until) {
		t.Fatalf("until = %v", g.Until)
	}
	if g := IdleReason(IdleInputs{Approvals: 2, NeedsHuman: 1}); g.YouApprovals != 2 || g.YouNeedsHuman != 1 || g.Count != 3 {
		t.Fatalf("counts = %+v", g)
	}
	n := now.Add(time.Minute)
	if g := IdleReason(IdleInputs{Ticks: []TickView{{Loop: "scanners", NextAt: n}, {Loop: "triage", NextAt: n.Add(time.Minute)}}}); !g.NextScan.Equal(n) || !g.NextTriage.Equal(n.Add(time.Minute)) {
		t.Fatalf("next = %+v", g)
	}
}

func TestIdlePrecedence(t *testing.T) {
	in := IdleInputs{
		Pause:     []PauseView{{Reason: controller.ReasonLabel}},
		CappedNow: []budget.Cap{{Scope: "repo"}},
		Approvals: 1,
	}
	if g := IdleReason(in); g.Code != IdlePaused {
		t.Fatalf("paused and budget gave %s", g.Code)
	}
	in.Pause = nil
	if g := IdleReason(in); g.Code != IdleBudget {
		t.Fatalf("budget and approvals gave %s", g.Code)
	}
	in.CappedNow = nil
	in.Outcomes = skips(map[string]int{"checks_pending": 1})
	if g := IdleReason(in); g.Code != IdleWaitingOnYou {
		t.Fatalf("you before github, got %s", g.Code)
	}
}
