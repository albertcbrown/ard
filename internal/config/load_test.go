package config

import (
	"bytes"
	"errors"
	"reflect"
	"slices"
	"strings"
	"testing"
	"testing/fstest"
	"time"
)

// baseFS is a fixture tree with one valid role of every shape plus issue
// directories that discovery must ignore.
func baseFS() fstest.MapFS {
	return fstest.MapFS{
		".ard/scanners/cve/scan":                    {Data: []byte("#!/bin/sh\n"), Mode: 0o755},
		".ard/scanners/cve/osv.toml":                {Data: []byte("config"), Mode: 0o644},
		".ard/scanners/lint/prompt.txt":             {Data: []byte("lint the repo"), Mode: 0o644},
		".ard/triage/lead/prompt.txt":               {Data: []byte("route"), Mode: 0o644},
		".ard/triage/architect/prompt.txt":          {Data: []byte("design"), Mode: 0o644},
		".ard/triage/engineer/prompt.txt":           {Data: []byte("plan"), Mode: 0o644},
		".ard/workers/engineer/prompt.txt":          {Data: []byte("implement"), Mode: 0o644},
		".ard/workers/engineer/allowlist.txt":       {Data: []byte("ok"), Mode: 0o644},
		".ard/workers/engineer/scripts/test.sh":     {Data: []byte("#!/bin/sh\n"), Mode: 0o755},
		".ard/reviewers/security-review/prompt.txt": {Data: []byte("security"), Mode: 0o644},
		".ard/reviewers/eng-review/prompt.txt":      {Data: []byte("eng"), Mode: 0o644},
		".ard/reviewers/license-review/prompt.txt":  {Data: []byte("license"), Mode: 0o644},
		// Issue directories: never role directories.
		".ard/12/issue.md": {Data: []byte("issue"), Mode: 0o644},
		".ard/007/x.md":    {Data: []byte("issue"), Mode: 0o644},
		// Numeric scanner directory: ignored like the issue dirs.
		".ard/scanners/99/prompt.txt": {Data: []byte("not a role"), Mode: 0o644},
	}
}

// withConfig returns base with .ard/config.yaml replaced.
func withConfig(t *testing.T, yaml string) fstest.MapFS {
	t.Helper()
	fsys := baseFS()
	for name := range fsys {
		if name == ".ard/config.yaml" {
			delete(fsys, name)
		}
	}
	fsys[".ard/config.yaml"] = &fstest.MapFile{Data: []byte(yaml), Mode: 0o644}
	return fsys
}

func mustLoad(t *testing.T, fsys fstest.MapFS) *Resolved {
	t.Helper()
	res, err := LoadFS(fsys, "/repo")
	if err != nil {
		t.Fatalf("LoadFS: %v", err)
	}
	return res
}

func loadErrs(t *testing.T, fsys fstest.MapFS) Errors {
	t.Helper()
	_, err := LoadFS(fsys, "/repo")
	if err == nil {
		t.Fatal("LoadFS succeeded, want errors")
	}
	var errs Errors
	if !errors.As(err, &errs) {
		t.Fatalf("LoadFS error is %T, want config.Errors: %v", err, err)
	}
	return errs
}

func TestLoadDefaults(t *testing.T) {
	res := mustLoad(t, baseFS())

	if res.Repo != "/repo" {
		t.Errorf("Repo = %q, want /repo", res.Repo)
	}
	if res.MaxPods != 3 || res.Executor != "local" || res.Agent != "claude" ||
		!res.RequireApproval || res.BudgetUSDPerDay != 50 || res.MaxBudgetUSD != 5 ||
		res.GlobalMaxOpen != 30 || res.Paused {
		t.Errorf("globals = %+v", *res)
	}
	wantIntervals := Intervals{
		Scanners:  Duration(4 * time.Hour),
		Triage:    Duration(1 * time.Minute),
		Workers:   Duration(5 * time.Minute),
		Reviewers: Duration(5 * time.Minute),
		Merger:    Duration(5 * time.Minute),
		PRWatch:   Duration(5 * time.Minute),
		Approvals: Duration(time.Minute),
		Mirror:    Duration(30 * time.Second),
	}
	if res.Intervals != wantIntervals {
		t.Errorf("Intervals = %+v, want %+v", res.Intervals, wantIntervals)
	}
	if res.Intake != (Intake{Mode: IntakeLabel}) {
		t.Errorf("Intake = %+v, want label mode with no label override", res.Intake)
	}
	if res.Stale.InactiveFor != Duration(30*24*time.Hour) || res.Stale.SuppressFor != Duration(90*24*time.Hour) {
		t.Errorf("Stale = %+v", res.Stale)
	}
	if res.PRWatch.PendingTimeout != Duration(2*time.Hour) {
		t.Errorf("PRWatch = %+v", res.PRWatch)
	}
	if len(res.Sidecars) != 0 || len(res.ProtectedPaths) != 0 {
		t.Errorf("Sidecars = %v, ProtectedPaths = %v", res.Sidecars, res.ProtectedPaths)
	}

	// Roles sort by kind, then name; numeric and issue dirs are absent.
	var gotNames []string
	for _, r := range res.Roles {
		gotNames = append(gotNames, kindDir[r.Kind]+"/"+r.Name)
	}
	wantNames := []string{
		"scanners/cve", "scanners/lint",
		"triage/architect", "triage/engineer", "triage/lead",
		"workers/engineer",
		"reviewers/eng-review", "reviewers/license-review", "reviewers/security-review",
	}
	if strings.Join(gotNames, ",") != strings.Join(wantNames, ",") {
		t.Errorf("roles = %v, want %v", gotNames, wantNames)
	}

	cve, ok := res.Role(KindScanner, "cve")
	if !ok {
		t.Fatal("scanner cve not found")
	}
	if cve.ScanPath != ".ard/scanners/cve/scan" || cve.PromptPath != "" {
		t.Errorf("cve paths = scan %q prompt %q", cve.ScanPath, cve.PromptPath)
	}
	if !cve.Autoclose {
		t.Error("deterministic scanner must default autoclose to true")
	}
	if cve.Every != 4*time.Hour || cve.MaxOpen != 5 || cve.GroupSize != 10 {
		t.Errorf("cve scanner settings = every %s max_open %d group_size %d", cve.Every, cve.MaxOpen, cve.GroupSize)
	}
	if cve.Timeout != 30*time.Minute || cve.Agent != "claude" {
		t.Errorf("cve timeout/agent = %s %q", cve.Timeout, cve.Agent)
	}
	if strings.Join(cve.Extra, ",") != "osv.toml" {
		t.Errorf("cve extra = %v", cve.Extra)
	}

	lint, _ := res.Role(KindScanner, "lint")
	if lint.PromptPath != ".ard/scanners/lint/prompt.txt" || lint.ScanPath != "" {
		t.Errorf("lint paths = scan %q prompt %q", lint.ScanPath, lint.PromptPath)
	}
	if lint.Autoclose {
		t.Error("LLM scanner must default autoclose to false")
	}

	eng, _ := res.Role(KindWorker, "engineer")
	if eng.Tests != "make test" || eng.MaxTestFixes != 2 || eng.MaxReviewRounds != 3 {
		t.Errorf("worker defaults = tests %q fixes %d rounds %d", eng.Tests, eng.MaxTestFixes, eng.MaxReviewRounds)
	}
	if eng.DiffWarnLines != 2000 || eng.DiffMaxLines != 3000 {
		t.Errorf("worker diff defaults = warn %d max %d, want 2000 and 3000", eng.DiffWarnLines, eng.DiffMaxLines)
	}
	if strings.Join(eng.Extra, ",") != "allowlist.txt,scripts/test.sh" {
		t.Errorf("worker extra = %v", eng.Extra)
	}

	lead, _ := res.Role(KindTriage, "lead")
	if lead.After != nil || lead.When != nil {
		t.Errorf("lead after/when = %v %v", lead.After, lead.When)
	}
	sec, _ := res.Role(KindReviewer, "security-review")
	if sec.When != nil {
		t.Errorf("security-review when = %+v, want nil (always)", sec.When)
	}
}

func TestLoadIntake(t *testing.T) {
	tests := []struct {
		name string
		yaml string
		want Intake
	}{
		{"all", "intake: {mode: all}\n", Intake{Mode: IntakeAll}},
		{"label, no label key", "intake: {mode: label}\n", Intake{Mode: IntakeLabel}},
		{"label kept verbatim", "intake: {mode: label, label: ard:pending}\n", Intake{Mode: IntakeLabel, Label: "ard:pending"}},
		{"custom label", "intake: {mode: label, label: ard:intake}\n", Intake{Mode: IntakeLabel, Label: "ard:intake"}},
		{"label alone defaults the mode", "intake: {label: ard:intake}\n", Intake{Mode: IntakeLabel, Label: "ard:intake"}},
		{"null", "intake:\n", Intake{Mode: IntakeLabel}},
		{"empty mapping", "intake: {}\n", Intake{Mode: IntakeLabel}},
		{"absent", "paused: false\n", Intake{Mode: IntakeLabel}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := mustLoad(t, withConfig(t, tt.yaml)).Intake; got != tt.want {
				t.Errorf("Intake = %+v, want %+v", got, tt.want)
			}
		})
	}
}

