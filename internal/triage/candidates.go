package triage

import (
	"context"
	"errors"
	"fmt"
	"sort"
	"strings"
	"time"

	"github.com/albertcbrown/ard/internal/config"
	"github.com/albertcbrown/ard/internal/controller"
	"github.com/albertcbrown/ard/internal/github"
	"github.com/albertcbrown/ard/internal/intake"
	"github.com/albertcbrown/ard/internal/labels"
	"github.com/albertcbrown/ard/internal/mirror"
	"github.com/albertcbrown/ard/internal/state"
)

// candidate is an issue a role may claim: the mirror's copy of the issue, and
// the admission record the claim must write (nil when none changes). The
// claimed job replaces the issue with a live re-read and sets rec (see admit).
type candidate struct {
	role   config.Role
	issue  github.Issue
	rec    *state.Admission
	reason intake.Reason
	// priority is labels.Priority of the issue's labels (0 = ard:p0).
	priority int
	// needsGate is true when the job must run the timeline and permission gate
	// on the live issue before any agent work (every human-authored issue).
	needsGate bool
}

// candidates finds, per triage role (the lead first), the issues that request
// it, from the mirror only: it makes no Reader call. The live re-read and the
// admission gate run later, in the claimed job (admit). At most one candidate per issue is returned, and none
// for an issue that already has a running triage job.
func (t *tick) candidates(ctx context.Context) ([]candidate, []error) {
	l := t.l
	running, err := l.d.Store.RunningJobs(ctx)
	if err != nil {
		return nil, []error{fmt.Errorf("triage: list running jobs: %w", err)}
	}
	busy := map[int]bool{}
	for _, j := range running {
		// A running worker job is busy too: a re-run of triage would rewrite
		// plan.md under it.
		if j.Stage == stageTriage || j.Stage == "worker" {
			busy[j.Issue] = true
		}
	}
	if !l.d.Mirror.Loaded() {
		return nil, nil
	}
	roles := t.cfg.RolesOf(config.KindTriage)
	sort.SliceStable(roles, func(i, j int) bool {
		return roles[i].Name == leadRole && roles[j].Name != leadRole
	})
	var out []candidate
	var errs []error
	for _, role := range roles {
		hits := l.d.Mirror.Candidates(mirror.Filter{
			Has:     []string{labels.Request(labels.StageTriage, role.Name)},
			Without: []string{labels.Running(labels.StageTriage, role.Name), labels.Done(labels.StageTriage, role.Name), labels.ExecutorFailed, labels.NeedsHuman, labels.Hold, labels.Waiting},
		})
		for _, hit := range hits {
			if busy[hit.Number] {
				continue
			}
			c, ok, err := t.considerMirror(ctx, role, hit)
			if err != nil {
				errs = append(errs, err)
				continue
			}
			if ok {
				busy[c.issue.Number] = true
				out = append(out, c)
			}
		}
	}
	return out, errs
}

// considerMirror decides from the mirror's copy of hit, with no GitHub read
// (the only read is the local admission store). The claimed job re-checks the
// same conditions on the live issue.
func (t *tick) considerMirror(ctx context.Context, role config.Role, hit mirror.Item) (candidate, bool, error) {
	l := t.l
	is := hit.Issue()
	n := is.Number
	if is.State != github.StateOpen || is.IsPR || !hasLabel(is.Labels, labels.Request(labels.StageTriage, role.Name)) ||
		hasAny(is.Labels, excluded(role.Name)) {
		return candidate{}, false, nil
	}
	if dep, held := heldBy(role, is.Labels); held {
		// Not a candidate, so it does not mark the issue busy: the prerequisite
		// may still claim it this tick. Held before intake, so it costs no reads.
		t.log.Info("triage.held", "issue", n, "role", role.Name, "waiting_for", dep)
		l.out.Skip(n, controller.SkipHeld)
		return candidate{}, false, nil
	}
	c := candidate{role: role, issue: is, priority: labels.Priority(is.Labels)}
	if strings.EqualFold(is.Author, t.self) { // scanner issues: the App rewrites its own bodies
		c.reason = intake.ReasonAppAuthored
		return c, true, nil
	}
	if role.Name != leadRole {
		if _, err := l.d.Store.Admission(ctx, n); errors.Is(err, state.ErrNotFound) {
			t.log.Info("triage.not_admitted", "issue", n, "role", role.Name)
			l.out.Skip(n, controller.SkipNotAdmitted)
			return candidate{}, false, nil
		} else if err != nil {
			return candidate{}, false, fmt.Errorf("triage issue %d: read admission: %w", n, err)
		}
	}
	// The gate runs in the job on the live issue, whatever the mirror's body
	// hash says: the body may have been edited since the mirror read it.
	c.needsGate = true
	return c, true, nil
}

// later returns the later of two times. In all mode an admission has no
// labeled event, so its LabeledAt is the issue's updated_at: any label event
// before the admission is at or before it.
func later(a, b time.Time) time.Time {
	if b.After(a) {
		return b
	}
	return a
}
