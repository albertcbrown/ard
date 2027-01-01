package snapshot

import (
	"strconv"
	"strings"
	"time"

	"github.com/albertcbrown/ard/internal/config"
	"github.com/albertcbrown/ard/internal/controller"
)

// Executor modes in Config.ExecutorMode.
const (
	ModeDocker = "docker" // jobs run under Docker with an agent image
	ModeHost   = "host"   // roles without a Dockerfile run as host subprocesses
	ModeK8s    = "k8s"    // jobs run in pods
)

// HostFix is how to leave host mode.
const HostFix = "set ARD_AGENT_IMAGE to run jobs in Docker"

// Config is a plain, read-only view of how this `ard serve` is set up, for
// the command center's config screen and its host badge. It holds no secret:
// credential variables appear by name only. Strings are raw; the UI cleans
// them.
type Config struct {
	Loaded bool // Info or a loaded config supplied this view

	Repo, Version, Revision, ConfigPath string
	DryRun                              bool

	ExecutorMode            string // ModeDocker, ModeHost or ModeK8s; "" when unknown
	AgentImage, AgentDigest string
	// HostUntrusted is true while agent jobs run on the host without a
	// container; HostReach says what such a job can reach and HostFix how to
	// change it.
	HostUntrusted bool
	HostReach     []string
	HostFix       string

	// AuthMode is the ARD_AGENT_AUTH mode (oauth, apikey or auto) and AuthInUse
	// the NAME of the credential variable in use ("" when none). Never values.
	AuthMode, AuthInUse string

	PauseFile        string
	PauseFilePresent bool

	MaxPods, MaxPodsConfig int
	MaxPodsOverride        bool

	// BudgetCap is the effective repo daily cap in USD, BudgetCapConfig the
	// configured one; BudgetOverride marks a runtime override.
	BudgetCap, BudgetCapConfig float64
	BudgetOverride             bool

	Intervals []NamedDuration
	Scanners  []ScannerConfig
	Limits    []LimitThreshold
	Stages    []StageRoles
	// Skipped lists the roles left out because their Dockerfile needs an
	// agent image and none is set; sorted by kind then name.
	Skipped []SkippedRole
}

// SkippedRole is a role ard serve skips (reason agent_image_required).
// Dir is "<plural kind>/<name>".
type SkippedRole struct {
	Kind, Name, Dir string
}

// NamedDuration is one loop interval.
type NamedDuration struct {
	Name string
	D    time.Duration
}

// ScannerConfig is one scanner's schedule.
type ScannerConfig struct {
	Name    string
	Every   time.Duration
	MaxOpen int
}

// LimitThreshold is one configured usage threshold, in percent.
type LimitThreshold struct {
	Name string
	Pct  string
}

// StageRoles lists the roles of one stage.
type StageRoles struct {
	Stage string
	Roles []RoleView
}

// RoleView is one role with its agent CLI and model. Host is true when the
// role runs as a host subprocess (no Dockerfile and no container for it).
type RoleView struct {
	Name, Agent, Model string
	Host               bool
}

// configView builds the Config: the static Info, then the fields derived
// from the loaded config, the pool and the pause states.
func (t *Taker) configView(snap *Snapshot, cfg *config.Resolved, hostSeen bool) Config {
	var c Config
	if t.s.Info != nil {
		c = t.s.Info()
		c.Loaded = true
	}
	if cfg != nil {
		c.Loaded = true
		for _, r := range cfg.Skipped {
			c.Skipped = append(c.Skipped, SkippedRole{Kind: string(r.Kind), Name: r.Name, Dir: strings.TrimPrefix(r.Dir, ".ard/")})
		}
		if cfg.Executor == "k8s" {
			c.ExecutorMode = ModeK8s
		}
		c.MaxPodsConfig = cfg.MaxPods
		iv := cfg.Intervals
		c.Intervals = []NamedDuration{
			{"scanners", time.Duration(iv.Scanners)}, {"triage", time.Duration(iv.Triage)},
			{"workers", time.Duration(iv.Workers)}, {"reviewers", time.Duration(iv.Reviewers)},
			{"merger", time.Duration(iv.Merger)}, {"prwatch", time.Duration(iv.PRWatch)},
			{"approvals", time.Duration(iv.Approvals)}, {"mirror", time.Duration(iv.Mirror)},
		}
		l := cfg.Limits
		c.Limits = []LimitThreshold{
			{"stop workers (5h)", pct(l.StopWorkersPct)}, {"stop all (5h)", pct(l.StopAllPct)},
			{"stop all (weekly)", pct(l.WeeklyStopAllPct)},
		}
		if len(l.WeeklyStopWorkersPctByDay) > 0 {
			s := ""
			for i, p := range l.WeeklyStopWorkersPctByDay {
				if i > 0 {
					s += "/"
				}
				s += pct(p)
			}
			c.Limits = append(c.Limits, LimitThreshold{"stop workers (weekly, by day)", s})
		}
		for _, r := range cfg.Roles {
			host := cfg.Executor != "k8s" && r.Dockerfile == "" && (c.ExecutorMode == ModeHost || !r.ReadsUntrusted())
			agent := r.Agent
			if agent == "" {
				agent = cfg.Agent
			}
			if n := len(c.Stages); n == 0 || c.Stages[n-1].Stage != string(r.Kind) {
				c.Stages = append(c.Stages, StageRoles{Stage: string(r.Kind)})
			}
			st := &c.Stages[len(c.Stages)-1]
			st.Roles = append(st.Roles, RoleView{Name: r.Name, Agent: agent, Model: r.Model, Host: host})
			if r.Kind == config.KindScanner {
				c.Scanners = append(c.Scanners, ScannerConfig{Name: r.Name, Every: r.Every, MaxOpen: r.MaxOpen})
			}
		}
	}
	c.MaxPods, c.MaxPodsOverride = snap.Pool.Max, snap.Pool.Override
	c.BudgetCap, c.BudgetCapConfig, c.BudgetOverride = snap.Spend.RepoCap, snap.Spend.RepoCapConfig, snap.Spend.RepoCapOverride
	if c.MaxPodsConfig == 0 {
		c.MaxPodsConfig = snap.Pool.ConfigMax
	}
	for _, p := range snap.Pause {
		if p.Reason == controller.ReasonPauseFile {
			c.PauseFilePresent = true
		}
	}
	c.HostUntrusted = c.ExecutorMode == ModeHost || (hostSeen && c.ExecutorMode != ModeK8s && c.ExecutorMode != ModeDocker)
	if c.HostUntrusted {
		c.HostFix = HostFix
	}
	return c
}

func pct(n int) string { return strconv.Itoa(n) + "%" }
