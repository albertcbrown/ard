// Package budget enforces the daily dollar and token caps at the pool's claim
// gate. A job must pass both checks; the token rule is in tokens.go.
//
// The day is the local day in the display zone (timefmt). A candidate is refused when spent >= cap, for its
// role's own cap (budget_usd_per_day on the role) or the repo cap. Steps that
// reported no cost count as $0 and their number is shown. Reviewers get no
// exemption; deterministic scanners cost nothing and are exempt. A job that
// already holds a slot is never touched: the gate only sees new candidates.
// A state read failure denies (fails closed).
package budget

import (
	"context"
	"fmt"
	"github.com/albertcbrown/ard/internal/timefmt"
	"log/slog"
	"sync"
	"time"

	"github.com/albertcbrown/ard/internal/config"
	"github.com/albertcbrown/ard/internal/pool"
	"github.com/albertcbrown/ard/internal/state"
)

// SpendReader reads today's spend; *state.Store satisfies it.
type SpendReader interface {
	SpendSince(ctx context.Context, dayStart time.Time) (map[state.RoleKey]state.Spend, state.Spend, error)
}

// Gate is the pool's Options.Budget hook.
type Gate struct {
	store  SpendReader
	tokens TokenReader // nil: token caps are not wired
	cfg    func() *config.Resolved
	now    func() time.Time
	log    *slog.Logger
	ovr    *Override // nil: no runtime override

	mu     sync.Mutex
	day    time.Time       // display-zone day start the logged map belongs to
	logged map[string]bool // caps already logged on day
}

// New builds a Gate. cfg returns the latest config (nil: nothing is capped);
// now nil means time.Now; log nil means slog.Default.
func New(store SpendReader, cfg func() *config.Resolved, now func() time.Time, log *slog.Logger) *Gate {
	if now == nil {
		now = time.Now
	}
	if log == nil {
		log = slog.Default()
	}
	return &Gate{store: store, cfg: cfg, now: now, log: log, logged: map[string]bool{}}
}

// SetOverride wires the runtime repo-cap override; nil removes it.
func (g *Gate) SetOverride(o *Override) { g.ovr = o }

func (g *Gate) repoCap(cfg *config.Resolved) float64 {
	return g.ovr.Effective(cfg.BudgetUSDPerDay, g.now())
}

// EffectiveRepoCap returns the repo cap in force, the configured cap and
// whether a runtime override is active. All zero without a config.
func (g *Gate) EffectiveRepoCap() (eff, cfgCap float64, override bool) {
	cfg := g.cfg()
	if cfg == nil {
		return 0, 0, false
	}
	eff, override = g.ovr.Active(cfg.BudgetUSDPerDay, g.now())
	return eff, cfg.BudgetUSDPerDay, override
}

func kindOf(c pool.Class) (config.Kind, string, bool) {
	switch c {
	case pool.ClassScanner:
		return config.KindScanner, c.String(), true
	case pool.ClassTriage:
		return config.KindTriage, c.String(), true
	case pool.ClassWorker:
		return config.KindWorker, c.String(), true
	case pool.ClassReview:
		return config.KindReviewer, c.String(), true
	}
	return "", "", false
}

// Denied reports whether a cap forbids starting c, and why.
func (g *Gate) Denied(c pool.Candidate) (bool, string) {
	kind, stage, ok := kindOf(c.Class)
	if !ok {
		return false, ""
	}
	cfg := g.cfg()
	if cfg == nil {
		return false, ""
	}
	role, ok := cfg.Role(kind, c.Role)
	if !ok || (kind == config.KindScanner && role.ScanPath != "") {
		return false, ""
	}
	dayStart := zoneDayStart(g.now())
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	per, repo, err := g.store.SpendSince(ctx, dayStart)
	if err != nil {
		g.log.Error("budget.read_failed", "error", err)
		return true, "budget: spend unreadable, failing closed"
	}
	if rc := g.repoCap(cfg); rc > 0 && repo.USD >= rc {
		return true, g.capped(dayStart, "repo", "", repo, rc)
	}
	if limit, set := cfg.RoleBudgetUSDPerDay(role); set {
		sp := per[state.RoleKey{Stage: stage, Role: c.Role}]
		if sp.USD >= limit {
			return true, g.capped(dayStart, "role", stage+"/"+c.Role, sp, limit)
		}
	}
	return g.tokenDenied(ctx, cfg, role, stage, dayStart)
}

// capped builds the reason and logs budget.capped once per cap and day.
func (g *Gate) capped(dayStart time.Time, scope, role string, sp state.Spend, limit float64) string {
	reason := fmt.Sprintf("%s daily budget reached: $%.2f of $%.2f spent today (%s)", scope, sp.USD, limit, zoneAbbr(dayStart))
	if sp.Unpriced > 0 {
		reason += fmt.Sprintf(", %d unpriced steps counted as $0", sp.Unpriced)
	}
	g.mu.Lock()
	if !g.day.Equal(dayStart) {
		g.day, g.logged = dayStart, map[string]bool{}
	}
	key := scope + "|" + role
	first := !g.logged[key]
	g.logged[key] = true
	g.mu.Unlock()
	if first {
		g.log.Warn("budget.capped", "scope", scope, "role", role, "spent_usd", sp.USD, "cap_usd", limit, "unpriced", sp.Unpriced)
	}
	return reason
}

// zoneDayStart is local midnight of t's day in the display zone: the one day
// rule of the gate and the notice loop. A DST day is 23 or 25 hours long.
func zoneDayStart(t time.Time) time.Time {
	return timefmt.Current().DayStart(t)
}

// zoneAbbr is the display zone abbreviation at t, for budget texts.
func zoneAbbr(t time.Time) string { return timefmt.Current().Abbr(t) }

// Cap is one reached cap. Scope is "repo" or "role"; Stage and Role are empty
// for the repo cap.
type Cap struct {
	Scope, Stage, Role string
	Spent              state.Spend
	Limit              float64
}

// Capped returns every cap reached today (repo first, then roles in config
// order) and the display-zone day start. It applies the rules of Denied, logs nothing.
func (g *Gate) Capped(ctx context.Context) ([]Cap, time.Time, error) {
	dayStart := zoneDayStart(g.now())
	cfg := g.cfg()
	if cfg == nil {
		return nil, dayStart, nil
	}
	per, repo, err := g.store.SpendSince(ctx, dayStart)
	if err != nil {
		return nil, dayStart, err
	}
	var out []Cap
	if rc := g.repoCap(cfg); rc > 0 && repo.USD >= rc {
		out = append(out, Cap{Scope: "repo", Spent: repo, Limit: rc})
	}
	stages := map[config.Kind]string{config.KindScanner: "scanner", config.KindTriage: "triage", config.KindWorker: "worker", config.KindReviewer: "review"}
	for _, role := range cfg.Roles {
		if role.Kind == config.KindScanner && role.ScanPath != "" {
			continue
		}
		stage, ok := stages[role.Kind]
		if !ok {
			continue
		}
		if limit, set := cfg.RoleBudgetUSDPerDay(role); set {
			sp := per[state.RoleKey{Stage: stage, Role: role.Name}]
			if sp.USD >= limit {
				out = append(out, Cap{Scope: "role", Stage: stage, Role: role.Name, Spent: sp, Limit: limit})
			}
		}
	}
	return out, dayStart, nil
}
