// Package config loads .ard/config.yaml and discovers the role directories
// under .ard/{scanners,triage,workers,reviewers}/ into one immutable
// Resolved value. Every other package consumes only Resolved; none parses
// YAML or walks the role directories itself. The package is pure: fs.FS in,
// values out.
package config

import (
	"errors"
	"fmt"
	"sort"
	"strings"
	"time"

	"github.com/bmatcuk/doublestar/v4"

	"github.com/albertcbrown/ard/internal/keymap"
)

// Kind is the type of a role directory.
type Kind string

// KindScanner, KindTriage, KindWorker and KindReviewer are the role kinds; each names a directory under .ard/ (see kindDir).
const (
	KindScanner  Kind = "scanner"
	KindTriage   Kind = "triage"
	KindWorker   Kind = "worker"
	KindReviewer Kind = "reviewer"
)

// kindDir maps each kind to its directory under .ard/.
var kindDir = map[Kind]string{
	KindScanner:  "scanners",
	KindTriage:   "triage",
	KindWorker:   "workers",
	KindReviewer: "reviewers",
}

// kindOrder is the canonical kind order: discovery and Resolved.Roles sort
// by kind first, then by name.
var kindOrder = []Kind{KindScanner, KindTriage, KindWorker, KindReviewer}

// Intervals holds the poll interval of every loop. Durations under one
// minute are rejected; the Reaper alone runs faster and is not
// configurable.
type Intervals struct {
	Scanners  Duration // default 4h
	Triage    Duration // default 1m
	Workers   Duration // default 5m
	Reviewers Duration // default 5m
	Merger    Duration // default 5m
	PRWatch   Duration // default 5m
	// Approvals is the approval watch poll: one cheap search that wakes the
	// loop owning an approved or unblocked item (#406); default 1m.
	Approvals Duration
	// Mirror is the issue mirror's delta poll; default 30s, at least 5s.
	Mirror Duration
}

// NeedsHuman is triage.needs_human: when the triage engineer's size, risk or
// areas match a rule, the gate ends the issue needs-human. An empty field
// turns that rule off.
type NeedsHuman struct {
	MinSize string   // S, M, L or XL: this size or larger escalates
	MinRisk string   // low, medium or high: this risk or higher escalates
	Areas   []string // any listed area escalates
}

// Any reports whether any rule is set.
func (n NeedsHuman) Any() bool { return n.MinSize != "" || n.MinRisk != "" || len(n.Areas) > 0 }

// Merge configures the merger loop beyond merge.protected_paths.
type Merge struct {
	// QueueDepth is how many PRs at the front of the merge queue the merger
	// updates and runs CI for together (merge.queue_depth); default 1, at
	// least 1. PRs still merge strictly in queue order.
	QueueDepth int
	// DeprecatedQueueKey is set when QueueDepth came from the deprecated
	// merge.max_updates_per_tick alias.
	DeprecatedQueueKey bool
	// HeadTimeout is how long the head may wait for pending checks before it
	// goes to the back of its priority level (merge.head_timeout); default
	// 30m, at least 5m.
	HeadTimeout Duration
	// Update is when the merger merges main into a queued PR
	// (merge.update): MergeUpdateOnConflict (default) only on a conflict or
	// when its checks are red while it is behind main; MergeUpdateAlways
	// whenever it is behind main.
	Update string
}

// merge.update values.
const (
	MergeUpdateOnConflict = "on_conflict"
	MergeUpdateAlways     = "always"
)

// Display holds presentation settings.
type Display struct {
	// Timezone is an IANA name (display.timezone); empty when unset. The
	// display zone resolves as ARD_TIMEZONE, this, the system zone, UTC.
	Timezone string
}

// UI holds command center settings.
type UI struct {
	// Operator is ui.operator, "on" or "off"; the default is "on".
	Operator string
}

// Operator holds the operator settings other than ui.operator.
type Operator struct {
	// Wake is operator.wake: which of "failure" and "needs_human" mark a feed
	// record as waking the operator. Nothing wakes an agent yet.
	Wake []string
}

// OperatorOn reports whether the operator pane is enabled.
func (u UI) OperatorOn() bool { return u.Operator != "off" }

// PRWatch configures the PR watch loop (#267).
type PRWatch struct {
	// PendingTimeout is how long required checks may stay pending on one head
	// before a notice is posted; default 2h, at least intervals.prwatch, at most 7d.
	PendingTimeout Duration
}