func TestLoadQueueDepth(t *testing.T) {
	tests := []struct {
		name       string
		yaml       string
		want       int
		deprecated bool
	}{
		{"absent", "paused: false\n", 1, false},
		{"null merge", "merge:\n", 1, false},
		{"protected paths only", "merge: {protected_paths: [infra/]}\n", 1, false},
		{"null value", "merge: {queue_depth: }\n", 1, false},
		{"two", "merge: {queue_depth: 2}\n", 2, false},
		{"alias only", "merge: {max_updates_per_tick: 7}\n", 7, true},
		{"both", "merge: {queue_depth: 3, max_updates_per_tick: 7}\n", 3, false},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := mustLoad(t, withConfig(t, tt.yaml)).Merge
			if got.QueueDepth != tt.want || got.DeprecatedQueueKey != tt.deprecated {
				t.Errorf("QueueDepth = %d (deprecated %v), want %d (%v)", got.QueueDepth, got.DeprecatedQueueKey, tt.want, tt.deprecated)
			}
		})
	}
	if DefaultQueueDepth != 1 {
		t.Errorf("DefaultQueueDepth = %d, want 1", DefaultQueueDepth)
	}
}

func TestLoadHeadTimeout(t *testing.T) {
	tests := []struct {
		name string
		yaml string
		want time.Duration
	}{
		{"absent", "paused: false\n", 30 * time.Minute},
		{"null value", "merge: {head_timeout: }\n", 30 * time.Minute},
		{"five minutes", "merge: {head_timeout: 5m}\n", 5 * time.Minute},
		{"two hours", "merge: {head_timeout: 2h}\n", 2 * time.Hour},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := time.Duration(mustLoad(t, withConfig(t, tt.yaml)).Merge.HeadTimeout); got != tt.want {
				t.Errorf("HeadTimeout = %v, want %v", got, tt.want)
			}
		})
	}
}

func TestLoadMergeUpdate(t *testing.T) {
	tests := []struct {
		name string
		yaml string
		want string
	}{
		{"absent", "paused: false\n", MergeUpdateOnConflict},
		{"null value", "merge: {update: }\n", MergeUpdateOnConflict},
		{"on_conflict", "merge: {update: on_conflict}\n", MergeUpdateOnConflict},
		{"always", "merge: {update: always}\n", MergeUpdateAlways},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := mustLoad(t, withConfig(t, tt.yaml)).Merge.Update; got != tt.want {
				t.Errorf("Update = %q, want %q", got, tt.want)
			}
		})
	}
}

func TestLoadTriageNeedsHuman(t *testing.T) {
	tests := []struct {
		name string
		yaml string
		want NeedsHuman
	}{
		{"absent", "paused: false\n", NeedsHuman{}},
		{"null", "triage:\n", NeedsHuman{}},
		{"full", "triage:\n  needs_human:\n    min_size: L\n    min_risk: high\n    areas: [security, privacy, security]\n",
			NeedsHuman{MinSize: "L", MinRisk: "high", Areas: []string{"security", "privacy"}}},
		{"one rule", "triage: {needs_human: {min_risk: medium}}\n", NeedsHuman{MinRisk: "medium"}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := mustLoad(t, withConfig(t, tt.yaml)).TriageNeedsHuman
			if !reflect.DeepEqual(got, tt.want) {
				t.Errorf("TriageNeedsHuman = %+v, want %+v", got, tt.want)
			}
			if got.Any() != (tt.name != "absent" && tt.name != "null") {
				t.Errorf("Any() = %v", got.Any())
			}
		})
	}
}

func TestLoadRedactGitleaks(t *testing.T) {
	tests := []struct {
		name string
		yaml string
		want Gitleaks
	}{
		{"absent", "paused: false\n", Gitleaks{Path: "gitleaks"}},
		{"enabled", "redact: {gitleaks: {enabled: true}}\n", Gitleaks{Enabled: true, Path: "gitleaks"}},
		{"path", "redact: {gitleaks: {enabled: true, path: /opt/gl}}\n", Gitleaks{Enabled: true, Path: "/opt/gl"}},
		{"null", "redact:\n", Gitleaks{Path: "gitleaks"}},
		{"block true", "redact: {gitleaks: {enabled: true, block_autoclose_when_missing: true}}\n", Gitleaks{Enabled: true, Path: "gitleaks", BlockAutocloseWhenMissing: true}},
		{"block false", "redact: {gitleaks: {block_autoclose_when_missing: false}}\n", Gitleaks{Path: "gitleaks"}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := mustLoad(t, withConfig(t, tt.yaml)).Redact.Gitleaks; got != tt.want {
				t.Errorf("Gitleaks = %+v, want %+v", got, tt.want)
			}
		})
	}
}

func TestRoute(t *testing.T) {
	ok := []struct {
		name, yaml, scanner string
		want                Route
	}{
		{"default executable", "paused: false", "cve", RoutePending},
		{"default LLM", "paused: false", "lint", RouteNone},
		{"pending", "overrides: {scanners/cve: {route: pending}}\n", "cve", RoutePending},
		{"none", "overrides: {scanners/cve: {route: none}}\n", "cve", RouteNone},
		{"needs-human", "overrides: {scanners/cve: {route: needs-human}}\n", "cve", RouteNeedsHuman},
		{"LLM none", "overrides: {scanners/lint: {route: none}}\n", "lint", RouteNone},
		{"LLM needs-human", "overrides: {scanners/lint: {route: needs-human}}\n", "lint", RouteNeedsHuman},
	}
	for _, tt := range ok {
		t.Run(tt.name, func(t *testing.T) {
			role, _ := mustLoad(t, withConfig(t, tt.yaml+"\n")).Role(KindScanner, tt.scanner)
			if role.Route != tt.want {
				t.Errorf("Route = %q, want %q", role.Route, tt.want)
			}
		})
	}
	bad := []struct{ name, yaml, key, msg string }{
		{"bad value", "overrides: {scanners/cve: {route: sometimes}}\n", `overrides["scanners/cve"].route`, "must be pending, none or needs-human"},
		{"LLM pending", "overrides: {scanners/lint: {route: pending}}\n", `overrides["scanners/lint"].route`, "LLM scanners may not use pending"},
		{"triage", "overrides: {triage/lead: {route: none}}\n", `overrides["triage/lead"].route`, "only valid for scanners roles"},
		{"worker", "overrides: {workers/engineer: {route: none}}\n", `overrides["workers/engineer"].route`, "only valid for scanners roles"},
		{"reviewer", "overrides: {reviewers/eng-review: {route: none}}\n", `overrides["reviewers/eng-review"].route`, "only valid for scanners roles"},
		{"gitleaks key", "redact: {gitleaks: {block_autoclose_when_missing: [1]}}\n", "redact.gitleaks.block_autoclose_when_missing", ""},
	}
	for _, tt := range bad {
		t.Run(tt.name, func(t *testing.T) {
			errs := loadErrs(t, withConfig(t, tt.yaml))
			for _, e := range errs {
				if e.Key == tt.key && strings.Contains(e.Msg, tt.msg) {
					return
				}
			}
			t.Errorf("no error on %s containing %q in %v", tt.key, tt.msg, errs)
		})
	}
}

func TestLoadOverrides(t *testing.T) {
	fsys := withConfig(t, `
agent: kimi
intervals: {scanners: 6h, triage: 20m}
merge: {protected_paths: [infra/]}
sidecars:
  vpe-specs: {repo: acme/specs}
overrides:
  scanners/cve: {every: 12h, max_open: 10, group_size: 1, autoclose: false}
  scanners/lint: {timeout: 1h, model: claude-opus-5-5, max_budget_usd: 2, budget_usd_per_day: 7}
  triage/lead: {sidecar: vpe-specs, timeout: 15m, after: [architect]}
  workers/engineer: {tests: make ci-test, timeout: 60m, reviewers: [security-review, eng-review], max_test_fixes: 1, max_review_rounds: 4, diff_warn_lines: 500, diff_max_lines: 3000}
  reviewers/license-review: {agent: kimi, when: {paths: [go.mod, "package*.json"], triage: [architect]}}
`)
	res := mustLoad(t, fsys)

	if res.Agent != "kimi" || res.Intervals.Scanners != Duration(6*time.Hour) || res.Intervals.Triage != Duration(20*time.Minute) {
		t.Errorf("globals = %+v", *res)
	}
	if strings.Join(res.ProtectedPaths, ",") != "infra/" {
		t.Errorf("ProtectedPaths = %v", res.ProtectedPaths)
	}
	if sc := res.Sidecars["vpe-specs"]; sc.Repo != "acme/specs" || sc.Ref != "main" {
		t.Errorf("sidecar = %+v", sc)
	}

	cve, _ := res.Role(KindScanner, "cve")
	if cve.Every != 12*time.Hour || cve.MaxOpen != 10 || cve.GroupSize != 1 || cve.Autoclose {
		t.Errorf("cve override = every %s max_open %d group_size %d autoclose %v",
			cve.Every, cve.MaxOpen, cve.GroupSize, cve.Autoclose)
	}

	lint, _ := res.Role(KindScanner, "lint")
	// every is raised to the 24h LLM scanner floor; timeout, model and budgets come from the override.
	if lint.Every != 24*time.Hour {
		t.Errorf("lint every = %s, want the 24h LLM scanner floor", lint.Every)
	}
	if lint.Timeout != time.Hour || lint.Model != "claude-opus-5-5" || lint.MaxBudgetUSD != 2 || lint.BudgetUSDPerDay != 7 {
		t.Errorf("lint override = timeout %s model %q max_budget %g budget/day %g",
			lint.Timeout, lint.Model, lint.MaxBudgetUSD, lint.BudgetUSDPerDay)
	}

	lead, _ := res.Role(KindTriage, "lead")
	if lead.Sidecar != "vpe-specs" || lead.Timeout != 15*time.Minute || strings.Join(lead.After, ",") != "architect" {
		t.Errorf("lead = sidecar %q timeout %s after %v", lead.Sidecar, lead.Timeout, lead.After)
	}

	eng, _ := res.Role(KindWorker, "engineer")
	if eng.Tests != "make ci-test" || eng.Timeout != time.Hour ||
		strings.Join(eng.Reviewers, ",") != "security-review,eng-review" ||
		eng.MaxTestFixes != 1 || eng.MaxReviewRounds != 4 ||
		eng.DiffWarnLines != 500 || eng.DiffMaxLines != 3000 {
		t.Errorf("worker override = %+v", eng)
	}

	lic, _ := res.Role(KindReviewer, "license-review")
	if lic.Agent != "kimi" || lic.When == nil {
		t.Fatalf("license-review = agent %q when %v", lic.Agent, lic.When)
	}
	if strings.Join(lic.When.Paths, ",") != "go.mod,package*.json" || strings.Join(lic.When.Triage, ",") != "architect" {
		t.Errorf("license-review when = %+v", lic.When)
	}
}

