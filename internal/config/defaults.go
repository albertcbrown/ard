package config

import (
	"fmt"
	"path"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/albertcbrown/ard/internal/gitref"
	"github.com/albertcbrown/ard/internal/repopath"
)

// Built-in defaults, applied before the global config and per-role
// overrides. Anything unset in .ard/config.yaml resolves to these values.
const (
	defaultMaxPods         = 3 // exported as DefaultMaxPods
	defaultExecutor        = "local"
	defaultAgent           = "claude"
	defaultRequireApproval = true
	defaultBudgetUSDPerDay = 50.0
	defaultMaxBudgetUSD    = 5.0
	defaultGlobalMaxOpen   = 30
	defaultIntakeMode      = IntakeLabel

	defaultQueueDepth  = 1                          // exported as DefaultQueueDepth
	defaultHeadTimeout = Duration(30 * time.Minute) // exported as DefaultHeadTimeout
	minHeadTimeout     = Duration(5 * time.Minute)

	defaultIntervalScanners  = Duration(4 * time.Hour)
	defaultIntervalTriage    = Duration(1 * time.Minute)
	defaultIntervalWorkers   = Duration(5 * time.Minute)
	defaultIntervalReviewers = Duration(5 * time.Minute)
	defaultIntervalMerger    = Duration(5 * time.Minute)
	defaultIntervalPRWatch   = Duration(5 * time.Minute)
	defaultIntervalApprovals = Duration(1 * time.Minute)
	defaultIntervalMirror    = Duration(30 * time.Second)

	defaultPRWatchPendingTimeout = Duration(2 * time.Hour)
	maxPRWatchPendingTimeout     = Duration(7 * 24 * time.Hour)

	defaultRoleTimeout = 30 * time.Minute

	defaultScannerMaxOpen   = 5
	defaultScannerGroupSize = 10

	defaultWorkerTests           = "make test"
	defaultWorkerMaxTestFixes    = 2
	defaultWorkerMaxReviewRounds = 3
	defaultWorkerDiffWarnLines   = 2000
	defaultWorkerDiffMaxLines    = 3000

	defaultGitleaksPath     = "gitleaks"
	defaultStaleInactiveFor = Duration(30 * 24 * time.Hour)
	defaultStaleSuppressFor = Duration(90 * 24 * time.Hour)

	defaultSidecarRef = "main"
)

// minLoopInterval is the fastest any configurable loop may poll; the
// Reaper alone runs every minute and is not configurable.
const minLoopInterval = Duration(time.Minute)

// minMirrorInterval is the floor of intervals.mirror, the issue mirror's poll.
const minMirrorInterval = Duration(5 * time.Second)

// newResolved returns a Resolved holding only the built-in defaults.
func newResolved(repoRoot string) *Resolved {
	return &Resolved{
		Repo:            repoRoot,
		MaxPods:         defaultMaxPods,
		Executor:        defaultExecutor,
		Agent:           defaultAgent,
		RequireApproval: defaultRequireApproval,
		Approval: ApprovalPolicy{Mode: ApprovalManual, Auto: AutoApproval{
			MaxSize: "M", MaxRisk: "medium", HoldAreas: []string{"security", "privacy"}}},
		BudgetUSDPerDay: defaultBudgetUSDPerDay,
		MaxBudgetUSD:    defaultMaxBudgetUSD,
		GlobalMaxOpen:   defaultGlobalMaxOpen,
		Merge:           Merge{QueueDepth: defaultQueueDepth, HeadTimeout: defaultHeadTimeout, Update: MergeUpdateOnConflict},
		Intervals: Intervals{
			Scanners:  defaultIntervalScanners,
			Triage:    defaultIntervalTriage,
			Workers:   defaultIntervalWorkers,
			Reviewers: defaultIntervalReviewers,
			Merger:    defaultIntervalMerger,
			PRWatch:   defaultIntervalPRWatch,
			Approvals: defaultIntervalApprovals,
			Mirror:    defaultIntervalMirror,
		},
		PRWatch: PRWatch{PendingTimeout: defaultPRWatchPendingTimeout},
		Intake:  Intake{Mode: defaultIntakeMode},
		Stale: Stale{
			InactiveFor: defaultStaleInactiveFor,
			SuppressFor: defaultStaleSuppressFor,
		},
		Redact:   Redact{Gitleaks: Gitleaks{Path: defaultGitleaksPath}},
		Sidecars: map[string]Sidecar{},
	}
}

