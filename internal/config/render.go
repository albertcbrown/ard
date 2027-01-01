package config

import (
	"io"
	"slices"

	"gopkg.in/yaml.v3"
)

// WriteYAML renders the resolved configuration to w in the same schema
// .ard/config.yaml uses, so `ard config check` shows exactly what the
// controller will see. Durations render in the compact unit form.
func (r *Resolved) WriteYAML(w io.Writer) error {
	enc := yaml.NewEncoder(w)
	enc.SetIndent(2)
	if err := enc.Encode(r.render()); err != nil {
		return err
	}
	return enc.Close()
}

type resolvedYAML struct {
	Repo            string                 `yaml:"repo"`
	SHA             string                 `yaml:"sha,omitempty"`
	MaxPods         int                    `yaml:"max_pods"`
	Executor        string                 `yaml:"executor"`
	Agent           string                 `yaml:"agent"`
	RequireApproval bool                   `yaml:"require_approval"`
	BudgetUSDPerDay float64                `yaml:"budget_usd_per_day"`
	TokensPerDay    int64                  `yaml:"tokens_per_day,omitempty"`
	MaxBudgetUSD    float64                `yaml:"max_budget_usd"`
	GlobalMaxOpen   int                    `yaml:"global_max_open"`
	Paused          bool                   `yaml:"paused"`
	Intervals       intervalsYAML          `yaml:"intervals"`
	Limits          limitsYAML             `yaml:"limits"`
	Intake          intakeYAML             `yaml:"intake"`
	ProtectedPaths  []string               `yaml:"protected_paths,omitempty"`
	QueueDepth      int                    `yaml:"queue_depth"`
	HeadTimeout     Duration               `yaml:"head_timeout"`
	MergeUpdate     string                 `yaml:"merge_update"`
	Triage          triageYAML             `yaml:"triage,omitempty"`
	Stale           staleYAML              `yaml:"stale"`
	PRWatch         prWatchYAML            `yaml:"pr_watch"`
	Display         displayYAML            `yaml:"display"`
	UI              uiYAML                 `yaml:"ui"`
	Operator        operatorYAML           `yaml:"operator"`
	Workers         workersYAML            `yaml:"workers,omitempty"`
	Redact          redactYAML             `yaml:"redact"`
	Sidecars        map[string]sidecarYAML `yaml:"sidecars,omitempty"`
	RolesRepo       *sidecarYAML           `yaml:"roles_repo,omitempty"`
	Roles           []roleYAML             `yaml:"roles,omitempty"`
	Persona         *personaYAML           `yaml:"operator_persona,omitempty"`
}

type personaYAML struct {
	Dir             string   `yaml:"dir"`
	Prompt          string   `yaml:"prompt"`
	Rules           string   `yaml:"rules,omitempty"`
	Extra           []string `yaml:"extra,omitempty"`
	Model           string   `yaml:"model,omitempty"`
	Timeout         Duration `yaml:"timeout,omitempty"`
	MaxBudgetUSD    float64  `yaml:"max_budget_usd,omitempty"`
	BudgetUSDPerDay float64  `yaml:"budget_usd_per_day,omitempty"`
}

type intervalsYAML struct {
	Scanners  Duration `yaml:"scanners"`
	Triage    Duration `yaml:"triage"`
	Workers   Duration `yaml:"workers"`
	Reviewers Duration `yaml:"reviewers"`
	Merger    Duration `yaml:"merger"`
	PRWatch   Duration `yaml:"prwatch"`
	Approvals Duration `yaml:"approvals"`
	Mirror    Duration `yaml:"mirror"`
}

type limitsYAML struct {
	StopWorkersPct            int   `yaml:"stop_workers_pct"`
	StopAllPct                int   `yaml:"stop_all_pct"`
	WeeklyStopWorkersPctByDay []int `yaml:"weekly_stop_workers_pct_by_day"`
	WeeklyStopAllPct          int   `yaml:"weekly_stop_all_pct"`
}

type intakeYAML struct {
	Mode  IntakeMode `yaml:"mode"`
	Label string     `yaml:"label,omitempty"`
}

type staleYAML struct {
	InactiveFor Duration `yaml:"inactive_for"`
	SuppressFor Duration `yaml:"suppress_for"`
}

type displayYAML struct {
	Timezone string `yaml:"timezone"`
}

type workersYAML struct {
	Order []string `yaml:"order,omitempty"`
}