func TestLoadPlanSection(t *testing.T) {
	res := mustLoad(t, withConfig(t, "overrides: {triage/lead: {plan_section: Security}, triage/engineer: {plan_section: Build}}\n"))
	for name, want := range map[string]string{"lead": "Security", "architect": "Design", "engineer": "Build"} {
		if r, _ := res.Role(KindTriage, name); r.PlanSection != want {
			t.Errorf("%s plan_section = %q, want %q", name, r.PlanSection, want)
		}
	}
	res = mustLoad(t, withConfig(t, "paused: false\n"))
	for name, want := range map[string]string{"lead": "", "architect": "Design", "engineer": "Implementation"} {
		if r, _ := res.Role(KindTriage, name); r.PlanSection != want {
			t.Errorf("default %s plan_section = %q, want %q", name, r.PlanSection, want)
		}
	}
}

func TestLoadErrors(t *testing.T) {
	tests := []struct {
		name string
		yaml string
		fs   fstest.MapFS
		want []wantErr
	}{
		{
			name: "unknown top-level key",
			yaml: "frobnicate: true\n",
			want: []wantErr{{".ard/config.yaml", "frobnicate", "unknown key"}},
		},
		{
			name: "unknown override key",
			yaml: "overrides: {scanners/cve: {nope: 1}}\n",
			want: []wantErr{{".ard/config.yaml", `overrides["scanners/cve"].nope`, "unknown override key"}},
		},
		{
			name: "key valid only for another kind",
			yaml: "overrides: {workers/engineer: {every: 6h}}\n",
			want: []wantErr{{".ard/config.yaml", `overrides["workers/engineer"].every`, `only valid for scanners`}},
		},
		{
			name: "bad role keys",
			yaml: "overrides: {scanners/x/y: {}, Scanners/cve: {}, scanners/123: {}}\n",
			want: []wantErr{
				{".ard/config.yaml", `overrides["scanners/x/y"]`, "invalid key"},
				{".ard/config.yaml", `overrides["Scanners/cve"]`, "invalid key"},
				{".ard/config.yaml", `overrides["scanners/123"]`, "invalid key"},
			},
		},
		{
			name: "override names a missing directory",
			yaml: "overrides: {scanners/cvee: {every: 6h}}\n",
			want: []wantErr{{".ard/config.yaml", `overrides["scanners/cvee"]`, "no such role directory"}},
		},
		{
			name: "built-in stale scanner has no directory",
			yaml: "overrides: {scanners/stale: {every: 24h}}\n",
			want: []wantErr{{".ard/config.yaml", `overrides["scanners/stale"]`, "no such role directory"}},
		},
		{
			name: "integer where a duration string is required",
			yaml: "intervals: {triage: 15}\n",
			want: []wantErr{{".ard/config.yaml", "intervals.triage", `expected a duration string like "15m", got integer 15`}},
		},
		{
			name: "bad durations",
			yaml: "intervals: {scanners: -5m, workers: 1x, reviewers: 0s}\n",
			want: []wantErr{
				{".ard/config.yaml", "intervals.scanners", `invalid duration "-5m"`},
				{".ard/config.yaml", "intervals.workers", `invalid duration "1x"`},
				{".ard/config.yaml", "intervals.reviewers", `invalid duration "0s"`},
			},
		},
		{
			name: "intake is a scalar",
			yaml: "intake: all\n",
			want: []wantErr{{".ard/config.yaml", "intake", "must be a mapping with mode (all or label)"}},
		},
		{
			name: "intake unknown mode",
			yaml: "intake: {mode: some}\n",
			want: []wantErr{{".ard/config.yaml", "intake.mode", "must be \"all\" or \"label\", got \"some\""}},
		},
		{
			name: "intake numeric mode",
			yaml: "intake: {mode: 3}\n",
			want: []wantErr{{".ard/config.yaml", "intake.mode", "got \"3\""}},
		},
		{
			name: "intake mode wrong type",
			yaml: "intake: {mode: [a]}\n",
			want: []wantErr{{".ard/config.yaml", "intake.mode", "cannot unmarshal"}},
		},
		{
			name: "intake label with all mode",
			yaml: "intake: {mode: all, label: \"ard:x\"}\n",
			want: []wantErr{{".ard/config.yaml", "intake.label", "only valid when intake.mode is label"}},
		},
		{
			name: "intake empty label",
			yaml: "intake: {label: \"\"}\n",
			want: []wantErr{{".ard/config.yaml", "intake.label", "must not be empty"}},
		},
		{
			name: "intake label whitespace",
			yaml: "intake: {label: \" ard:x\"}\n",
			want: []wantErr{{".ard/config.yaml", "intake.label", "must not be empty or have leading or trailing whitespace"}},
		},
		{
			name: "intake label without prefix",
			yaml: "intake: {label: pending}\n",
			want: []wantErr{{".ard/config.yaml", "intake.label", "must start with \"ard:\""}},
		},
		{
			name: "intake label prefix only",
			yaml: "intake: {label: \"ard:\"}\n",
			want: []wantErr{{".ard/config.yaml", "intake.label", "must start with \"ard:\""}},
		},
		{
			name: "intake label too long",
			yaml: "intake: {label: \"ard:" + strings.Repeat("é", 47) + "\"}\n",
			want: []wantErr{{".ard/config.yaml", "intake.label", "at most 50 characters"}},
		},
		{
			name: "intake label comma",
			yaml: "intake: {label: \"ard:a,b\"}\n",
			want: []wantErr{{".ard/config.yaml", "intake.label", "must not contain a comma"}},
		},
		{
			name: "intake unknown key",
			yaml: "intake: {nope: 1}\n",
			want: []wantErr{{".ard/config.yaml", "intake.nope", "unknown key (want mode or label)"}},
		},
		{
			name: "bad executor",
			yaml: "executor: remote\n",
			want: []wantErr{{".ard/config.yaml", "executor", `must be "local" or "k8s"`}},
		},
		{
			name: "max_pods zero",
			yaml: "max_pods: 0\n",
			want: []wantErr{{".ard/config.yaml", "max_pods", "must be at least 1"}},
		},
		{
			name: "budget zero is not unlimited",
			yaml: "budget_usd_per_day: 0\n",
			want: []wantErr{{".ard/config.yaml", "budget_usd_per_day", "must be greater than 0"}},
		},
		{
			name: "loop interval under one minute",
			yaml: "intervals: {workers: 30s}\n",
			want: []wantErr{{".ard/config.yaml", "intervals.workers", "must be at least 1m"}},
		},
		{
			name: "diff_warn_lines zero",
			yaml: "overrides: {workers/engineer: {diff_warn_lines: 0}}\n",
			want: []wantErr{{".ard/config.yaml", `overrides["workers/engineer"].diff_warn_lines`, "must be at least 1, got 0"}},
		},
		{
			name: "diff_max_lines negative",
			yaml: "overrides: {workers/engineer: {diff_max_lines: -5}}\n",
			want: []wantErr{{".ard/config.yaml", `overrides["workers/engineer"].diff_max_lines`, "must be at least 1, got -5"}},
		},
		{
			name: "diff_max_lines not an integer",
			yaml: "overrides: {workers/engineer: {diff_max_lines: lots}}\n",
			want: []wantErr{{".ard/config.yaml", `overrides["workers/engineer"].diff_max_lines`, ""}},
		},
		{
			name: "size_budget zero",
			yaml: "overrides: {workers/engineer: {size_budget: {S: 0}}}\n",
			want: []wantErr{{".ard/config.yaml", `overrides["workers/engineer"].size_budget.S`, "must be at least 1, got 0"}},
		},
		{
			name: "size_budget above diff_max_lines",
			yaml: "overrides: {workers/engineer: {size_budget: {M: 4000}}}\n",
			want: []wantErr{{".ard/config.yaml", `overrides["workers/engineer"].size_budget.M`, "must not exceed diff_max_lines (3000), got 4000"}},
		},
		{
			name: "size_budget unknown size",
			yaml: "overrides: {workers/engineer: {size_budget: {XL: 100}}}\n",
			want: []wantErr{{".ard/config.yaml", `overrides["workers/engineer"].size_budget.XL`, "must be S, M or L"}},
		},
		{
			name: "diff_warn_lines above diff_max_lines",
			yaml: "overrides: {workers/engineer: {diff_warn_lines: 3000, diff_max_lines: 2500}}\n",
			want: []wantErr{{".ard/config.yaml", `overrides["workers/engineer"].diff_warn_lines`, "must not exceed diff_max_lines (2500), got 3000"}},
		},
		{
			name: "diff_warn_lines above the default diff_max_lines",
			yaml: "overrides: {workers/engineer: {diff_warn_lines: 3001}}\n",
			want: []wantErr{{".ard/config.yaml", `overrides["workers/engineer"].diff_warn_lines`, "must not exceed diff_max_lines (3000), got 3001"}},
		},
		{
			name: "diff_max_lines below the default diff_warn_lines",
			yaml: "overrides: {workers/engineer: {diff_max_lines: 1999}}\n",
			want: []wantErr{{".ard/config.yaml", `overrides["workers/engineer"].diff_warn_lines`, "must not exceed diff_max_lines (1999), got 2000"}},
		},
		{
			name: "diff_max_lines on a scanner",
			yaml: "overrides: {scanners/cve: {diff_max_lines: 10}}\n",
			want: []wantErr{{".ard/config.yaml", `overrides["scanners/cve"].diff_max_lines`, "only valid for workers roles"}},
		},
		{
			name: "scanner every under one minute",
			yaml: "overrides: {scanners/cve: {every: 45s}}\n",
			want: []wantErr{{".ard/config.yaml", `overrides["scanners/cve"].every`, "must be at least 1m"}},
		},
		{
			name: "unknown sidecar reference",
			yaml: "overrides: {triage/lead: {sidecar: vpe-specs}}\n",
			want: []wantErr{{".ard/config.yaml", `overrides["triage/lead"].sidecar`, "no such sidecar"}},
		},
		{
			name: "plan_section with leading #",
			yaml: "overrides: {triage/lead: {plan_section: '## Sec'}}\n",
			want: []wantErr{{".ard/config.yaml", `overrides["triage/lead"].plan_section`, "must not start with #"}},
		},
		{
			name: "plan_section Tests is reserved",
			yaml: "overrides: {triage/architect: {plan_section: Tests}}\n",
			want: []wantErr{{".ard/config.yaml", `overrides["triage/architect"].plan_section`, "Tests is reserved"}},
		},
		{
			name: "plan_section on several lines",
			yaml: "overrides: {triage/lead: {plan_section: \"a\\nb\"}}\n",
			want: []wantErr{{".ard/config.yaml", `overrides["triage/lead"].plan_section`, "single line"}},
		},
		{
			name: "plan_section empty",
			yaml: "overrides: {triage/lead: {plan_section: \"\"}}\n",
			want: []wantErr{{".ard/config.yaml", `overrides["triage/lead"].plan_section`, "must not be empty"}},
		},
		{
			name: "plan_section duplicates a starter section",
			yaml: "overrides: {triage/lead: {plan_section: Design}}\n",
			want: []wantErr{{".ard/config.yaml", `overrides["triage/lead"].plan_section`, `already owned by triage role "architect"`}},
		},
		{
			name: "plan_section on a worker",
			yaml: "overrides: {workers/engineer: {plan_section: X}}\n",
			want: []wantErr{{".ard/config.yaml", `overrides["workers/engineer"].plan_section`, "only valid for triage roles"}},
		},
		{
			name: "dangling after",
			yaml: "overrides: {triage/engineer: {after: [ghost]}}\n",
			want: []wantErr{{".ard/config.yaml", `overrides["triage/engineer"].after`, `no such triage role "ghost"`}},
		},
		{
			name: "dangling reviewer",
			yaml: "overrides: {workers/engineer: {reviewers: [ghost]}}\n",
			want: []wantErr{{".ard/config.yaml", `overrides["workers/engineer"].reviewers`, `no such reviewer role "ghost"`}},
		},
		{
			name: "dangling when.triage",
			yaml: "overrides: {reviewers/license-review: {when: {triage: [ghost]}}}\n",
			want: []wantErr{{".ard/config.yaml", `overrides["reviewers/license-review"].when.triage`, `no such triage role "ghost"`}},
		},
		{
			name: "protected path escapes the repo",
			yaml: "merge: {protected_paths: [../outside]}\n",
			want: []wantErr{{".ard/config.yaml", "merge.protected_paths[0]", "escapes the repo"}},
		},
		{
			name: "protected path names the whole repo",
			yaml: "merge: {protected_paths: [./]}\n",
			want: []wantErr{{".ard/config.yaml", "merge.protected_paths[0]", "names the whole repo"}},
		},
		{
			name: "protected prefix with glob characters",
			yaml: "merge: {protected_paths: [docs/*/]}\n",
			want: []wantErr{{".ard/config.yaml", "merge.protected_paths[0]", "contains glob characters"}},
		},
		{
			name: "protected invalid glob",
			yaml: "merge: {protected_paths: [\"src/[a\"]}\n",
			want: []wantErr{{".ard/config.yaml", "merge.protected_paths[0]", "invalid glob"}},
		},
		{
			name: "protected errors are collected",
			yaml: "merge: {protected_paths: [.github/, \"src/[a\", ./]}\n",
			want: []wantErr{
				{".ard/config.yaml", "merge.protected_paths[1]", "invalid glob"},
				{".ard/config.yaml", "merge.protected_paths[2]", "names the whole repo"},
			},
		},
		{
			name: "max updates per tick zero",
			yaml: "merge: {max_updates_per_tick: 0}\n",
			want: []wantErr{{".ard/config.yaml", "merge.max_updates_per_tick", "must be at least 1, got 0"}},
		},
		{
			name: "queue depth zero",
			yaml: "merge: {queue_depth: 0}\n",
			want: []wantErr{{".ard/config.yaml", "merge.queue_depth", "must be at least 1, got 0"}},
		},
		{
			name: "queue depth wrong type",
			yaml: "merge: {queue_depth: lots}\n",
			want: []wantErr{{".ard/config.yaml", "merge.queue_depth", "cannot unmarshal"}},
		},
		{
			name: "head timeout too short",
			yaml: "merge: {head_timeout: 4m}\n",
			want: []wantErr{{".ard/config.yaml", "merge.head_timeout", "must be at least 5m"}},
		},
		{
			name: "head timeout zero",
			yaml: "merge: {head_timeout: 0}\n",
			want: []wantErr{{".ard/config.yaml", "merge.head_timeout", ""}},
		},
		{
			name: "merge update unknown value",
			yaml: "merge: {update: sometimes}\n",
			want: []wantErr{{".ard/config.yaml", "merge.update", `must be on_conflict or always, got "sometimes"`}},
		},
		{
			name: "needs_human unknown key",
			yaml: "triage: {needs_human: {min_sizes: L}}\n",
			want: []wantErr{{".ard/config.yaml", "triage.needs_human.min_sizes", "unknown key"}},
		},
		{
			name: "triage unknown key",
			yaml: "triage: {other: 1}\n",
			want: []wantErr{{".ard/config.yaml", "triage.other", "unknown key"}},
		},
		{
			name: "needs_human unknown size",
			yaml: "triage: {needs_human: {min_size: XXL}}\n",
			want: []wantErr{{".ard/config.yaml", "triage.needs_human.min_size", "must be one of S, M, L, XL"}},
		},
		{
			name: "needs_human unknown risk",
			yaml: "triage: {needs_human: {min_risk: critical}}\n",
			want: []wantErr{{".ard/config.yaml", "triage.needs_human.min_risk", "must be one of low, medium, high"}},
		},
		{
			name: "needs_human unknown area",
			yaml: "triage: {needs_human: {areas: [security, speed]}}\n",
			want: []wantErr{{".ard/config.yaml", "triage.needs_human.areas[1]", "must be one of"}},
		},
		{
			name: "merge update wrong type",
			yaml: "merge: {update: [always]}\n",
			want: []wantErr{{".ard/config.yaml", "merge.update", ""}},
		},
		{
			name: "head timeout wrong type",
			yaml: "merge: {head_timeout: [1]}\n",
			want: []wantErr{{".ard/config.yaml", "merge.head_timeout", ""}},
		},
		{
			name: "max updates per tick negative",
			yaml: "merge: {max_updates_per_tick: -3}\n",
			want: []wantErr{{".ard/config.yaml", "merge.max_updates_per_tick", "must be at least 1, got -3"}},
		},
		{
			name: "max updates per tick not an int",
			yaml: "merge: {max_updates_per_tick: lots}\n",
			want: []wantErr{{".ard/config.yaml", "merge.max_updates_per_tick", "cannot unmarshal"}},
		},
		{
			name: "unknown merge key",
			yaml: "merge: {max_updates: 3}\n",
			want: []wantErr{{".ard/config.yaml", "merge.max_updates", "want protected_paths, queue_depth, head_timeout, update or max_updates_per_tick"}},
		},
		{
			name: "protected path has leading whitespace",
			yaml: "merge: {protected_paths: [\" .github/\"]}\n",
			want: []wantErr{{".ard/config.yaml", "merge.protected_paths[0]", "whitespace"}},
		},
		{
			name: "protected path must be relative",
			yaml: "merge: {protected_paths: [/etc/passwd]}\n",
			want: []wantErr{{".ard/config.yaml", "merge.protected_paths[0]", "must be relative"}},
		},
		{
			name: "explicit zero scanner caps",
			yaml: "overrides: {scanners/cve: {max_open: 0, group_size: 0}}\n",
			want: []wantErr{
				{".ard/config.yaml", `overrides["scanners/cve"].max_open`, "use paused"},
				{".ard/config.yaml", `overrides["scanners/cve"].group_size`, "use paused"},
			},
		},
		{
			name: "scanner with scan and prompt",
			fs: func() fstest.MapFS {
				fsys := baseFS()
				fsys[".ard/scanners/both/scan"] = &fstest.MapFile{Data: []byte("#!/bin/sh\n"), Mode: 0o755}
				fsys[".ard/scanners/both/prompt.txt"] = &fstest.MapFile{Data: []byte("both"), Mode: 0o644}
				return fsys
			}(),
			want: []wantErr{{".ard/scanners/both", "", "both scan and prompt.txt"}},
		},
		{
			name: "scanner without scan or prompt",
			fs: func() fstest.MapFS {
				fsys := baseFS()
				fsys[".ard/scanners/empty/note.txt"] = &fstest.MapFile{Data: []byte("hi"), Mode: 0o644}
				return fsys
			}(),
			want: []wantErr{{".ard/scanners/empty", "", "needs an executable scan or a prompt.txt"}},
		},
		{
			name: "non-executable scan",
			fs: func() fstest.MapFS {
				fsys := baseFS()
				fsys[".ard/scanners/cve/scan"] = &fstest.MapFile{Data: []byte("#!/bin/sh\n"), Mode: 0o644}
				return fsys
			}(),
			want: []wantErr{{".ard/scanners/cve", "scan", "must be executable"}},
		},
		{
			name: "empty prompt",
			fs: func() fstest.MapFS {
				fsys := baseFS()
				fsys[".ard/triage/lead/prompt.txt"] = &fstest.MapFile{Data: nil, Mode: 0o644}
				return fsys
			}(),
			want: []wantErr{{".ard/triage/lead", "prompt.txt", "must not be empty"}},
		},
		{
			name: "scan outside scanners",
			fs: func() fstest.MapFS {
				fsys := baseFS()
				fsys[".ard/triage/lead/scan"] = &fstest.MapFile{Data: []byte("#!/bin/sh\n"), Mode: 0o755}
				return fsys
			}(),
			want: []wantErr{{".ard/triage/lead", "scan", "only scanners may have a scan script"}},
		},
		{
			name: "aid outside reviewers",
			fs: func() fstest.MapFS {
				fsys := baseFS()
				fsys[".ard/triage/lead/aid"] = &fstest.MapFile{Data: []byte("#!/bin/sh\n"), Mode: 0o755}
				return fsys
			}(),
			want: []wantErr{{".ard/triage/lead", "aid", "only reviewers may have an aid script"}},
		},
		{
			name: "aid in a scanner",
			fs: func() fstest.MapFS {
				fsys := baseFS()
				fsys[".ard/scanners/cve/aid"] = &fstest.MapFile{Data: []byte("#!/bin/sh\n"), Mode: 0o755}
				return fsys
			}(),
			want: []wantErr{{".ard/scanners/cve", "aid", "only reviewers may have an aid script"}},
		},
		{
			name: "non-executable aid",
			fs: func() fstest.MapFS {
				fsys := baseFS()
				fsys[".ard/reviewers/eng-review/prompt.txt"] = &fstest.MapFile{Data: []byte("review"), Mode: 0o644}
				fsys[".ard/reviewers/eng-review/aid"] = &fstest.MapFile{Data: []byte("#!/bin/sh\n"), Mode: 0o644}
				return fsys
			}(),
			want: []wantErr{{".ard/reviewers/eng-review", "aid", "must be executable"}},
		},
		{
			name: "invalid role name",
			fs: func() fstest.MapFS {
				fsys := baseFS()
				fsys[".ard/scanners/Bad_Name/prompt.txt"] = &fstest.MapFile{Data: []byte("x"), Mode: 0o644}
				return fsys
			}(),
			want: []wantErr{{".ard/scanners/Bad_Name", "", "invalid role name"}},
		},
		{
			name: "worker name with a trailing number",
			fs: func() fstest.MapFS {
				fsys := baseFS()
				fsys[".ard/workers/eng-12/prompt.txt"] = &fstest.MapFile{Data: []byte("x"), Mode: 0o644}
				return fsys
			}(),
			want: []wantErr{{".ard/workers/eng-12", "", "worker role name must not contain an all-digit segment"}},
		},
		{
			name: "worker name with a middle number",
			fs: func() fstest.MapFS {
				fsys := baseFS()
				fsys[".ard/workers/eng-12-x/prompt.txt"] = &fstest.MapFile{Data: []byte("x"), Mode: 0o644}
				return fsys
			}(),
			want: []wantErr{{".ard/workers/eng-12-x", "", "worker role name must not contain an all-digit segment"}},
		},
		{
			name: "unknown interval key",
			yaml: "intervals: {scannerz: 4h}\n",
			want: []wantErr{{".ard/config.yaml", "intervals.scannerz", "unknown key"}},
		},
		{
			name: "approvals interval below minimum",
			yaml: "intervals: {approvals: 30s}\n",
			want: []wantErr{{".ard/config.yaml", "intervals.approvals", "must be at least 1m"}},
		},
		{
			name: "mirror interval below minimum",
			yaml: "intervals: {mirror: 4s}\n",
			want: []wantErr{{".ard/config.yaml", "intervals.mirror", "must be at least 5s"}},
		},
		{
			name: "prwatch interval below minimum",
			yaml: "intervals: {prwatch: 30s}\n",
			want: []wantErr{{".ard/config.yaml", "intervals.prwatch", "must be at least 1m"}},
		},
		{
			name: "pending timeout below interval",
			yaml: "intervals: {prwatch: 10m}\npr_watch: {pending_timeout: 5m}\n",
			want: []wantErr{{".ard/config.yaml", "pr_watch.pending_timeout", "at least intervals.prwatch"}},
		},
		{
			name: "pending timeout above 7d",
			yaml: "pr_watch: {pending_timeout: 8d}\n",
			want: []wantErr{{".ard/config.yaml", "pr_watch.pending_timeout", "at most 7d"}},
		},
		{
			name: "bad pending timeout type",
			yaml: "pr_watch: {pending_timeout: 2x}\n",
			want: []wantErr{{".ard/config.yaml", "pr_watch.pending_timeout", `invalid duration "2x"`}},
		},
		{
			name: "unknown display timezone",
			yaml: "display: {timezone: Mars/Olympus}\n",
			want: []wantErr{{".ard/config.yaml", "display.timezone", "unknown time zone"}},
		},
		{
			name: "bad ui operator",
			yaml: "ui: {operator: maybe}\n",
			want: []wantErr{{".ard/config.yaml", "ui.operator", `ui.operator must be on or off, got "maybe"`}},
		},
		{
			name: "unknown display key",
			yaml: "display: {nope: x}\n",
			want: []wantErr{{".ard/config.yaml", "display.nope", "unknown key"}},
		},
		{
			name: "unknown pr_watch key",
			yaml: "pr_watch: {nope: 1h}\n",
			want: []wantErr{{".ard/config.yaml", "pr_watch.nope", "unknown key"}},
		},
		{
			name: "bad stale duration",
			yaml: "stale: {inactive_for: 2x}\n",
			want: []wantErr{{".ard/config.yaml", "stale.inactive_for", `invalid duration "2x"`}},
		},
		{
			name: "unknown redact key",
			yaml: "redact: {trufflehog: {}}\n",
			want: []wantErr{{".ard/config.yaml", "redact.trufflehog", "unknown key"}},
		},
		{
			name: "unknown gitleaks key",
			yaml: "redact: {gitleaks: {on: true}}\n",
			want: []wantErr{{".ard/config.yaml", "redact.gitleaks.on", "unknown key"}},
		},
		{
			name: "non-bool gitleaks enabled",
			yaml: "redact: {gitleaks: {enabled: [1]}}\n",
			want: []wantErr{{".ard/config.yaml", "redact.gitleaks.enabled", ""}},
		},
		{
			name: "empty gitleaks path",
			yaml: "redact: {gitleaks: {path: \"\"}}\n",
			want: []wantErr{{".ard/config.yaml", "redact.gitleaks.path", "must not be empty"}},
		},
		{
			name: "unknown sidecar field",
			yaml: "sidecars: {specs: {repo: a/b, url: x}}\n",
			want: []wantErr{{".ard/config.yaml", "sidecars.specs.url", "unknown key"}},
		},
		{
			name: "unknown roles_repo field",
			yaml: "roles_repo: {repo: a/b, url: x}\n",
			want: []wantErr{{".ard/config.yaml", "roles_repo.url", "unknown key"}},
		},
		{
			name: "bad roles_repo repo",
			yaml: "roles_repo: {repo: foo}\n",
			want: []wantErr{{".ard/config.yaml", "roles_repo.repo", `"owner/name"`}},
		},
		{
			name: "bad roles_repo ref",
			yaml: "roles_repo: {repo: a/b, ref: \"x y\"}\n",
			want: []wantErr{{".ard/config.yaml", "roles_repo.ref", "invalid ref"}},
		},
		{
			name: "roles_repo with executor k8s",
			yaml: "executor: k8s\nroles_repo: {repo: a/b}\n",
			want: []wantErr{{".ard/config.yaml", "roles_repo", "not supported with executor k8s"}},
		},
		{
			name: "roles_repo wrong type",
			yaml: "roles_repo: nope\n",
			want: []wantErr{{".ard/config.yaml", "roles_repo", "must be a mapping"}},
		},
		{
			name: "bad sidecar repo",
			yaml: "sidecars: {specs: {repo: just-a-name}}\n",
			want: []wantErr{{".ard/config.yaml", "sidecars.specs.repo", `"owner/name"`}},
		},
		{
			name: "bad sidecar empty ref",
			yaml: "sidecars: {specs: {repo: a/b, ref: \"\"}}\n",
			want: []wantErr{{".ard/config.yaml", "sidecars.specs.ref", "must not be empty"}},
		},
		{
			name: "bad sidecar ref leading dash",
			yaml: "sidecars: {specs: {repo: a/b, ref: -x}}\n",
			want: []wantErr{{".ard/config.yaml", "sidecars.specs.ref", "must not start with"}},
		},
		{
			name: "bad sidecar ref colon",
			yaml: "sidecars: {specs: {repo: a/b, ref: \"a:b\"}}\n",
			want: []wantErr{{".ard/config.yaml", "sidecars.specs.ref", `":"`}},
		},
		{
			name: "bad sidecar ref double dot",
			yaml: "sidecars: {specs: {repo: a/b, ref: \"a..b\"}}\n",
			want: []wantErr{{".ard/config.yaml", "sidecars.specs.ref", `".."`}},
		},
		{
			name: "bad sidecar ref abbreviated sha",
			yaml: "sidecars: {specs: {repo: a/b, ref: abc1234}}\n",
			want: []wantErr{{".ard/config.yaml", "sidecars.specs.ref", "abbreviated SHA"}},
		},
		{
			name: "bad sidecar repo with space",
			yaml: "sidecars: {specs: {repo: \"a b/c\"}}\n",
			want: []wantErr{{".ard/config.yaml", "sidecars.specs.repo", `"owner/name"`}},
		},
		{
			name: "invalid YAML",
			yaml: "max_pods: [unclosed\n",
			want: []wantErr{{".ard/config.yaml", "", "invalid YAML"}},
		},
		{
			name: "top level must be a mapping",
			yaml: "- just\n- a\n- list\n",
			want: []wantErr{{".ard/config.yaml", "", "top level must be a mapping"}},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			fsys := tt.fs
			if fsys == nil {
				fsys = withConfig(t, tt.yaml)
			}
			errs := loadErrs(t, fsys)
			for _, want := range tt.want {
				assertErr(t, errs, want)
			}
			if len(errs) != len(tt.want) {
				t.Errorf("got %d errors, want %d: %v", len(errs), len(tt.want), errs)
			}
		})
	}
}