// applyGlobals merges the raw global config into res, collecting errors.
// Called once per load, after parseConfigFile and before roles are built.
func applyGlobals(res *Resolved, raw rawConfig, cfgPath string) Errors {
	var errs Errors

	if raw.maxPods != nil {
		res.MaxPods = *raw.maxPods
	}
	if res.MaxPods < 1 {
		errs = append(errs, &Error{File: cfgPath, Key: "max_pods", Msg: fmt.Sprintf("must be at least 1, got %d", res.MaxPods)})
	}

	if raw.executor != nil {
		res.Executor = *raw.executor
	}
	if res.Executor != "local" && res.Executor != "k8s" {
		errs = append(errs, &Error{File: cfgPath, Key: "executor", Msg: fmt.Sprintf("must be %q or %q, got %q", "local", "k8s", res.Executor)})
	}

	if raw.agent != nil {
		res.Agent = *raw.agent
	}
	if strings.TrimSpace(res.Agent) == "" {
		errs = append(errs, &Error{File: cfgPath, Key: "agent", Msg: "must not be empty"})
	}

	errs = append(errs, resolveApproval(res, raw, cfgPath)...)
	if raw.paused != nil {
		res.Paused = *raw.paused
	}

	if raw.budgetUSDPerDay != nil {
		res.BudgetUSDPerDay = *raw.budgetUSDPerDay
	}
	if res.BudgetUSDPerDay <= 0 {
		errs = append(errs, &Error{File: cfgPath, Key: "budget_usd_per_day", Msg: fmt.Sprintf("must be greater than 0 (unlimited budgets are not allowed), got %g", res.BudgetUSDPerDay)})
	}

	if raw.tokensPerDay != nil {
		if *raw.tokensPerDay <= 0 {
			errs = append(errs, &Error{File: cfgPath, Key: "tokens_per_day", Msg: fmt.Sprintf("must be greater than 0, got %d", int64(*raw.tokensPerDay))})
		} else {
			res.TokensPerDay = int64(*raw.tokensPerDay)
		}
	}

	if raw.maxBudgetUSD != nil {
		res.MaxBudgetUSD = *raw.maxBudgetUSD
	}
	if res.MaxBudgetUSD <= 0 {
		errs = append(errs, &Error{File: cfgPath, Key: "max_budget_usd", Msg: fmt.Sprintf("must be greater than 0, got %g", res.MaxBudgetUSD)})
	}

	if raw.globalMaxOpen != nil {
		res.GlobalMaxOpen = *raw.globalMaxOpen
	}
	if res.GlobalMaxOpen < 1 {
		errs = append(errs, &Error{File: cfgPath, Key: "global_max_open", Msg: fmt.Sprintf("must be at least 1, got %d", res.GlobalMaxOpen)})
	}

	res.Intervals.Scanners = intervalOr(raw.intervals.scanners, res.Intervals.Scanners)
	res.Intervals.Triage = intervalOr(raw.intervals.triage, res.Intervals.Triage)
	res.Intervals.Workers = intervalOr(raw.intervals.workers, res.Intervals.Workers)
	res.Intervals.Reviewers = intervalOr(raw.intervals.reviewers, res.Intervals.Reviewers)
	res.Intervals.Merger = intervalOr(raw.intervals.merger, res.Intervals.Merger)
	res.Intervals.PRWatch = intervalOr(raw.intervals.prwatch, res.Intervals.PRWatch)
	res.Intervals.Approvals = intervalOr(raw.intervals.approvals, res.Intervals.Approvals)
	res.Intervals.Mirror = intervalOr(raw.intervals.mirror, res.Intervals.Mirror)
	if res.Intervals.Mirror < minMirrorInterval {
		errs = append(errs, &Error{File: cfgPath, Key: "intervals.mirror", Msg: fmt.Sprintf("must be at least 5s, got %s", res.Intervals.Mirror)})
	}
	// intervals.issues is deprecated: accepted and ignored (the mirror replaced the issues loop).
	res.IssuesIntervalDeprecated = raw.intervals.issues != nil
	for _, iv := range []struct {
		key string
		d   Duration
	}{
		{"intervals.scanners", res.Intervals.Scanners},
		{"intervals.triage", res.Intervals.Triage},
		{"intervals.workers", res.Intervals.Workers},
		{"intervals.reviewers", res.Intervals.Reviewers},
		{"intervals.merger", res.Intervals.Merger},
		{"intervals.prwatch", res.Intervals.PRWatch},
		{"intervals.approvals", res.Intervals.Approvals},
	} {
		if iv.d < minLoopInterval {
			errs = append(errs, &Error{File: cfgPath, Key: iv.key, Msg: fmt.Sprintf("must be at least 1m (the Reaper alone runs every minute), got %s", iv.d)})
		}
	}

	if raw.displayTimezone != nil {
		tz := strings.TrimSpace(*raw.displayTimezone)
		if tz != "" {
			if _, err := time.LoadLocation(tz); err != nil {
				errs = append(errs, &Error{File: cfgPath, Key: "display.timezone", Msg: fmt.Sprintf("unknown time zone %q (want an IANA name such as Europe/Berlin or UTC)", tz)})
			}
		}
		res.Display.Timezone = tz
	}

	if raw.prWatchPendingTimeout != nil {
		res.PRWatch.PendingTimeout = *raw.prWatchPendingTimeout
	}
	if pt := res.PRWatch.PendingTimeout; pt < res.Intervals.PRWatch || pt > maxPRWatchPendingTimeout {
		errs = append(errs, &Error{File: cfgPath, Key: "pr_watch.pending_timeout", Msg: fmt.Sprintf("must be at least intervals.prwatch (%s) and at most 7d, got %s", res.Intervals.PRWatch, pt)})
	}

	errs = append(errs, applyLimits(res, raw.limits, cfgPath)...)
	errs = append(errs, applyIntake(res, raw.intake, cfgPath)...)

	if raw.haveMerge {
		for i, p := range raw.protectedPaths {
			norm, err := normaliseProtectedPath(p)
			if err != nil {
				errs = append(errs, &Error{File: cfgPath, Key: fmt.Sprintf("merge.protected_paths[%d]", i), Msg: err.Error()})
				continue
			}
			res.ProtectedPaths = append(res.ProtectedPaths, norm)
		}
	}
	depthKey := "merge.queue_depth"
	switch {
	case raw.queueDepth != nil:
		res.Merge.QueueDepth = *raw.queueDepth
	case raw.maxUpdatesPerTick != nil:
		res.Merge.QueueDepth = *raw.maxUpdatesPerTick
		res.Merge.DeprecatedQueueKey = true
		depthKey = "merge.max_updates_per_tick"
	}
	if res.Merge.QueueDepth < 1 {
		errs = append(errs, &Error{File: cfgPath, Key: depthKey, Msg: fmt.Sprintf("must be at least 1, got %d", res.Merge.QueueDepth)})
	}
	if raw.headTimeout != nil {
		res.Merge.HeadTimeout = *raw.headTimeout
	}
	if res.Merge.HeadTimeout < minHeadTimeout {
		errs = append(errs, &Error{File: cfgPath, Key: "merge.head_timeout", Msg: fmt.Sprintf("must be at least 5m, got %s", res.Merge.HeadTimeout)})
	}
	if raw.mergeUpdate != nil {
		switch *raw.mergeUpdate {
		case MergeUpdateOnConflict, MergeUpdateAlways:
			res.Merge.Update = *raw.mergeUpdate
		default:
			errs = append(errs, &Error{File: cfgPath, Key: "merge.update", Msg: fmt.Sprintf("must be %s or %s, got %q", MergeUpdateOnConflict, MergeUpdateAlways, *raw.mergeUpdate)})
		}
	}

	if raw.stale.inactiveFor != nil {
		res.Stale.InactiveFor = *raw.stale.inactiveFor
	}
	if raw.stale.suppressFor != nil {
		res.Stale.SuppressFor = *raw.stale.suppressFor
	}

	if raw.gitleaksEnabled != nil {
		res.Redact.Gitleaks.Enabled = *raw.gitleaksEnabled
	}
	if raw.gitleaksBlockAutoclose != nil {
		res.Redact.Gitleaks.BlockAutocloseWhenMissing = *raw.gitleaksBlockAutoclose
	}
	if raw.gitleaksPath != nil {
		if strings.TrimSpace(*raw.gitleaksPath) == "" {
			errs = append(errs, &Error{File: cfgPath, Key: "redact.gitleaks.path", Msg: "must not be empty"})
		} else {
			res.Redact.Gitleaks.Path = *raw.gitleaksPath
		}
	}

	for name, sc := range raw.sidecars {
		key := "sidecars." + name
		if name == "" || strings.ContainsAny(name, "/ \t") {
			errs = append(errs, &Error{File: cfgPath, Key: key, Msg: "sidecar name must be a simple key"})
		}
		entry := Sidecar{Ref: defaultSidecarRef}
		if sc.repo != nil {
			entry.Repo = *sc.repo
		}
		if sc.ref != nil {
			entry.Ref = *sc.ref
		}
		if _, _, err := repopath.Parts(entry.Repo); err != nil {
			errs = append(errs, &Error{File: cfgPath, Key: key + ".repo", Msg: fmt.Sprintf("must be %q, got %q", "owner/name", entry.Repo)})
		}
		if err := gitref.Check(entry.Ref); err != nil {
			errs = append(errs, &Error{File: cfgPath, Key: key + ".ref", Msg: fmt.Sprintf("invalid ref %q: %v", entry.Ref, err)})
		}
		res.Sidecars[name] = entry
	}

	if rr := raw.rolesRepo; rr != nil {
		entry := Sidecar{} // empty Ref follows the shared repo's default branch
		if rr.repo != nil {
			entry.Repo = *rr.repo
		}
		if rr.ref != nil {
			entry.Ref = *rr.ref
		}
		if _, _, err := repopath.Parts(entry.Repo); err != nil {
			errs = append(errs, &Error{File: cfgPath, Key: "roles_repo.repo", Msg: fmt.Sprintf("must be %q, got %q", "owner/name", entry.Repo)})
		}
		if err := gitref.Check(entry.Ref); entry.Ref != "" && err != nil {
			errs = append(errs, &Error{File: cfgPath, Key: "roles_repo.ref", Msg: fmt.Sprintf("invalid ref %q: %v", entry.Ref, err)})
		}
		res.RolesRepo = &entry
		if res.Executor == "k8s" {
			errs = append(errs, &Error{File: cfgPath, Key: "roles_repo", Msg: "not supported with executor k8s yet"})
		}
	}

	return errs
}

