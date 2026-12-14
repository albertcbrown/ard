package budget

import (
	"log/slog"
	"math"
	"sync"
	"time"
)

// OverrideStep is how far one key press moves the repo daily cap.
const OverrideStep = 10.0

// Override is the operator's runtime repo spend cap for today. It lives in
// memory only; .ard/config.yaml is never written. It holds until
// budget_usd_per_day on origin/main differs from the value it was set
// against, or the display-zone day ends, and then it clears.
type Override struct {
	mu   sync.Mutex
	log  *slog.Logger
	usd  float64   // 0 = none
	base float64   // config cap when the override was set
	day  time.Time // display-zone day start the override was set on
}

// SetLog sets the logger of override events.
func (o *Override) SetLog(l *slog.Logger) {
	o.mu.Lock()
	o.log = l
	o.mu.Unlock()
}

// NewOverride returns an empty override; log may be nil.
func NewOverride(log *slog.Logger) *Override { return &Override{log: log} }

// Ceiling is the highest cap an override may set: twice the configured cap.
func Ceiling(cfgCap float64) float64 { return 2 * cfgCap }

// Floor is the lowest cap an override may set: $10 (never above the
// ceiling). A cap of 0 would mean no cap, so it is never reachable. Lowering
// below today's spend is allowed: it only stops new jobs.
func Floor(cfgCap float64) float64 { return math.Min(OverrideStep, Ceiling(cfgCap)) }

func (o *Override) logf(from, to, cfgCap float64, reason string) {
	if o.log != nil {
		o.log.Info("budget.override", "from", from, "to", to, "cfg", cfgCap, "reason", reason)
	}
}

func (o *Override) effectiveLocked(cfgCap float64, now time.Time) float64 {
	if o.usd == 0 {
		return cfgCap
	}
	if o.base != cfgCap {
		o.logf(o.usd, cfgCap, cfgCap, "config_changed")
		o.usd, o.base = 0, 0
		return cfgCap
	}
	if !o.day.Equal(zoneDayStart(now)) {
		o.logf(o.usd, cfgCap, cfgCap, "midnight")
		o.usd, o.base = 0, 0
		return cfgCap
	}
	return o.usd
}

// Effective is the repo cap in force for the loaded config cap.
func (o *Override) Effective(cfgCap float64, now time.Time) float64 {
	if o == nil {
		return cfgCap
	}
	o.mu.Lock()
	defer o.mu.Unlock()
	return o.effectiveLocked(cfgCap, now)
}

// Active returns the effective cap and whether an override is in force.
func (o *Override) Active(cfgCap float64, now time.Time) (float64, bool) {
	if o == nil {
		return cfgCap, false
	}
	o.mu.Lock()
	defer o.mu.Unlock()
	c := o.effectiveLocked(cfgCap, now)
	return c, o.usd != 0
}

// Step moves the cap by delta, clamped to Floor..Ceiling, and reports whether
// it changed. A cfgCap of 0 (no cap) is never overridden.
func (o *Override) Step(delta, cfgCap float64, now time.Time) (float64, bool) {
	if o == nil || cfgCap <= 0 {
		return cfgCap, false
	}
	o.mu.Lock()
	defer o.mu.Unlock()
	cur := o.effectiveLocked(cfgCap, now)
	want := math.Max(Floor(cfgCap), math.Min(cur+delta, Ceiling(cfgCap)))
	// Lowering never goes above the current cap; raising never below it.
	if (delta < 0 && want > cur) || (delta > 0 && want < cur) || want == cur {
		return cur, false
	}
	o.logf(cur, want, cfgCap, "key")
	if want == cfgCap {
		// Back at the configured cap: no override remains.
		o.usd, o.base = 0, 0
		return want, true
	}
	o.usd, o.base, o.day = want, cfgCap, zoneDayStart(now)
	return want, true
}