// Stale configures the built-in stale-issue closer (#25); the schema lives
// here so config files can carry it before that issue lands.
type Stale struct {
	InactiveFor Duration // default 30d
	SuppressFor Duration // default 90d
}

// Redact configures optional extra passes of the close-out secret scan.
type Redact struct {
	Gitleaks Gitleaks
}

// Gitleaks configures the optional, fail-closed gitleaks pass.
type Gitleaks struct {
	Enabled bool   // default false
	Path    string // default "gitleaks"; absolute path or a name on PATH

	// BlockAutocloseWhenMissing: default false. When gitleaks is enabled but
	// cannot run, also stop scanner autoclose for that run.
	BlockAutocloseWhenMissing bool
}

// Route says where a scanner's issues go.
type Route string

// RoutePending, RouteNone and RouteNeedsHuman are the values a scanner's route can take: the pending queue, no one, or straight to a human.
const (
	RoutePending    Route = "pending"
	RouteNone       Route = "none"
	RouteNeedsHuman Route = "needs-human"
)

// IntakeMode says which human-filed issues may enter triage (decided, #2).
type IntakeMode string

const (
	IntakeAll   IntakeMode = "all"   // every human-filed issue
	IntakeLabel IntakeMode = "label" // only issues an authorised actor labelled
)

// Intake is the intake setting. Label is "" unless config.yaml sets it; ""
// means the lead's request label (ard:pending), which this package cannot
// spell because package labels owns every ard: literal. Consumers resolve it
// with intake.Label; nothing else reads Label directly.
type Intake struct {
	Mode  IntakeMode // default IntakeLabel
	Label string     // label mode only; "" = the lead's request label
}

// Sidecar is a read-only companion repo mounted into a role's job.
type Sidecar struct {
	Repo string // "owner/name"
	Ref  string // branch, tag or full 40-hex SHA; sidecars default "main"; roles_repo empty = remote HEAD
}

// When gates a reviewer: a nil When means the reviewer runs on every PR.
// See Matches for the semantics.
type When struct {
	Paths  []string // run only when the diff touches one of these paths
	Triage []string // run only when one of these triage roles ran
}

// Role is one discovered role directory plus its resolved settings.
type Role struct {
	Kind Kind
	Name string
	Dir  string // ".ard/<type>/<name>", repo-relative slash form

	PromptPath string // Dir + "/prompt.txt"; "" for a deterministic scanner
	ScanPath   string // Dir + "/scan"; "" for LLM roles
	AidPath    string // Dir + "/aid"; reviewers only, "" = none
	Dockerfile string // Dir + "/Dockerfile"; "" => default ard-agent image
	// NeedsAgentImage: a FROM in the Dockerfile uses the plain AGENT_IMAGE
	// build arg, so the build needs an agent image (ARD_AGENT_IMAGE).
	NeedsAgentImage bool
	Extra           []string // other files, relative to Dir, sorted, mounted read-only

	Agent   string        // role > global
	Model   string        // optional
	Timeout time.Duration // default 30m
	Sidecar string        // key in Resolved.Sidecars; "" = none
	Network bool          // default true; false is enforced for the worker test step in Docker, advisory elsewhere

	// Scanner only.
	Every     time.Duration // default Intervals.Scanners
	MaxOpen   int           // default 5; 0 is never valid
	GroupSize int           // default 10; 0 is never valid
	Autoclose bool          // default true iff ScanPath != ""
	// Exclude lists directories an executable scanner skips (SCAN_EXCLUDE).
	// nil = unset (the scanner uses its defaults); non-nil empty = exclude nothing.
	Exclude []string
	Route   Route // default pending for executable scanners, none for LLM scanners

	// Triage only: hold this role's request until these triage roles, if
	// requested, are done. Ordering is owned by #15.
	After []string
	// PlanSection is the plan.md "## " heading this role may write (#130): the
	// starter role's built-in section or a plan_section override; "" = none.
	PlanSection string

	// Worker only.
	Tests           string   // default "make test"
	MaxTestFixes    int      // default 2; 0 is never valid
	MaxReviewRounds int      // default 3
	Reviewers       []string // reviewer role names
	// Diff guard thresholds on the PR's changed lines: above DiffWarnLines the
	// PR proceeds with a "large change" note; above DiffMaxLines it is held
	// for a human. Both at least 1, DiffWarnLines <= DiffMaxLines.
	DiffWarnLines int // default 2000
	DiffMaxLines  int // default 3000
	// SizeBudget overrides the per-issue diff budget by planned size (keys
	// "S", "M", "L"; each at least 1 and at most DiffMaxLines). Unset sizes
	// use 200 (S), 800 (M) and DiffMaxLines (L, XL or no size).
	SizeBudget map[string]int

	// Reviewer only; nil = always.
	When *When

	// Budget caps (#8): zero means unset — the job cap falls back to
	// Resolved.MaxBudgetUSD and the daily cap to Resolved.BudgetUSDPerDay.
	MaxBudgetUSD    float64
	BudgetUSDPerDay float64
	// TokensPerDay is the role's own daily token cap; 0 means unset.
	TokensPerDay int64
}