type wantErr struct {
	file, key, contains string
}

func assertErr(t *testing.T, errs Errors, want wantErr) {
	t.Helper()
	for _, e := range errs {
		if e.File == want.file && e.Key == want.key && strings.Contains(e.Msg, want.contains) {
			return
		}
	}
	t.Errorf("no error {file %q key %q msg containing %q} in:\n%s", want.file, want.key, want.contains, errs)
}

func TestHostUntrusted(t *testing.T) {
	fsys := baseFS()
	fsys[".ard/triage/architect/Dockerfile"] = &fstest.MapFile{Data: []byte("FROM scratch"), Mode: 0o644}
	res := mustLoad(t, fsys)
	var got []string
	for _, r := range res.HostUntrusted() {
		got = append(got, string(r.Kind)+"/"+r.Name)
	}
	// cve is a deterministic scanner and architect has a Dockerfile: neither
	// is listed. lint is an LLM scanner.
	want := []string{"scanner/lint", "triage/engineer", "triage/lead", "worker/engineer",
		"reviewer/eng-review", "reviewer/license-review", "reviewer/security-review"}
	if strings.Join(got, ",") != strings.Join(want, ",") {
		t.Errorf("HostUntrusted = %v, want %v", got, want)
	}
	res.Executor = "k8s"
	if got := res.HostUntrusted(); len(got) != 0 {
		t.Errorf("executor k8s: HostUntrusted = %v, want none", got)
	}
	res.Executor = "local"
	if got := res.HostUntrustedWith(true); len(got) != 0 {
		t.Errorf("agent image set: HostUntrustedWith = %v, want none", got)
	}
}

