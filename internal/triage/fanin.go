package triage

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"sort"
	"strings"
	"time"

	"github.com/albertcbrown/ard/internal/agentjob"
	"github.com/albertcbrown/ard/internal/closeout"
	"github.com/albertcbrown/ard/internal/config"
	"github.com/albertcbrown/ard/internal/controller"
	"github.com/albertcbrown/ard/internal/github"
	"github.com/albertcbrown/ard/internal/intake"
	"github.com/albertcbrown/ard/internal/labels"
	"github.com/albertcbrown/ard/internal/mirror"
	"github.com/albertcbrown/ard/internal/state"
)

type fanInVerdict int

const (
	fSkip  fanInVerdict = iota // not the gate's business (yet)
	fWait                      // triage not finished
	fHuman                     // put it to a human: comment + ard:needs-human
	fReady                     // triage finished; caller checks the body hash, then approval
)

func (v fanInVerdict) String() string { return [...]string{"skip", "wait", "human", "ready"}[v] }

// Reasons. Fixed text: never issue text.
const (
	rLeadNotDone    = "lead-not-done"
	rGuarded        = "guarded"
	rWorkerStarted  = "worker-started"
	rLeadRequested  = "lead-requested"
	rTriageRunning  = "triage-running"
	rWaiting        = "waiting"
	rUnknownRole    = "unknown-role"
	rNoWorker       = "no-worker"
	rWorkerGone     = "worker-gone"
	rReady          = "ready"
	rBodyChanged    = "body-changed"
	rApprovalNeeded = "approval-needed"
	rApprovalBad    = "approval-refused"
	rStart          = "start"
	rNoPlan         = "no-plan"
	rBadTests       = "bad-tests"
)

type fanInInput struct {
	Labels  []string        // the fresh re-read
	Triage  map[string]bool // configured triage role names
	Workers map[string]bool // configured worker role names
	Busy    bool            // a triage job of this issue is running in state
	Worker  string          // the lead's validated choice from LeadWorker; "" = none or no record
	// Sequence is the worker roles to run, in order (config WorkerSequence of
	// the lead's choice). When empty, Worker alone is the sequence.
	Sequence []string
}

type fanInResult struct {
	Verdict fanInVerdict
	Reason  string
	Role    string // the triage role a wait or unknown-role names
	Worker  string // fReady and worker-gone only
	Line    int    // bad-tests only: the line in plan.md
	// Seq is the worker sequence (fReady and the gate's human reasons).
	Seq []string
}

// decideFanIn is the gate. Pure; the first matching check wins.
func decideFanIn(in fanInInput) fanInResult {
	if !hasLabel(in.Labels, labels.Done(labels.StageTriage, leadRole)) {
		return fanInResult{Verdict: fSkip, Reason: rLeadNotDone}
	}
	if hasAny(in.Labels, []string{labels.NeedsHuman, labels.Hold, labels.ExecutorFailed}) {
		return fanInResult{Verdict: fSkip, Reason: rGuarded}
	}
	var requested []string
	running := in.Busy
	for _, l := range in.Labels {
		p, ok := labels.Parse(l)
		if !ok || p.Kind != labels.KindRole {
			continue
		}
		switch {
		case p.Stage == labels.StageWorker:
			// A worker already gated, started by a human, or in a fix round.
			return fanInResult{Verdict: fSkip, Reason: rWorkerStarted}
		case p.Stage == labels.StageTriage && p.State == labels.StateRequest:
			requested = append(requested, p.Role)
		case p.Stage == labels.StageTriage && p.State == labels.StateRunning:
			running = true
		}
	}
	if hasLabel(in.Labels, labels.Pending) {
		return fanInResult{Verdict: fSkip, Reason: rLeadRequested}
	}
	if running {
		return fanInResult{Verdict: fWait, Reason: rTriageRunning}
	}
	sort.Strings(requested)
	wait := ""
	for _, r := range requested {
		if !in.Triage[r] {
			return fanInResult{Verdict: fHuman, Reason: rUnknownRole, Role: r}
		}
		if wait == "" && !hasLabel(in.Labels, labels.Done(labels.StageTriage, r)) {
			wait = r
		}
	}
	if wait != "" {
		return fanInResult{Verdict: fWait, Reason: rWaiting, Role: wait}
	}
	seq := in.Sequence
	if len(seq) == 0 && in.Worker != "" {
		seq = []string{in.Worker}
	}
	if len(seq) == 0 {
		return fanInResult{Verdict: fHuman, Reason: rNoWorker}
	}
	for _, w := range seq {
		if !in.Workers[w] {
			return fanInResult{Verdict: fHuman, Reason: rWorkerGone, Worker: w, Seq: seq}
		}
	}
	// Only the first worker is requested; each hands off to the next.
	return fanInResult{Verdict: fReady, Reason: rReady, Worker: seq[0], Seq: seq}
}