// MaxLabelRunes is GitHub's label name limit, in characters.
const MaxLabelRunes = 50

// LabelRunes counts s the way GitHub limits label names: in characters.
func LabelRunes(s string) int { return utf8.RuneCountInString(s) }

// applyIntake merges and validates the intake setting. The prefix check uses
// the bare "ard:" prefix (invariant 4); the default label itself is spelled
// by package labels, so an unset Label stays "".
func applyIntake(res *Resolved, raw rawIntake, cfgPath string) Errors {
	var errs Errors
	if raw.mode != nil {
		res.Intake.Mode = IntakeMode(*raw.mode)
	}
	if m := res.Intake.Mode; m != IntakeAll && m != IntakeLabel {
		errs = append(errs, &Error{File: cfgPath, Key: "intake.mode", Msg: fmt.Sprintf("must be %q or %q, got %q", IntakeAll, IntakeLabel, string(m))})
	}
	if raw.label == nil {
		return errs
	}
	label := *raw.label
	res.Intake.Label = label
	bad := func(msg string) {
		errs = append(errs, &Error{File: cfgPath, Key: "intake.label", Msg: msg})
	}
	switch {
	case res.Intake.Mode == IntakeAll:
		bad("only valid when intake.mode is label")
	case label == "" || strings.TrimSpace(label) != label:
		bad("must not be empty or have leading or trailing whitespace")
	case !strings.HasPrefix(label, "ard:") || label == "ard:":
		bad(fmt.Sprintf("must start with %q and name a label, got %q", "ard:", label))
	case LabelRunes(label) > MaxLabelRunes:
		bad(fmt.Sprintf("must be at most %d characters (GitHub's limit)", MaxLabelRunes))
	case strings.Contains(label, ","):
		bad("must not contain a comma")
	}
	return errs
}