func TestRoleLookupHelpers(t *testing.T) {
	res := mustLoad(t, baseFS())
	roles := res.RolesOf(KindScanner)
	if len(roles) != 2 || roles[0].Name != "cve" || roles[1].Name != "lint" {
		t.Errorf("RolesOf(scanner) = %v", roles)
	}
	if _, ok := res.Role(KindScanner, "ghost"); ok {
		t.Error("Role(scanner, ghost) found, want missing")
	}
}

func TestErrorFormatting(t *testing.T) {
	e := &Error{File: ".ard/config.yaml", Key: `overrides["scanners/cvee"]`, Msg: "no such role directory"}
	want := `.ard/config.yaml: overrides["scanners/cvee"]: no such role directory`
	if e.Error() != want {
		t.Errorf("Error() = %q, want %q", e.Error(), want)
	}
	noKey := &Error{File: ".ard/scanners/cve", Msg: "needs an executable scan or a prompt.txt"}
	if !strings.HasPrefix(noKey.Error(), ".ard/scanners/cve: needs") {
		t.Errorf("Error() = %q", noKey.Error())
	}
	errs := Errors{e, noKey}
	if !strings.Contains(errs.Error(), "\n") {
		t.Errorf("Errors.Error() = %q, want joined lines", errs.Error())
	}
	var _ error = errs
}