// approvalEvent returns the labeled event behind the current ard:approved: the
// latest "labeled" for it, reset by a later "unlabeled". Pure.
func approvalEvent(tl []github.TimelineEvent) (github.TimelineEvent, bool) {
	var ev github.TimelineEvent
	found := false
	for _, e := range tl {
		if !strings.EqualFold(e.Label, labels.Approved) {
			continue
		}
		switch e.Event {
		case "labeled":
			ev, found = e, true
		case "unlabeled":
			ev, found = github.TimelineEvent{}, false
		}
	}
	return ev, found
}

// lastTriageDone returns when the latest ard:triage:<role>:done label was
// added. ok is false when the timeline shows none.
func lastTriageDone(tl []github.TimelineEvent) (time.Time, bool) {
	var at time.Time
	ok := false
	for _, e := range tl {
		if e.Event != "labeled" {
			continue
		}
		p, valid := labels.Parse(e.Label)
		if !valid || p.Kind != labels.KindRole || p.Stage != labels.StageTriage || p.State != labels.StateDone {
			continue
		}
		if !ok || e.CreatedAt.After(at) {
			at, ok = e.CreatedAt, true
		}
	}
	return at, ok
}

func names(rs []config.Role) map[string]bool {
	m := make(map[string]bool, len(rs))
	for _, r := range rs {
		m[r.Name] = true
	}
	return m
}

// fanIn is the fan-in gate step of a tick. One mirror read per tick finds issues
// whose lead is done and that no worker has been requested for. Each hit is
// re-read and decided in an off-tick goroutine (the gate reads GitHub and main
// and writes labels), never doubled for one issue. The tick itself reads only
// the mirror and the local store.
func (t *tick) fanIn(ctx context.Context, env controller.Env) []error {
	l := t.l
	running, err := l.d.Store.RunningJobs(ctx)
	if err != nil {
		return []error{fmt.Errorf("triage gate: list running jobs: %w", err)}
	}
	busy := map[int]bool{}
	for _, j := range running {
		if j.Stage == stageTriage {
			busy[j.Issue] = true
		}
	}
	// A triage job still closing (links, labels, wake) also keeps the gate
	// waiting (#1318).
	closing, err := l.d.Store.OpenCloseouts(ctx)
	if err != nil {
		return []error{fmt.Errorf("triage gate: list open closeouts: %w", err)}
	}
	for _, j := range closing {
		if j.Stage == stageTriage {
			busy[j.Issue] = true
		}
	}
	// ard:pending is not excluded: with the lead's :done it is a stale
	// re-applied label that gateIssue removes.
	var states []string
	for _, w := range t.cfg.RolesOf(config.KindWorker) {
		states = append(states, labels.Request(labels.StageWorker, w.Name))
	}
	// Gated issues keep ard:triage:lead:done until they close, so the worker
	// request labels are excluded or they would fill the window and starve new ones.
	if !l.d.Mirror.Loaded() {
		return nil
	}
	hits := l.d.Mirror.Candidates(mirror.Filter{
		Has:     []string{labels.Done(labels.StageTriage, leadRole)},
		Without: append(states, labels.ExecutorFailed, labels.NeedsHuman, labels.Hold),
	})
	sort.SliceStable(hits, func(i, j int) bool { return hits[i].Number < hits[j].Number })
	for _, hit := range hits {
		n, isBusy := hit.Number, busy[hit.Number]
		l.goOnce(env, t.log, fmt.Sprintf("gate:%d", n), fmt.Sprintf("triage:gate:%d", n), func(gctx context.Context) {
			g := *t // own copy: gateReady sets started
			g.started, g.blockers = false, nil
			if err := g.gateIssue(gctx, n, isBusy); err != nil {
				g.log.Warn("triage.gate_failed", "issue", n, "error", err)
			}
			if g.started && l.d.Wake != nil {
				l.d.Wake(controller.WakeStart, "workers")
			}
		})
	}
	return nil
}

