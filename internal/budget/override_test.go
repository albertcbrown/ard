package budget

import (
	"bytes"
	"log/slog"
	"strings"
	"testing"
	"time"

	"github.com/albertcbrown/ard/internal/pool"
	"github.com/albertcbrown/ard/internal/state"
	"github.com/albertcbrown/ard/internal/timefmt"
)

func TestOverrideStepBounds(t *testing.T) {
	o := NewOverride(nil)
	now := time.Date(2026, 3, 4, 12, 0, 0, 0, time.UTC)
	if got, ok := o.Step(10, 50, now); !ok || got != 60 {
		t.Fatalf("raise: %v %v", got, ok)
	}
	if got, ok := o.Step(-10, 50, now); !ok || got != 50 {
		t.Fatalf("lower: %v %v", got, ok)
	}
	for i := 0; i < 5; i++ {
		o.Step(10, 50, now)
	}
	if got, ok := o.Step(10, 50, now); ok || got != 100 {
		t.Fatalf("ceiling: %v %v", got, ok)
	}
	// Floor: $10, or spend rounded down to $10 when lower.
	o2 := NewOverride(nil)
	for i := 0; i < 20; i++ {
		o2.Step(-10, 50, now)
	}
	if got, _ := o2.Active(50, now); got != 10 {
		t.Errorf("floor with no spend: %v", got)
	}
	if Floor(50) != 10 || Floor(4) != 8 {
		t.Errorf("floor values: %v %v", Floor(50), Floor(4))
	}
	if got, ok := o2.Step(-10, 50, now); ok || got != 10 {
		t.Errorf("at floor: %v %v", got, ok)
	}
	// No cap configured: nothing to override.
	if _, ok := NewOverride(nil).Step(10, 0, now); ok {
		t.Error("override without a configured cap")
	}
}

func TestOverrideClears(t *testing.T) {
	o := NewOverride(nil)
	now := time.Date(2026, 3, 4, 23, 0, 0, 0, time.UTC)
	o.Step(10, 50, now)
	if got, on := o.Active(50, now); !on || got != 60 {
		t.Fatalf("active: %v %v", got, on)
	}
	if got, on := o.Active(40, now); on || got != 40 {
		t.Errorf("config change must clear: %v %v", got, on)
	}
	o.Step(10, 50, now)
	if got, on := o.Active(50, now.Add(2*time.Hour)); on || got != 50 {
		t.Errorf("midnight must clear: %v %v", got, on)
	}
}

func TestGateUsesOverride(t *testing.T) {
	r := &fakeReader{repo: state.Spend{USD: 50}}
	g, buf, now := setup(r)
	o := NewOverride(g.log)
	g.SetOverride(o)
	c := cand(pool.ClassWorker, "free")
	if d, _ := g.Denied(c); !d {
		t.Fatal("at cap must deny")
	}
	o.Step(10, 50, *now)
	if d, _ := g.Denied(c); d {
		t.Error("raised cap above spend must allow")
	}
	if eff, cfg, ov := g.EffectiveRepoCap(); eff != 60 || cfg != 50 || !ov {
		t.Errorf("effective: %v %v %v", eff, cfg, ov)
	}
	if caps, _, _ := g.Capped(t.Context()); len(caps) != 0 {
		t.Errorf("capped under override: %v", caps)
	}
	r.repo.USD = 61
	if d, why := g.Denied(c); !d || !strings.Contains(why, "$60.00") {
		t.Errorf("lowered below spend: %v %q", d, why)
	}
	if n := strings.Count(buf.String(), "budget.override"); n != 1 {
		t.Errorf("want one budget.override event, got %d: %s", n, buf)
	}
	*now = now.Add(2 * time.Minute) // past midnight UTC
	if d, _ := g.Denied(c); !d {
		t.Error("midnight clears the override, cap is $50 again")
	}
}

func TestOverrideStepBackClears(t *testing.T) {
	o := NewOverride(nil)
	now := time.Date(2026, 3, 4, 12, 0, 0, 0, time.UTC)
	o.Step(10, 50, now)
	if got, ok := o.Step(-10, 50, now); !ok || got != 50 {
		t.Fatalf("step back: %v %v", got, ok)
	}
	if got, on := o.Active(50, now); on || got != 50 {
		t.Errorf("at config cap must not be an override: %v %v", got, on)
	}
}

func TestOverrideMidnightNonUTC(t *testing.T) {
	loc, err := time.LoadLocation("America/Los_Angeles")
	if err != nil {
		t.Skip(err)
	}
	timefmt.Set(timefmt.Zone{Loc: loc, Source: timefmt.SourceEnv})
	t.Cleanup(func() { timefmt.Set(timefmt.Zone{}) })
	o := NewOverride(nil)
	now := time.Date(2026, 3, 4, 23, 0, 0, 0, loc)
	o.Step(10, 50, now)
	if _, on := o.Active(50, now.Add(30*time.Minute)); !on {
		t.Error("same local day must keep the override")
	}
	if got, on := o.Active(50, now.Add(2*time.Hour)); on || got != 50 {
		t.Errorf("local midnight must clear: %v %v", got, on)
	}
}

func TestCeiling(t *testing.T) {
	for _, c := range []struct{ in, want float64 }{{50, 100}, {0, 0}, {4, 8}, {12.5, 25}} {
		if got := Ceiling(c.in); got != c.want {
			t.Errorf("Ceiling(%v) = %v, want %v", c.in, got, c.want)
		}
		if Floor(c.in) > Ceiling(c.in) {
			t.Errorf("Floor(%v) above Ceiling", c.in)
		}
	}
}

func TestOverrideSetLog(t *testing.T) {
	now := time.Date(2026, 3, 4, 12, 0, 0, 0, time.UTC)
	var buf bytes.Buffer
	o := NewOverride(nil)
	o.SetLog(slog.New(slog.NewTextHandler(&buf, nil)))
	if _, ok := o.Step(10, 50, now); !ok {
		t.Fatal("step did not change the cap")
	}
	for _, want := range []string{"budget.override", "reason=key", "from=50", "to=60"} {
		if !strings.Contains(buf.String(), want) {
			t.Errorf("log %q lacks %q", buf.String(), want)
		}
	}

	var buf2 bytes.Buffer
	o2 := NewOverride(slog.New(slog.NewTextHandler(&buf2, nil)))
	o2.SetLog(nil)
	o2.Step(10, 50, now)
	if buf2.Len() != 0 {
		t.Errorf("nil logger wrote %q", buf2.String())
	}
}