// ReadsUntrusted reports whether the role's job reads untrusted input (issue
// bodies, comments, PR text, diffs): every triage, worker and reviewer role,
// and an LLM scanner. Only a deterministic scanner (an executable `scan`)
// does not. A scanner without ScanPath counts as LLM, so the check fails closed.
func (r Role) ReadsUntrusted() bool { return r.Kind != KindScanner || r.LLMScanner() }

// ReadsHistory reports whether the role's job gets a read-only mount of the
// repository's git history: a deterministic scanner whose directory holds a
// file named history. Only the role directory (a reviewed path) can grant it;
// there is no config key, so an override cannot.
func (r Role) ReadsHistory() bool {
	if r.Kind != KindScanner || r.ScanPath == "" {
		return false
	}
	for _, e := range r.Extra {
		if e == "history" {
			return true
		}
	}
	return false
}

// LLMScanner reports whether the role is a scanner run by an agent from
// prompt.txt rather than by a scan executable.
func (r Role) LLMScanner() bool { return r.Kind == KindScanner && r.ScanPath == "" }

// Resolved is the fully merged configuration: built-in defaults, then the
// global config, then per-role overrides.
type Resolved struct {
	// Skipped holds roles moved out of Roles because they cannot run on this
	// host (see WithoutAgentImageRoles). Only a filtered copy sets it.
	Skipped []Role

	// IssuesIntervalDeprecated is set when the config still carries the
	// deprecated intervals.issues key; it is accepted and ignored.
	IssuesIntervalDeprecated bool
	Repo                     string // repo root: a working tree, or the snapshot directory of SHA
	// SHA is the commit the config and role directories were read from; empty
	// when loaded from a working tree. Job builders (#29, #33, #35, #37) use
	// Ref = SHA and resolve Role.Dir, Role.Dockerfile and Role.PromptPath
	// against Repo. The loader's caller sets it right after loading; Resolved
	// is read-only after that.
	SHA string

	// Keyboard is the effective key map: defaults, then the repo's keyboard:
	// block, then .ard/config.local.yaml. Never nil after a load.
	Keyboard  *keymap.KeyMap
	localKeys keyOverrides // the local file's keyboard: overrides, for KeySource
	repoKeys  keyOverrides // the repo's keyboard: overrides, kept for ApplyLocalKeyboard

	MaxPods         int     // job slots shared by every loop; default 3
	Executor        string  // "local" or "k8s"
	Agent           string  // default agent CLI
	RequireApproval bool    // default true
	BudgetUSDPerDay float64 // whole-repo daily cap; default 50
	MaxBudgetUSD    float64 // default per-job cap; default 5
	TokensPerDay    int64   // default per-role daily token cap; 0 = no token cap
	GlobalMaxOpen   int     // open scanner issues across all scanners; default 30
	Paused          bool

	Intervals        Intervals
	Limits           Limits
	Intake           Intake
	ProtectedPaths   []string // merge.protected_paths: "dir/" = directory prefix, else doublestar glob; see Protected
	Merge            Merge
	TriageNeedsHuman NeedsHuman // triage.needs_human; zero = rules off
	Stale            Stale
	PRWatch          PRWatch
	Display          Display
	UI               UI
	Operator         Operator
	// OperatorPersona is true when .ard/agents/main is a directory in the loaded tree.
	OperatorPersona bool
	// Persona is the operator persona read from .ard/agents/main; nil when
	// the directory is absent. It is not a Role: nothing runs it yet.
	Persona   *Persona
	Redact    Redact
	Sidecars  map[string]Sidecar
	RolesRepo *Sidecar // roles_repo: shared role directories; nil = none
	RolesSHA  string   // commit of RolesRepo merged into the snapshot; set by configsrc
	Roles     []Role   // sorted by Kind then Name
}