type operatorYAML struct {
	Wake []string `yaml:"wake"`
}

type uiYAML struct {
	Operator string `yaml:"operator"`
}

type prWatchYAML struct {
	PendingTimeout Duration `yaml:"pending_timeout"`
}

type redactYAML struct {
	Gitleaks gitleaksYAML `yaml:"gitleaks"`
}

type gitleaksYAML struct {
	Enabled bool   `yaml:"enabled"`
	Path    string `yaml:"path"`

	BlockAutocloseWhenMissing bool `yaml:"block_autoclose_when_missing"`
}

// sidecarYAML's fields must stay identical to Sidecar in types.go, because
// render converts between them.
type sidecarYAML struct {
	Repo string `yaml:"repo"`
	Ref  string `yaml:"ref"`
}

type roleYAML struct {
	Name       string   `yaml:"name"`
	Kind       Kind     `yaml:"kind"`
	Dir        string   `yaml:"dir"`
	Prompt     string   `yaml:"prompt,omitempty"`
	Scan       string   `yaml:"scan,omitempty"`
	Aid        string   `yaml:"aid,omitempty"`
	Dockerfile string   `yaml:"dockerfile,omitempty"`
	Extra      []string `yaml:"extra,omitempty"`

	Agent   string   `yaml:"agent"`
	Model   string   `yaml:"model,omitempty"`
	Timeout Duration `yaml:"timeout"`
	Sidecar string   `yaml:"sidecar,omitempty"`
	// Network is the bool true, or the string "false (advisory)" or
	// "false (advisory, host)".
	Network any `yaml:"network"`

	Every     Duration  `yaml:"every,omitempty"`
	MaxOpen   int       `yaml:"max_open,omitempty"`
	GroupSize int       `yaml:"group_size,omitempty"`
	Autoclose bool      `yaml:"autoclose,omitempty"`
	Route     string    `yaml:"route,omitempty"`
	Exclude   *[]string `yaml:"exclude,omitempty"`

	After       []string `yaml:"after,omitempty"`
	PlanSection string   `yaml:"plan_section,omitempty"`

	Tests           string         `yaml:"tests,omitempty"`
	MaxTestFixes    int            `yaml:"max_test_fixes,omitempty"`
	MaxReviewRounds int            `yaml:"max_review_rounds,omitempty"`
	Reviewers       []string       `yaml:"reviewers,omitempty"`
	DiffWarnLines   int            `yaml:"diff_warn_lines,omitempty"`
	DiffMaxLines    int            `yaml:"diff_max_lines,omitempty"`
	SizeBudget      map[string]int `yaml:"size_budget,omitempty"`

	When *whenYAML `yaml:"when,omitempty"`

	MaxBudgetUSD    float64 `yaml:"max_budget_usd,omitempty"`
	BudgetUSDPerDay float64 `yaml:"budget_usd_per_day,omitempty"`
	TokensPerDay    int64   `yaml:"tokens_per_day,omitempty"`
}

type triageYAML struct {
	NeedsHuman needsHumanYAML `yaml:"needs_human"`
}

type needsHumanYAML struct {
	MinSize string   `yaml:"min_size,omitempty"`
	MinRisk string   `yaml:"min_risk,omitempty"`
	Areas   []string `yaml:"areas,omitempty"`
}

type whenYAML struct {
	Paths  []string `yaml:"paths,omitempty"`
	Triage []string `yaml:"triage,omitempty"`
}