// gateIssue re-reads issue n live (the mirror may be stale) and acts on the
// gate's verdict.
func (t *tick) gateIssue(ctx context.Context, n int, busy bool) error {
	l := t.l
	is, err := l.d.Reader.GetIssue(ctx, n)
	if err != nil {
		if errors.Is(err, github.ErrNotFound) {
			l.d.Approvals.Remove(n)
			return nil
		}
		return fmt.Errorf("triage gate issue %d: re-read: %w", n, err)
	}
	if is.State != github.StateOpen || is.IsPR || hasLabel(is.Labels, labels.NeedsHuman) {
		l.d.Approvals.Remove(n)
		return nil
	}
	lead, leadList, jobID, ok, err := closeout.LeadWorkers(ctx, l.d.Store, n)
	if err != nil {
		return fmt.Errorf("triage gate: %w", err)
	}
	if !ok && hasLabel(is.Labels, labels.Done(labels.StageTriage, leadRole)) {
		t.log.Warn("triage.gate_no_record", "issue", n, "hint", "no closed lead close-out in local state")
	}
	var seq []string
	worker := ""
	if len(lead) > 0 {
		worker = lead[0]
		seq = t.cfg.WorkerSequence(lead, leadList, worker)
	}
	in := fanInInput{
		Labels: is.Labels, Triage: names(t.cfg.RolesOf(config.KindTriage)), Workers: names(t.cfg.RolesOf(config.KindWorker)),
		Busy: busy, Worker: worker, Sequence: seq,
	}
	// ard:pending with the lead's :done is a stale re-applied label (the
	// regate instructions cause it): the lead is never claimed again, so
	// nothing would clear it and the fan-in would skip forever. While other
	// triage roles are still to run, leave it: the claim path handles it.
	if hasLabel(is.Labels, labels.Pending) && hasLabel(is.Labels, labels.Done(labels.StageTriage, leadRole)) {
		in.Labels = withoutLabel(is.Labels, labels.Pending)
		if decideFanIn(in).Verdict != fWait {
			if t.dry {
				t.log.Info("triage.would_remove_label", "issue", n, "label", labels.Pending, "reason", "lead-done")
				in.Labels = is.Labels
			} else {
				if err := l.d.Effects.RemoveLabel(ctx, n, labels.Pending); err != nil {
					return fmt.Errorf("triage gate issue %d: remove %s: %w", n, labels.Pending, err)
				}
				t.log.Info("triage.gate_stale_pending", "issue", n, "reason", "lead-done")
				is.Labels = in.Labels
			}
		} else {
			in.Labels = is.Labels
		}
	}
	// Close-out applies the lead's requests before :done, in one AddLabels
	// call, so when :done is visible every request is visible too.
	res := decideFanIn(in)
	switch res.Verdict {
	case fSkip:
		if hasLabel(is.Labels, labels.Approved) {
			t.log.Info("triage.gate_skip", "issue", n, "reason", res.Reason)
		}
		return nil
	case fWait:
		if hasLabel(is.Labels, labels.Approved) {
			t.log.Info("triage.gate_wait", "issue", n, "reason", res.Reason, "role", res.Role)
		} else {
			t.log.Debug("triage.gate_wait", "issue", n, "reason", res.Reason, "role", res.Role)
		}
		return nil
	}
	if jobID == "" {
		jobID = "none"
	}
	if t.dry {
		if res.Verdict == fReady {
			if esc, err := t.gateEscalate(ctx, n); err != nil || esc {
				return err
			}
		}
		t.log.Info("triage.would_gate", "issue", n, "verdict", res.Verdict.String(), "reason", res.Reason, "worker", res.Worker)
		return nil
	}
	if res.Verdict == fReady && l.d.PlanText != nil {
		plan, ok, err := l.d.PlanText(ctx, n)
		if err != nil {
			return fmt.Errorf("triage gate issue %d: check plan: %w", n, err)
		}
		if !ok {
			return t.gateHuman(ctx, n, jobID, fanInResult{Verdict: fHuman, Reason: rNoPlan, Worker: res.Worker, Seq: res.Seq})
		}
		if _, terr := CheckPlanTests(plan); terr != nil {
			var te *TestsError
			line := 0
			if errors.As(terr, &te) {
				line = te.Line
			}
			return t.gateHuman(ctx, n, jobID, fanInResult{Verdict: fHuman, Reason: rBadTests, Worker: res.Worker, Line: line, Seq: res.Seq})
		}
	}
	if res.Verdict == fHuman {
		return t.gateHuman(ctx, n, jobID, res)
	}
	if esc, err := t.gateEscalate(ctx, n); err != nil || esc {
		return err
	}
	rounds, err := closeout.NetworkRoundCount(ctx, l.d.Store, n)
	if err != nil {
		return fmt.Errorf("triage gate issue %d: network rounds: %w", n, err)
	}
	if rounds > 0 {
		ok, err := t.gateInputs(ctx, n, jobID, res.Seq, rounds)
		if err != nil || !ok {
			return err
		}
	}
	return t.gateReady(ctx, is, jobID, res.Seq, rounds)
}