// Role returns the role of the given kind and name.
func (r *Resolved) Role(k Kind, name string) (Role, bool) {
	for _, role := range r.Roles {
		if role.Kind == k && role.Name == name {
			return role, true
		}
	}
	return Role{}, false
}

// RoleBudgetUSDPerDay is the role's own daily cap in USD. set is false when
// the role has no override (an override of 0 or less counts as unset); then
// only the repo-wide Resolved.BudgetUSDPerDay applies to it.
func (r *Resolved) RoleBudgetUSDPerDay(role Role) (cap float64, set bool) {
	if role.BudgetUSDPerDay > 0 {
		return role.BudgetUSDPerDay, true
	}
	return 0, false
}

// RoleTokensPerDay is the role's daily token cap: its own value, else the
// repo-wide Resolved.TokensPerDay. set is false when neither is set (no cap).
func (r *Resolved) RoleTokensPerDay(role Role) (cap int64, set bool) {
	if role.TokensPerDay > 0 {
		return role.TokensPerDay, true
	}
	if r.TokensPerDay > 0 {
		return r.TokensPerDay, true
	}
	return 0, false
}

// HostUntrusted returns the roles that read untrusted input and have no
// Dockerfile, so the local executor runs them as a host subprocess under the
// controller's uid. Canonical order (kind, then name). It returns nothing
// when Executor is "k8s", where host mode does not exist.
func (r *Resolved) HostUntrusted() []Role { return r.HostUntrustedWith(false) }

// HostUntrustedWith is HostUntrusted for a host that sets ARD_AGENT_IMAGE:
// every role that reads untrusted input then runs under Docker (its own
// Dockerfile, or the default agent image), so none runs on the host.
func (r *Resolved) HostUntrustedWith(agentImage bool) []Role {
	if r.Executor == "k8s" || agentImage {
		return nil
	}
	var out []Role
	for _, role := range r.Roles {
		if role.ReadsUntrusted() && role.Dockerfile == "" {
			out = append(out, role)
		}
	}
	return out
}

// HostForbidden returns the roles whose agent runs only in a container
// (dockerOnly reports it by agent name) but which the local executor would run
// on the host: no Dockerfile and either no ARD_AGENT_IMAGE (agentImage) or a
// role that reads no untrusted input (Prepare runs those on the host even
// with an agent image). Canonical order. Nothing when Executor is "k8s",
// where every job runs in a pod.
func (r *Resolved) HostForbidden(agentImage bool, dockerOnly func(agent string) bool) []Role {
	if r.Executor == "k8s" || dockerOnly == nil {
		return nil
	}
	var out []Role
	for _, role := range r.Roles {
		if dockerOnly(role.Agent) && role.Dockerfile == "" && (!agentImage || !role.ReadsUntrusted()) {
			out = append(out, role)
		}
	}
	return out
}

// HostForbiddenErr joins one error per HostForbidden role, or returns nil. On
// executor k8s it also rejects every Docker-only role (see below).
func (r *Resolved) HostForbiddenErr(agentImage bool, dockerOnly func(agent string) bool) error {
	var errs []error
	if r.Executor == "k8s" && dockerOnly != nil {
		// The k8s Secret forwarding list carries only claude's credential
		// names, so such a role's jobs would all fail at Start. Fail early.
		for _, role := range r.Roles {
			if dockerOnly(role.Agent) {
				errs = append(errs, fmt.Errorf("role %s: agent %s is not supported on executor k8s: its credential is not forwarded to job pods", role.Name, role.Agent))
			}
		}
	}
	for _, role := range r.HostForbidden(agentImage, dockerOnly) {
		errs = append(errs, fmt.Errorf("role %s: agent %s runs only in a container: add a Dockerfile or set ARD_AGENT_IMAGE", role.Name, role.Agent))
	}
	return errors.Join(errs...)
}