func (r *Resolved) render() resolvedYAML {
	out := resolvedYAML{
		Repo:            r.Repo,
		SHA:             r.SHA,
		MaxPods:         r.MaxPods,
		Executor:        r.Executor,
		Agent:           r.Agent,
		RequireApproval: r.RequireApproval,
		BudgetUSDPerDay: r.BudgetUSDPerDay,
		TokensPerDay:    r.TokensPerDay,
		MaxBudgetUSD:    r.MaxBudgetUSD,
		GlobalMaxOpen:   r.GlobalMaxOpen,
		Paused:          r.Paused,
		Intervals: intervalsYAML{
			Scanners:  r.Intervals.Scanners,
			Triage:    r.Intervals.Triage,
			Workers:   r.Intervals.Workers,
			Reviewers: r.Intervals.Reviewers,
			Merger:    r.Intervals.Merger,
			PRWatch:   r.Intervals.PRWatch,
			Approvals: r.Intervals.Approvals,
			Mirror:    r.Intervals.Mirror,
		},
		Limits: limitsYAML{StopWorkersPct: r.Limits.StopWorkersPct, StopAllPct: r.Limits.StopAllPct,
			WeeklyStopWorkersPctByDay: r.Limits.WeeklyStopWorkersPctByDay, WeeklyStopAllPct: r.Limits.WeeklyStopAllPct},
		Intake:         intakeYAML{Mode: r.Intake.Mode, Label: r.Intake.Label},
		ProtectedPaths: r.ProtectedPaths,
		QueueDepth:     r.Merge.QueueDepth,
		HeadTimeout:    r.Merge.HeadTimeout,
		MergeUpdate:    r.Merge.Update,
		Stale: staleYAML{
			InactiveFor: r.Stale.InactiveFor,
			SuppressFor: r.Stale.SuppressFor,
		},
		PRWatch:  prWatchYAML{PendingTimeout: r.PRWatch.PendingTimeout},
		Display:  displayYAML{Timezone: r.Display.Timezone},
		UI:       uiYAML{Operator: r.UI.Operator},
		Operator: operatorYAML{Wake: append([]string{}, r.Operator.Wake...)},
		Redact:   redactYAML{Gitleaks: gitleaksYAML{Enabled: r.Redact.Gitleaks.Enabled, Path: r.Redact.Gitleaks.Path, BlockAutocloseWhenMissing: r.Redact.Gitleaks.BlockAutocloseWhenMissing}},
		Sidecars: map[string]sidecarYAML{},
	}
	if len(r.WorkerOrder) > 0 {
		out.Workers = workersYAML{Order: slices.Clone(r.WorkerOrder)}
	}
	if nh := r.TriageNeedsHuman; nh.Any() {
		out.Triage = triageYAML{NeedsHuman: needsHumanYAML(nh)}
	}
	for name, sc := range r.Sidecars {
		out.Sidecars[name] = sidecarYAML(sc)
	}
	if r.RolesRepo != nil {
		y := sidecarYAML(*r.RolesRepo)
		out.RolesRepo = &y
	}
	for _, role := range r.Roles {
		ry := roleYAML{
			Name:            role.Name,
			Kind:            role.Kind,
			Dir:             role.Dir,
			Prompt:          role.PromptPath,
			Scan:            role.ScanPath,
			Aid:             role.AidPath,
			Dockerfile:      role.Dockerfile,
			Extra:           role.Extra,
			Agent:           role.Agent,
			Model:           role.Model,
			Timeout:         Duration(role.Timeout),
			Sidecar:         role.Sidecar,
			Network:         networkText(r, role),
			Every:           Duration(role.Every),
			MaxOpen:         role.MaxOpen,
			GroupSize:       role.GroupSize,
			Autoclose:       role.Autoclose,
			Route:           string(role.Route),
			After:           role.After,
			PlanSection:     role.PlanSection,
			Tests:           role.Tests,
			MaxTestFixes:    role.MaxTestFixes,
			MaxReviewRounds: role.MaxReviewRounds,
			Reviewers:       role.Reviewers,
			DiffWarnLines:   role.DiffWarnLines,
			DiffMaxLines:    role.DiffMaxLines,
			SizeBudget:      role.SizeBudget,
			MaxBudgetUSD:    role.MaxBudgetUSD,
			BudgetUSDPerDay: role.BudgetUSDPerDay,
			TokensPerDay:    role.TokensPerDay,
		}
		if role.Exclude != nil {
			ex := role.Exclude
			ry.Exclude = &ex
		}
		if role.When != nil {
			ry.When = &whenYAML{Paths: role.When.Paths, Triage: role.When.Triage}
		}
		out.Roles = append(out.Roles, ry)
	}
	if p := r.Persona; p != nil {
		out.Persona = &personaYAML{Dir: p.Dir, Prompt: p.PromptPath, Rules: p.RulesPath, Extra: p.Extra,
			Model: p.Model, Timeout: Duration(p.Timeout), MaxBudgetUSD: p.MaxBudgetUSD, BudgetUSDPerDay: p.BudgetUSDPerDay}
	}
	return out
}

// networkText renders a role's network setting for config check.
func networkText(r *Resolved, role Role) any {
	switch {
	case role.Network:
		return true
	case role.Dockerfile == "" && r.Executor != "k8s":
		return "false (advisory, host)"
	}
	return "false (advisory)"
}