const needsHumanHead = "**ard · triage · needs a human**\n\n"

// gateHuman posts one comment, adds ard:needs-human, records the event.
func (t *tick) gateHuman(ctx context.Context, n int, jobID string, res fanInResult) error {
	options := "A maintainer can add `ard:worker:<role>` and remove `ard:needs-human` to start a worker, re-run triage, or close the issue if no change is needed."
	var marker, text string
	switch res.Reason {
	case rNoWorker:
		marker = fmt.Sprintf("<!-- %striage gate=no-worker job=%s -->", labels.Prefix, jobID)
		text = "Triage finished but the lead named no worker role, so ard will not start one. " + options
	case rNoPlan:
		marker = fmt.Sprintf("<!-- %striage gate=no-plan job=%s -->", labels.Prefix, jobID)
		text = fmt.Sprintf("Triage finished but `.ard/%d/plan.md` does not exist, so ard will not ask for approval or start a worker. "+
			"A maintainer can re-run triage (remove `%s` and `%s`, re-apply the intake label) or write the plan by hand.",
			n, labels.Done(labels.StageTriage, leadRole), labels.NeedsHuman)
	case rBadTests:
		marker = fmt.Sprintf("<!-- %striage gate=bad-tests job=%s -->", labels.Prefix, jobID)
		text = fmt.Sprintf("The `## Tests` section in `.ard/%d/plan.md` is invalid, incomplete or duplicated at line %d, so ard will not ask for approval or start a worker. "+
			"A maintainer can fix `plan.md` on `main` and remove `%s`. Otherwise: %s",
			n, res.Line, labels.NeedsHuman, options)
	case rWorkerGone:
		marker = fmt.Sprintf("<!-- %striage gate=worker-gone worker=%s -->", labels.Prefix, res.Worker)
		text = fmt.Sprintf("The lead chose the `%s` worker, but no such worker role exists now. %s", res.Worker, options)
	case rBadInputPath, rInputTooBig, rWorkerNoNet:
		marker = fmt.Sprintf("<!-- %striage gate=inputs-%s job=%s -->", labels.Prefix, res.Reason, jobID)
		text = map[string]string{
			rBadInputPath: "The engineer's `inputs:` list has a path or provider ard cannot accept, so it will not start a worker.",
			rInputTooBig:  "An input file on `main` is over the size cap, so ard will not start a worker.",
			rWorkerNoNet:  "The plan has an input the worker must fetch, but the chosen worker role has `network: false`, so ard will not start it.",
		}[res.Reason] + " " + options
		if res.Reason == rWorkerNoNet && len(res.Seq) > 1 {
			text = fmt.Sprintf("The plan has an input a worker must fetch, but the `%s` worker role has `network: false`, so ard will not start any of the chosen workers. %s", res.Role, options)
		}
	default: // rUnknownRole
		marker = fmt.Sprintf("<!-- %striage gate=unknown-role role=%s -->", labels.Prefix, res.Role)
		text = fmt.Sprintf("`ard:triage:%s` is requested but there is no `.ard/triage/%s/` role, so triage can never finish. A maintainer can remove the label and `%s`.",
			res.Role, res.Role, labels.NeedsHuman)
	}
	if err := t.postOnce(ctx, n, marker, needsHumanHead+text); err != nil {
		return err
	}
	if err := t.l.d.Effects.AddLabels(ctx, n, labels.NeedsHuman); err != nil {
		return fmt.Errorf("triage gate issue %d: add %s: %w", n, labels.NeedsHuman, err)
	}
	t.gateEvent(ctx, n, "human", res.Reason, res.Worker)
	t.log.Info("triage.gate", "issue", n, "verdict", "human", "reason", res.Reason)
	return nil
}