// SidecarFor returns the sidecar the role mounts; ok is false when it has none.
// Loops set executor.Sidecar.Name from role.Sidecar so errors name the key.
func (r *Resolved) SidecarFor(role Role) (sc Sidecar, ok bool) {
	if role.Sidecar == "" {
		return Sidecar{}, false
	}
	sc, ok = r.Sidecars[role.Sidecar]
	return sc, ok
}

// RolesOf returns every role of the given kind, in canonical order.
func (r *Resolved) RolesOf(k Kind) []Role {
	var out []Role
	for _, role := range r.Roles {
		if role.Kind == k {
			out = append(out, role)
		}
	}
	return out
}

// sortRoles orders roles by kind (kindOrder) then name.
func sortRoles(roles []Role) {
	sort.Slice(roles, func(i, j int) bool {
		if roles[i].Kind != roles[j].Kind {
			return kindRank(roles[i].Kind) < kindRank(roles[j].Kind)
		}
		return roles[i].Name < roles[j].Name
	})
}

func kindRank(k Kind) int {
	for i, kk := range kindOrder {
		if kk == k {
			return i
		}
	}
	return len(kindOrder)
}

// Matches reports whether the reviewer runs: a nil When always does;
// otherwise it does when any changed path matches any Paths entry, or any
// Triage role has run (triageRan). Matching is case-sensitive and anchored at
// the repo root. An entry ending in "/" is a directory, matched on a segment
// boundary; any other entry is a doublestar glob where "*" stays within a
// segment and "**" crosses them ("**/go.mod" matches a root go.mod, while a
// slash-free glob such as "go.mod" matches only at the root). A nil changed
// means the changed paths are unknown: a rule with Paths then matches (fail
// open); an empty non-nil slice means nothing changed.
func (w *When) Matches(changed []string, triageRan func(role string) bool) bool {
	if w == nil {
		return true
	}
	if changed == nil && len(w.Paths) > 0 {
		return true
	}
	for _, e := range w.Paths {
		for _, p := range changed {
			if matchWhen(e, p) {
				return true
			}
		}
	}
	if triageRan != nil {
		for _, t := range w.Triage {
			if triageRan(t) {
				return true
			}
		}
	}
	return false
}

func matchWhen(entry, p string) bool {
	if strings.HasSuffix(entry, "/") {
		return strings.HasPrefix(p, entry) || p == strings.TrimSuffix(entry, "/")
	}
	m, err := doublestar.Match(entry, p)
	if err != nil {
		// A malformed pattern (Load rejects them, so only a hand-built When
		// reaches this) fails closed: it matches nothing.
		return false
	}
	return m
}

// Persona is the operator persona in .ard/agents/main. It is config that is
// loaded and validated with the roles, but it is not a role kind: it gets no
// role defaults, so an unset override stays zero.
type Persona struct {
	Dir        string   // ".ard/agents/main"
	PromptPath string   // Dir + "/prompt.txt"
	RulesPath  string   // Dir + "/rules.md"; "" when absent
	Extra      []string // other files, relative to Dir, sorted

	Model           string
	Timeout         time.Duration
	MaxBudgetUSD    float64
	BudgetUSDPerDay float64
}

// AgentImageUnrunnable returns the roles whose Dockerfile needs an agent image
// while none is set (agentImage false), in canonical order. Nothing on k8s,
// which defaults the agent base when it builds role images.
func (r *Resolved) AgentImageUnrunnable(agentImage bool) []Role {
	if r.Executor == "k8s" || agentImage {
		return nil
	}
	var out []Role
	for _, role := range r.Roles {
		if role.NeedsAgentImage {
			out = append(out, role)
		}
	}
	sortRoles(out)
	return out
}

// WithoutAgentImageRoles returns r itself when no role is unrunnable, else a
// copy with those roles moved from Roles to Skipped. It never mutates r.
func (r *Resolved) WithoutAgentImageRoles(agentImage bool) *Resolved {
	bad := r.AgentImageUnrunnable(agentImage)
	if len(bad) == 0 {
		return r
	}
	skip := map[string]bool{}
	for _, b := range bad {
		skip[string(b.Kind)+"/"+b.Name] = true
	}
	cp := *r
	cp.Roles = nil
	for _, role := range r.Roles {
		if !skip[string(role.Kind)+"/"+role.Name] {
			cp.Roles = append(cp.Roles, role)
		}
	}
	cp.Skipped = bad
	return &cp
}