func TestLoadProtectedRoundTrip(t *testing.T) {
	res := mustLoad(t, withConfig(t, "merge: {protected_paths: [.github/, \"**/*.tf\", CODEOWNERS]}\n"))
	if got := strings.Join(res.ProtectedPaths, ","); got != ".github/,**/*.tf,CODEOWNERS" {
		t.Errorf("ProtectedPaths = %q", got)
	}
}

func TestSidecarSHARefAndFor(t *testing.T) {
	sha := strings.Repeat("0a", 20)
	res := mustLoad(t, withConfig(t, "sidecars: {specs: {repo: Acme/Specs, ref: "+sha+"}}\noverrides:\n  triage/lead: {sidecar: specs}\n"))
	lead, _ := res.Role(KindTriage, "lead")
	other, _ := res.Role(KindTriage, "engineer")
	tests := []struct {
		name   string
		role   Role
		wantOK bool
	}{
		{"role without sidecar", other, false},
		{"role with sidecar", lead, true},
	}
	for _, tc := range tests {
		sc, ok := res.SidecarFor(tc.role)
		if ok != tc.wantOK {
			t.Errorf("%s: ok = %v", tc.name, ok)
		}
		if ok && (sc.Repo != "Acme/Specs" || sc.Ref != sha) {
			t.Errorf("%s: sidecar = %+v", tc.name, sc)
		}
		if !ok && sc != (Sidecar{}) {
			t.Errorf("%s: sidecar = %+v, want zero", tc.name, sc)
		}
	}
}

func TestWorkerNamesWithDigits(t *testing.T) {
	for name, ok := range map[string]bool{
		"eng2": true, "v2-eng": true, "engineer": true, "eng-12": false, "eng-12-x": false, "12-eng": false,
	} {
		fsys := baseFS()
		fsys[".ard/workers/"+name+"/prompt.txt"] = &fstest.MapFile{Data: []byte("x"), Mode: 0o644}
		_, err := LoadFS(fsys, "/repo")
		if (err == nil) != ok {
			t.Errorf("worker %q: err = %v, want ok=%v", name, err, ok)
		}
	}
	// Only workers are affected.
	fsys := baseFS()
	fsys[".ard/triage/eng-12/prompt.txt"] = &fstest.MapFile{Data: []byte("x"), Mode: 0o644}
	if _, err := LoadFS(fsys, "/repo"); err != nil {
		t.Errorf("triage role eng-12: %v", err)
	}
}