// gateReady runs the checks that need a read of the issue's history, then
// starts the worker.
func (t *tick) gateReady(ctx context.Context, is github.Issue, jobID string, seq []string, rounds int) error {
	l := t.l
	worker := seq[0]
	n := is.Number
	if !strings.EqualFold(is.Author, t.self) {
		stored, err := l.d.Store.Admission(ctx, n)
		if err != nil {
			if errors.Is(err, state.ErrNotFound) {
				t.log.Info("triage.not_admitted", "issue", n, "role", leadRole)
				return nil
			}
			return fmt.Errorf("triage gate issue %d: read admission: %w", n, err)
		}
		if hash := agentjob.BodyHash(is); stored.BodyHash != hash {
			return t.regateAfterTriage(ctx, is, hash, worker)
		}
	}
	// A network round always needs a fresh approval, whatever require_approval
	// says and even when the engineer removed every network need.
	if t.cfg.RequireApproval || rounds > 0 {
		ok, err := t.approved(ctx, is, jobID, seq, rounds)
		if err != nil || !ok {
			return err
		}
	}
	if wait, err := t.blockerGate(ctx, is); err != nil || wait {
		return err
	}
	if err := l.d.Effects.AddLabels(ctx, n, labels.Request(labels.StageWorker, worker)); err != nil {
		return fmt.Errorf("triage gate issue %d: add worker label: %w", n, err)
	}
	t.gateEvent(ctx, n, "start", rStart, worker)
	t.log.Info("triage.gate", "issue", n, "verdict", "start", "worker", worker)
	t.started = true
	return nil
}

// regateAfterTriage mirrors regate for an issue edited after triage finished.
// It does not offer re-admission: a lead with :done is never re-claimed.
func (t *tick) regateAfterTriage(ctx context.Context, is github.Issue, hash, worker string) error {
	n := is.Number
	if err := t.markRegated(ctx, is, hash); err != nil {
		return err
	}
	marker := fmt.Sprintf("<!-- %striage gate=regate body=%s -->", labels.Prefix, hash[:12])
	text := fmt.Sprintf("**ard · triage · paused**\n\nThe title or body of this issue changed after triage finished, so ard will not start a worker. "+
		"To re-plan, a maintainer removes `%s` and `%s` and re-applies `%s`. To keep the current plan, a maintainer adds `%s` and removes `%s`.",
		labels.Done(labels.StageTriage, leadRole), labels.NeedsHuman, intake.Label(t.cfg.Intake), labels.Request(labels.StageWorker, worker), labels.NeedsHuman)
	if err := t.postOnce(ctx, n, marker, text); err != nil {
		return err
	}
	if err := t.l.d.Effects.AddLabels(ctx, n, labels.NeedsHuman); err != nil {
		return fmt.Errorf("triage gate issue %d: add %s: %w", n, labels.NeedsHuman, err)
	}
	t.gateEvent(ctx, n, "regate", rBodyChanged, worker)
	return nil
}

