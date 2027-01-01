package servecmd

import (
	"slices"

	"github.com/albertcbrown/ard/internal/controller"
	"github.com/albertcbrown/ard/internal/github"
	"github.com/albertcbrown/ard/internal/labels"
	"github.com/albertcbrown/ard/internal/mirror"
)

// dispatcher turns the mirror's change events into loop wakes. The wake goes
// through the controller's debounced WakeLoops, and the woken loop's own gate
// still does the real check (who approved, whether triage finished), so a
// spare wake is harmless. It reads only the mirror.
type dispatcher struct {
	m    *mirror.Mirror
	wake func(reason string, names ...string)
}

// Handle is a mirror.Subscribe callback. It must not block.
func (d *dispatcher) Handle(ev mirror.Event) {
	if d.wake == nil {
		return
	}
	switch ev.Kind {
	case mirror.KindLabels, mirror.KindNew:
		d.labels(ev)
	case mirror.KindPR:
		d.pr(ev)
	case mirror.KindState:
		if ev.State == string(github.StateClosed) && d.hasWaitingDependent(ev.Number) {
			d.wake(controller.WakeUnblockedDeps, controller.ApprovalsName)
		}
	case mirror.KindBlocker:
		if it, ok := d.m.Get(ev.Number); ok && it.State == string(github.StateOpen) && slices.Contains(it.Labels, labels.Waiting) {
			d.wake(controller.WakeUnblockedDeps, controller.ApprovalsName)
		}
	}
}

// pr wakes the merger when a ready (not draft) PR's checks turned green, or
// when a draft PR became ready or its reviews changed while its checks are green.
func (d *dispatcher) pr(ev mirror.Event) {
	it, ok := d.m.Get(ev.Number)
	if !ok || it.State != string(github.StateOpen) || it.Draft || it.Checks.State != "green" || it.Checks.Head != it.HeadSHA {
		return
	}
	d.wake(controller.WakeChecksGreen, "merger")
}

func (d *dispatcher) labels(ev mirror.Event) {
	it, ok := d.m.Get(ev.Number)
	if !ok || it.State != string(github.StateOpen) {
		return
	}
	if slices.Contains(ev.Added, labels.Approved) && !ev.IsPR && !hasWorkerLabel(it.Labels) {
		d.wake(controller.WakeApproval, "triage")
	}
	if slices.Contains(ev.Removed, labels.NeedsHuman) || slices.Contains(ev.Removed, labels.ExecutorFailed) {
		d.wake(controller.WakeUnblocked, controller.Owners(github.Issue{Number: it.Number, IsPR: it.IsPR, Labels: it.Labels})...)
	}
	for _, l := range ev.Added {
		if p, ok := labels.Parse(l); ok && p.Kind == labels.KindRole && p.Stage == labels.StageReview && p.State == labels.StateDone {
			d.wake(controller.WakeReviewDone, "merger")
			break
		}
	}
}

// hasWaitingDependent reports whether an open ard:waiting issue is blocked by n.
func (d *dispatcher) hasWaitingDependent(n int) bool {
	for _, it := range d.m.Open() {
		if it.IsPR || !slices.Contains(it.Labels, labels.Waiting) {
			continue
		}
		for _, e := range it.BlockedBy {
			if e.Repo == "" && e.Number == n {
				return true
			}
		}
	}
	return false
}

func hasWorkerLabel(ls []string) bool {
	for _, l := range ls {
		if p, ok := labels.Parse(l); ok && p.Kind == labels.KindRole && p.Stage == labels.StageWorker {
			return true
		}
	}
	return false
}

// waitingFromMirror lists the open ard:waiting issues with the state of each
// blocker. An in-repo blocker is read from its own mirror item, so a close
// seen after the edge was stored still counts; otherwise the stored edge
// state is used, and an unknown state counts as open. No GitHub call is made.
func waitingFromMirror(m *mirror.Mirror) func() []controller.WaitingItem {
	return func() []controller.WaitingItem {
		if !m.Loaded() {
			return nil
		}
		var out []controller.WaitingItem
		for _, it := range m.Open() {
			if it.IsPR || !slices.Contains(it.Labels, labels.Waiting) {
				continue
			}
			if len(it.BlockedBy) == 0 {
				// No edges stored: never read, or the read failed. Unknown,
				// not "all closed", so the issue is not released.
				continue
			}
			wi := controller.WaitingItem{Number: it.Number, Labels: it.Labels}
			for _, e := range it.BlockedBy {
				state, reason := e.State, e.Reason
				if e.Repo == "" {
					if b, ok := m.Get(e.Number); ok {
						state, reason = b.State, b.StateReason
					}
				}
				wi.Blockers = append(wi.Blockers, controller.BlockerState{
					Number: e.Number, Closed: state == string(github.StateClosed), Reason: github.StateReason(reason)})
			}
			out = append(out, wi)
		}
		return out
	}
}