func TestLoadWhenKeepsDirSlash(t *testing.T) {
	res := mustLoad(t, withConfig(t, `overrides: {reviewers/license-review: {when: {paths: [web/, "**/*.lock"]}}}`))
	r, _ := res.Role(KindReviewer, "license-review")
	if got := strings.Join(r.When.Paths, ","); got != "web/,**/*.lock" {
		t.Errorf("paths = %s", got)
	}
}

func TestLoadWhenInvalidGlob(t *testing.T) {
	errs := loadErrs(t, withConfig(t, `overrides: {reviewers/license-review: {when: {paths: [ok, "a[b"]}}}`))
	assertErr(t, errs, wantErr{".ard/config.yaml", `overrides["reviewers/license-review"].when.paths[1]`, "invalid glob"})
}

func TestLoadWhenEmptyRejected(t *testing.T) {
	for _, w := range []string{"{}", "{paths: []}"} {
		errs := loadErrs(t, withConfig(t, "overrides: {reviewers/license-review: {when: "+w+"}}"))
		assertErr(t, errs, wantErr{".ard/config.yaml", `overrides["reviewers/license-review"].when`, "when must set paths or triage"})
	}
	res := mustLoad(t, withConfig(t, `overrides: {reviewers/license-review: {when: null}}`))
	if r, _ := res.Role(KindReviewer, "license-review"); r.When != nil {
		t.Errorf("when: null = %+v, want nil", r.When)
	}
}

func TestLLMScannerRules(t *testing.T) {
	res := mustLoad(t, baseFS())
	lint, _ := res.Role(KindScanner, "lint")
	cve, _ := res.Role(KindScanner, "cve")
	lead, _ := res.Role(KindTriage, "lead")
	if !lint.LLMScanner() || cve.LLMScanner() || lead.LLMScanner() {
		t.Errorf("LLMScanner: lint %v cve %v lead %v", lint.LLMScanner(), cve.LLMScanner(), lead.LLMScanner())
	}
	if lint.Autoclose {
		t.Error("LLM scanner autoclose defaults to true, want false")
	}

	ok := []string{
		"overrides: {scanners/lint: {autoclose: false}}\n",
		"overrides: {scanners/cve: {autoclose: true}}\n",
		"overrides: {scanners/lint: {max_budget_usd: 2, every: 72h}}\n",
		"overrides: {scanners/lint: {every: 24h}}\n",
	}
	for _, y := range ok {
		mustLoad(t, withConfig(t, y))
	}
	bad := []struct{ name, yaml, key, msg string }{
		{"autoclose", "overrides: {scanners/lint: {autoclose: true}}\n", `overrides["scanners/lint"].autoclose`, "never closes an issue for absence"},
		{"every", "overrides: {scanners/lint: {every: 12h}}\n", `overrides["scanners/lint"].every`, "at least 24h"},
		{"budget", "overrides: {scanners/lint: {max_budget_usd: 0}}\n", `overrides["scanners/lint"].max_budget_usd`, "greater than 0"},
	}
	for _, tt := range bad {
		t.Run(tt.name, func(t *testing.T) {
			for _, e := range loadErrs(t, withConfig(t, tt.yaml)) {
				if e.Key == tt.key && strings.Contains(e.Msg, tt.msg) {
					return
				}
			}
			t.Errorf("no error on %s containing %q", tt.key, tt.msg)
		})
	}
}

func TestReadsHistory(t *testing.T) {
	fsys := baseFS()
	fsys[".ard/scanners/cve/history"] = &fstest.MapFile{Data: nil, Mode: 0o644}
	fsys[".ard/scanners/lint/history"] = &fstest.MapFile{Data: nil, Mode: 0o644} // LLM scanner: ignored
	fsys[".ard/triage/lead/history"] = &fstest.MapFile{Data: nil, Mode: 0o644}   // not a scanner: ignored
	res := mustLoad(t, fsys)
	got := map[string]bool{}
	for _, r := range res.Roles {
		got[string(r.Kind)+"/"+r.Name] = r.ReadsHistory()
	}
	for k, v := range got {
		if want := k == "scanner/cve"; v != want {
			t.Errorf("%s ReadsHistory = %v, want %v", k, v, want)
		}
	}
	if !got["scanner/cve"] {
		t.Errorf("scanner/cve with a history file must read history: %v", got)
	}
}

func TestReviewerAidDiscovery(t *testing.T) {
	fsys := baseFS()
	fsys[".ard/reviewers/eng-review/aid"] = &fstest.MapFile{Data: []byte("#!/bin/sh\n"), Mode: 0o755}
	res, err := LoadFS(fsys, "/repo")
	if err != nil {
		t.Fatal(err)
	}
	r, ok := res.Role(KindReviewer, "eng-review")
	if !ok || r.AidPath != ".ard/reviewers/eng-review/aid" || len(r.Extra) != 0 {
		t.Errorf("eng-review = %+v", r)
	}
	if sec, _ := res.Role(KindReviewer, "security-review"); sec.AidPath != "" {
		t.Errorf("security-review AidPath = %q, want none", sec.AidPath)
	}
	var buf bytes.Buffer
	if err := res.WriteYAML(&buf); err != nil || !strings.Contains(buf.String(), "aid: .ard/reviewers/eng-review/aid") {
		t.Error("the rendered config does not show the aid")
	}
}

func TestLoadLimits(t *testing.T) {
	d := mustLoad(t, baseFS()).Limits
	if d.StopWorkersPct != 75 || d.StopAllPct != 90 || d.WeeklyStopAllPct != 90 ||
		len(d.WeeklyStopWorkersPctByDay) != 7 || d.WeeklyStopWorkersPctByDay[0] != 20 || d.WeeklyStopWorkersPctByDay[6] != 85 {
		t.Errorf("default Limits = %+v", d)
	}
	got := mustLoad(t, withConfig(t, "limits:\n  stop_workers_pct: 60\n  weekly_stop_all_pct: 95\n  weekly_stop_workers_pct_by_day: [10, 10, 20, 30, 40, 95, 95]\n")).Limits
	if got.StopWorkersPct != 60 || got.StopAllPct != 90 || got.WeeklyStopAllPct != 95 || got.WeeklyStopWorkersPctByDay[5] != 95 {
		t.Errorf("custom Limits = %+v", got)
	}
}

func TestLoadLimitsRejects(t *testing.T) {
	tests := []struct{ name, yaml, key string }{
		{"six values", "limits: {weekly_stop_workers_pct_by_day: [1,2,3,4,5,6]}\n", "limits.weekly_stop_workers_pct_by_day"},
		{"eight values", "limits: {weekly_stop_workers_pct_by_day: [1,2,3,4,5,6,7,8]}\n", "limits.weekly_stop_workers_pct_by_day"},
		{"zero", "limits: {weekly_stop_workers_pct_by_day: [0,2,3,4,5,6,7]}\n", "limits.weekly_stop_workers_pct_by_day[0]"},
		{"101", "limits: {weekly_stop_all_pct: 100, weekly_stop_workers_pct_by_day: [1,2,3,4,5,6,101]}\n", "limits.weekly_stop_workers_pct_by_day[6]"},
		{"decreasing", "limits: {weekly_stop_workers_pct_by_day: [20,35,50,40,70,80,85]}\n", "limits.weekly_stop_workers_pct_by_day[3]"},
		{"above weekly stop-all", "limits: {weekly_stop_all_pct: 80}\n", "limits.weekly_stop_workers_pct_by_day[6]"},
		{"non-integer", "limits: {weekly_stop_workers_pct_by_day: [1.5,2,3,4,5,6,7]}\n", "limits.weekly_stop_workers_pct_by_day"},
		{"workers above all", "limits: {stop_workers_pct: 95}\n", "limits.stop_workers_pct"},
		{"unknown key", "limits: {bogus: 1}\n", "limits.bogus"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			errs := loadErrs(t, withConfig(t, tt.yaml))
			for _, e := range errs {
				if e.Key == tt.key {
					return
				}
			}
			t.Errorf("no error for key %s: %v", tt.key, errs)
		})
	}
}

func TestHostForbidden(t *testing.T) {
	only := func(a string) bool { return a == "kimi" }
	roles := []Role{
		{Kind: KindTriage, Name: "lead", Agent: "kimi"},
		{Kind: KindTriage, Name: "plain", Agent: "claude"},
		{Kind: KindTriage, Name: "boxed", Agent: "kimi", Dockerfile: ".ard/triage/boxed/Dockerfile"},
		{Kind: KindScanner, Name: "cve", Agent: "kimi", ScanPath: ".ard/scanners/cve/scan"}, // deterministic: trusted input
	}
	names := func(rs []Role) string {
		var n []string
		for _, r := range rs {
			n = append(n, r.Name)
		}
		return strings.Join(n, ",")
	}
	r := &Resolved{Executor: "local", Roles: roles}
	if got := names(r.HostForbidden(false, only)); got != "lead,cve" {
		t.Errorf("no image: %q", got)
	}
	// With an image, an untrusted-input role runs in Docker; a trusted-input one still runs on the host.
	if got := names(r.HostForbidden(true, only)); got != "cve" {
		t.Errorf("image: %q", got)
	}
	if err := r.HostForbiddenErr(false, only); err == nil || !strings.Contains(err.Error(), "role lead: agent kimi") {
		t.Errorf("err = %v", err)
	}
	r.Executor = "k8s"
	if got := r.HostForbidden(false, only); len(got) != 0 {
		t.Errorf("k8s: %v", got)
	}
	if err := r.HostForbiddenErr(false, nil); err != nil {
		t.Errorf("nil predicate: %v", err)
	}
}