func intervalOr(set *Duration, def Duration) Duration {
	if set == nil {
		return def
	}
	return *set
}

// normaliseRelPath validates a repo-relative path (protected path, When
// path): no leading slash, no escaping "..", no empty or dot-only entries.
func normaliseRelPath(p string) (string, error) {
	if p == "" {
		return "", fmt.Errorf("path must not be empty")
	}
	if strings.HasPrefix(p, "/") {
		return "", fmt.Errorf("path %q must be relative to the repo, not start with /", p)
	}
	clean := path.Clean(p)
	if clean == ".." || strings.HasPrefix(clean, "../") {
		return "", fmt.Errorf("path %q escapes the repo", p)
	}
	return clean, nil
}

// DefaultMaxPods is the job slot count when no config has loaded yet.
const DefaultMaxPods = defaultMaxPods

// DefaultQueueDepth is merge.queue_depth when unset.
const DefaultQueueDepth = defaultQueueDepth

// DefaultHeadTimeout is merge.head_timeout when unset.
const DefaultHeadTimeout = defaultHeadTimeout

// resolveApproval merges require_approval (the alias) and approval.* into
// res.Approval and the derived res.RequireApproval.
func resolveApproval(res *Resolved, raw rawConfig, cfgPath string) Errors {
	var errs Errors
	ra := raw.approval
	pol := &res.Approval
	switch {
	case raw.requireApproval != nil && ra.mode != nil:
		errs = append(errs, &Error{File: cfgPath, Key: "approval.mode", Msg: "conflicts with require_approval; set only one of require_approval and approval.mode"})
	case raw.requireApproval != nil:
		pol.Mode = ApprovalOff
		if *raw.requireApproval {
			pol.Mode = ApprovalManual
		}
	case ra.mode != nil:
		pol.Mode = *ra.mode
	}
	if pol.Mode != ApprovalManual && pol.Mode != ApprovalAuto && pol.Mode != ApprovalOff {
		errs = append(errs, &Error{File: cfgPath, Key: "approval.mode", Msg: fmt.Sprintf("must be manual, auto or off, got %q", pol.Mode)})
		pol.Mode = ApprovalManual
	}
	if ra.haveAuto && pol.Mode != ApprovalAuto {
		errs = append(errs, &Error{File: cfgPath, Key: "approval.auto", Msg: "only valid when approval.mode is auto"})
	}
	if ra.maxSize != nil {
		if SizeRank(*ra.maxSize) < 1 || SizeRank(*ra.maxSize) > 3 {
			errs = append(errs, &Error{File: cfgPath, Key: "approval.auto.max_size", Msg: fmt.Sprintf("must be S, M or L, got %q", *ra.maxSize)})
		} else {
			pol.Auto.MaxSize = strings.ToUpper(strings.TrimSpace(*ra.maxSize))
		}
	}
	if ra.maxRisk != nil {
		if RiskRank(*ra.maxRisk) == 0 {
			errs = append(errs, &Error{File: cfgPath, Key: "approval.auto.max_risk", Msg: fmt.Sprintf("must be low, medium or high, got %q", *ra.maxRisk)})
		} else {
			pol.Auto.MaxRisk = strings.ToLower(strings.TrimSpace(*ra.maxRisk))
		}
	}
	if ra.haveAreas {
		pol.Auto.HoldAreas = nil
		for _, a := range ra.holdAreas {
			if a = strings.ToLower(strings.TrimSpace(a)); a != "" {
				pol.Auto.HoldAreas = append(pol.Auto.HoldAreas, a)
			}
		}
	}
	res.RequireApproval = pol.Mode != ApprovalOff
	return errs
}