// approved reports whether a valid approval is in place. Without ard:approved
// it posts the one-per-lead-job "ready for approval" comment and waits. The
// approval counts only when its latest labeled event is by a collaborator with
// triage permission or higher (not the App) and comes after the last triage
// :done. A stale approval is left in place and waited on; an approval from
// anyone else sends the issue to a human.
func (t *tick) approved(ctx context.Context, is github.Issue, jobID string, seq []string, rounds int) (bool, error) {
	l := t.l
	worker := seq[0]
	n := is.Number
	if !hasLabel(is.Labels, labels.Approved) {
		t.queueApproval(is, worker)
		return false, t.askApproval(ctx, n, jobID, seq, rounds)
	}
	tl, err := l.d.Reader.ListTimeline(ctx, n)
	if err != nil {
		return false, fmt.Errorf("triage gate issue %d: timeline: %w", n, err)
	}
	ev, found := approvalEvent(tl)
	doneAt, haveDone := lastTriageDone(tl)
	if !found || !haveDone {
		t.log.Info("triage.approval_unknown", "issue", n, "reason", "timeline has no matching event yet")
		return false, nil
	}
	for _, lb := range is.Labels {
		p, ok := labels.Parse(lb)
		if !ok || p.Kind != labels.KindRole || p.Stage != labels.StageTriage || p.State != labels.StateDone {
			continue
		}
		seen := false
		for _, e := range tl {
			seen = seen || (e.Event == "labeled" && strings.EqualFold(e.Label, lb))
		}
		if !seen {
			t.log.Info("triage.approval_unknown", "issue", n, "reason", "done label not in timeline yet")
			return false, nil
		}
	}
	refused := ev.Actor == "" || strings.EqualFold(ev.Actor, t.self)
	if !refused {
		p, err := l.d.Reader.GetPermission(ctx, ev.Actor)
		if err != nil {
			return false, fmt.Errorf("triage gate issue %d: permission of approver: %w", n, err)
		}
		if p == (github.Permission{}) {
			t.log.Info("triage.approval_unknown", "issue", n, "reason", "permission unknown")
			return false, nil
		}
		refused = !p.AtLeastTriage()
	}
	if refused {
		marker := fmt.Sprintf("<!-- %striage gate=approval-refused at=%d -->", labels.Prefix, ev.CreatedAt.Unix())
		text := fmt.Sprintf("**ard · triage · needs a human**\n\nThe most recent `%s` on this issue was not added by a maintainer, so ard will not start a worker. "+
			"A maintainer can re-apply `%s` and remove `%s`.", labels.Approved, labels.Approved, labels.NeedsHuman)
		if err := t.postOnce(ctx, n, marker, text); err != nil {
			return false, err
		}
		if err := l.d.Effects.AddLabels(ctx, n, labels.NeedsHuman); err != nil {
			return false, fmt.Errorf("triage gate issue %d: add %s: %w", n, labels.NeedsHuman, err)
		}
		t.gateEvent(ctx, n, "approval-refused", rApprovalBad, worker)
		return false, nil
	}
	if !ev.CreatedAt.After(doneAt) {
		t.log.Info("triage.approval_stale", "issue", n)
		t.queueApproval(is, worker)
		return false, t.askApproval(ctx, n, jobID, seq, rounds)
	}
	l.d.Approvals.Remove(n)
	return true, nil
}

// gateEvent records that the gate acted. Failure is logged, not returned, as
// tick.event does.
func (t *tick) gateEvent(ctx context.Context, issue int, verdict, reason, worker string) {
	data, _ := json.Marshal(map[string]string{"verdict": verdict, "reason": reason, "worker": worker})
	e := state.Event{Kind: state.EventGate, Issue: issue, Stage: stageTriage, Role: leadRole, Data: data}
	if err := t.l.d.Store.AppendEvent(ctx, e); err != nil {
		t.log.Warn("triage.event_failed", "issue", issue, "action", "gate", "error", err)
	}
}

// queueApproval lists the issue for the command center's approve key.
func (t *tick) queueApproval(is github.Issue, worker string) {
	t.l.d.Approvals.Add(QueueItem{Issue: is.Number, Title: is.Title, Role: worker,
		PlanURL: fmt.Sprintf("https://github.com/%s/blob/main/.ard/%d/plan.md", t.l.d.Repo, is.Number)})
}

// askApproval posts the one-per-lead-job "ready for approval" comment. It
// changes no label and records no event.
func (t *tick) askApproval(ctx context.Context, n int, jobID string, seq []string, rounds int) error {
	marker := fmt.Sprintf("<!-- %striage gate=approval job=%s -->", labels.Prefix, jobID)
	if rounds > 0 {
		marker = fmt.Sprintf("<!-- %striage gate=approval job=%s round=%d -->", labels.Prefix, jobID, rounds)
	}
	text := approvalText(n, seq)
	return t.postOnce(ctx, n, marker, text)
}

// approvalText is the "ready for approval" comment for the worker sequence.
func approvalText(n int, seq []string) string {
	start := fmt.Sprintf("the `%s` worker", seq[0])
	tail := "An approval given before triage finished does not count: remove and re-add the label."
	switch len(seq) {
	case 1:
	case 2:
		start = fmt.Sprintf("the `%s` worker, then the `%s` worker", seq[0], seq[1])
		tail = "One approval covers both. " + tail
	default:
		q := make([]string, len(seq))
		for i, w := range seq {
			q[i] = "`" + w + "`"
		}
		start = fmt.Sprintf("the %s and %s workers, in that order", strings.Join(q[:len(q)-1], ", "), q[len(q)-1])
		tail = "One approval covers all of them. " + tail
	}
	return fmt.Sprintf("**ard · triage · ready for approval**\n\nTriage is complete; the plan is in `.ard/%d/plan.md`. A maintainer adds `%s` to start %s. %s", n, labels.Approved, start, tail)
}