func TestHostForbiddenErrK8sDockerOnly(t *testing.T) {
	only := func(a string) bool { return a == "kimi" }
	r := &Resolved{Executor: "k8s", Roles: []Role{{Name: "a", Agent: "kimi"}, {Name: "b", Agent: "claude"}}}
	err := r.HostForbiddenErr(true, only)
	if err == nil || !strings.Contains(err.Error(), "role a") || strings.Contains(err.Error(), "role b") {
		t.Fatalf("err = %v", err)
	}
	if len(r.HostForbidden(true, only)) != 0 {
		t.Error("HostForbidden lists k8s roles")
	}
}

func TestLoadDisplayTimezone(t *testing.T) {
	if got := mustLoad(t, withConfig(t, "max_pods: 3\n")).Display.Timezone; got != "" {
		t.Fatalf("default timezone = %q, want empty", got)
	}
	r := mustLoad(t, withConfig(t, "display: {timezone: Europe/Berlin}\n"))
	if r.Display.Timezone != "Europe/Berlin" {
		t.Fatalf("timezone = %q", r.Display.Timezone)
	}
	if d := r.render().Display; d.Timezone != "Europe/Berlin" {
		t.Fatalf("render display = %+v", d)
	}
}

func TestMirrorIntervalAndDeprecatedIssues(t *testing.T) {
	res := mustLoad(t, withConfig(t, "intervals: {mirror: 5s}\n"))
	if res.Intervals.Mirror != Duration(5*time.Second) {
		t.Errorf("mirror = %s, want 5s", res.Intervals.Mirror)
	}
	if res.IssuesIntervalDeprecated {
		t.Error("deprecated flag set without intervals.issues")
	}
	res = mustLoad(t, withConfig(t, "intervals: {issues: 10m}\n"))
	if !res.IssuesIntervalDeprecated || res.Intervals.Mirror != Duration(30*time.Second) {
		t.Errorf("deprecated=%v mirror=%s", res.IssuesIntervalDeprecated, res.Intervals.Mirror)
	}
}

func TestLoadUIOperator(t *testing.T) {
	if got := mustLoad(t, withConfig(t, "max_pods: 3\n")).UI; got.Operator != "on" || !got.OperatorOn() {
		t.Fatalf("default ui = %+v, want on", got)
	}
	r := mustLoad(t, withConfig(t, "ui: {operator: off}\n"))
	if r.UI.OperatorOn() || r.render().UI.Operator != "off" {
		t.Fatalf("ui = %+v", r.UI)
	}
}

func personaFS(t *testing.T, cfg string, files map[string]string) fstest.MapFS {
	t.Helper()
	fsys := withConfig(t, cfg)
	for n, d := range files {
		fsys[".ard/agents/"+n] = &fstest.MapFile{Data: []byte(d), Mode: 0o644}
	}
	return fsys
}

func TestLoadOperatorPersona(t *testing.T) {
	r := mustLoad(t, withConfig(t, "max_pods: 3\n"))
	if r.OperatorPersona || r.Persona != nil {
		t.Fatal("persona found without .ard/agents/main")
	}
	r = mustLoad(t, personaFS(t, "max_pods: 3\n", map[string]string{"main/prompt.txt": "x"}))
	if !r.OperatorPersona || r.Persona == nil || r.Persona.PromptPath != ".ard/agents/main/prompt.txt" || r.Persona.RulesPath != "" {
		t.Fatalf("Persona = %+v", r.Persona)
	}
	if len(r.Roles) != len(mustLoad(t, withConfig(t, "max_pods: 3\n")).Roles) {
		t.Error("persona changed Roles")
	}
	r = mustLoad(t, personaFS(t, "max_pods: 3\n", map[string]string{"main/prompt.txt": "x", "main/rules.md": "r", "main/notes/n.md": "n"}))
	if r.Persona.RulesPath != ".ard/agents/main/rules.md" || len(r.Persona.Extra) != 1 || r.Persona.Extra[0] != "notes/n.md" {
		t.Fatalf("Persona = %+v", r.Persona)
	}
}

func TestLoadOperatorPersonaErrors(t *testing.T) {
	for name, files := range map[string]map[string]string{
		"empty prompt":   {"main/prompt.txt": ""},
		"missing prompt": {"main/rules.md": "r"},
		"scan":           {"main/prompt.txt": "x", "main/scan": "#!/bin/sh"},
		"aid":            {"main/prompt.txt": "x", "main/aid": "#!/bin/sh"},
		"Dockerfile":     {"main/prompt.txt": "x", "main/Dockerfile": "FROM x"},
		"other dir":      {"main/prompt.txt": "x", "other/prompt.txt": "x"},
		"only other":     {"other/prompt.txt": "x"},
	} {
		t.Run(name, func(t *testing.T) {
			errs := loadErrs(t, personaFS(t, "max_pods: 3\n", files))
			if !strings.Contains(errs.Error(), ".ard/agents/") {
				t.Errorf("error lacks the path: %v", errs)
			}
		})
	}
}

func TestLoadOperatorPersonaOverrides(t *testing.T) {
	files := map[string]string{"main/prompt.txt": "x"}
	r := mustLoad(t, personaFS(t, "overrides:\n  agents/main: {model: opus, timeout: 5m, max_budget_usd: 2, budget_usd_per_day: 9}\n", files))
	p := r.Persona
	if p.Model != "opus" || p.Timeout != 5*time.Minute || p.MaxBudgetUSD != 2 || p.BudgetUSDPerDay != 9 {
		t.Fatalf("Persona = %+v", p)
	}
	if y := r.render().Persona; y == nil || y.Model != "opus" {
		t.Errorf("render persona = %+v", y)
	}
	p = mustLoad(t, personaFS(t, "overrides:\n  agents/main: {model: opus}\n", files)).Persona
	if p.Timeout != 0 || p.MaxBudgetUSD != 0 || p.BudgetUSDPerDay != 0 {
		t.Fatalf("unset keys not zero: %+v", p)
	}
	for _, k := range []string{"agent: claude", "network: true", "sidecar: x", "tokens_per_day: 5"} {
		errs := loadErrs(t, personaFS(t, "overrides:\n  agents/main: {"+k+"}\n", files))
		if !strings.Contains(errs.Error(), "agents/main") || !strings.Contains(errs.Error(), strings.SplitN(k, ":", 2)[0]) {
			t.Errorf("%s: %v", k, errs)
		}
	}
	if errs := loadErrs(t, personaFS(t, "overrides:\n  agents/main: {model: x}\n", nil)); !strings.Contains(errs.Error(), "no such role directory") {
		t.Errorf("no dir: %v", errs)
	}
	if errs := loadErrs(t, personaFS(t, "overrides:\n  agents/x: {model: x}\n", files)); !strings.Contains(errs.Error(), "agents/x") {
		t.Errorf("agents/x: %v", errs)
	}
}

func TestLoadOperatorWake(t *testing.T) {
	def := []string{"failure", "needs_human"}
	for _, tc := range []struct {
		name, yaml string
		want       []string
	}{
		{"omitted", "max_pods: 3\n", def},
		{"null", "operator:\n", def},
		{"null wake", "operator:\n  wake:\n", def},
		{"empty", "operator:\n  wake: []\n", []string{}},
		{"one", "operator:\n  wake: [failure]\n", []string{"failure"}},
		{"dups", "operator:\n  wake: [failure, failure, needs_human]\n", def},
	} {
		t.Run(tc.name, func(t *testing.T) {
			r := mustLoad(t, withConfig(t, tc.yaml))
			if !slices.Equal(r.Operator.Wake, tc.want) {
				t.Fatalf("wake = %#v, want %#v", r.Operator.Wake, tc.want)
			}
			if got := r.render().Operator.Wake; !slices.Equal(got, tc.want) {
				t.Fatalf("render wake = %#v", got)
			}
		})
	}
}

func TestLoadOperatorWakeErrors(t *testing.T) {
	for _, tc := range []struct{ yaml, key, msg string }{
		{"operator: on\n", "operator", "must be a mapping with wake"},
		{"operator: {budget: 1}\n", "operator.budget", "unknown key (want wake)"},
		{"operator:\n  wake: failure\n", "operator.wake", "must be a list of strings"},
		{"operator:\n  wake: [failure, retry]\n", "operator.wake[1]", `unknown value "retry" (want failure or needs_human)`},
	} {
		errs := loadErrs(t, withConfig(t, tc.yaml))
		if len(errs) != 1 || errs[0].Key != tc.key || errs[0].Msg != tc.msg {
			t.Errorf("%q: errs = %v, want %s: %s", tc.yaml, errs, tc.key, tc.msg)
		}
	}
}
