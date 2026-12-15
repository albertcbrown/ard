package servecmd

import (
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/albertcbrown/ard/internal/config"
	"github.com/albertcbrown/ard/internal/pool"
)

func TestPauseUnpauseFile(t *testing.T) {
	p := filepath.Join(t.TempDir(), "pause", "o", "r")
	c := &controls{w: &wiring{}, pausePath: p}
	for i := 0; i < 2; i++ { // idempotent
		if err := c.Pause(); err != nil {
			t.Fatal(err)
		}
	}
	if _, err := os.Lstat(p); err != nil {
		t.Fatal(err)
	}
	if err := c.Unpause(); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Lstat(p); !os.IsNotExist(err) {
		t.Fatalf("pause file remains: %v", err)
	}
	if err := c.Unpause(); err != nil {
		t.Errorf("unpause without file: %v", err)
	}
}

func TestUnpauseRefusesDirectory(t *testing.T) {
	p := filepath.Join(t.TempDir(), "pause")
	if err := os.MkdirAll(filepath.Join(p, "x"), 0o700); err != nil {
		t.Fatal(err)
	}
	c := &controls{w: &wiring{}, pausePath: p}
	if err := c.Unpause(); err == nil {
		t.Fatal("want error")
	}
	if _, err := os.Stat(filepath.Join(p, "x")); err != nil {
		t.Error("directory was touched")
	}
}

func TestSlotKeyBeforePool(t *testing.T) {
	c := &controls{w: &wiring{}}
	if msg, err := c.step(1); err != nil || msg != "pool not ready" {
		t.Errorf("%q %v", msg, err)
	}
}

func TestCfgMax(t *testing.T) {
	c := &controls{w: &wiring{}}
	if got := c.cfgMax(); got != config.DefaultMaxPods {
		t.Errorf("no config: %d, want %d", got, config.DefaultMaxPods)
	}
	c.w.cfg.Store(&config.Resolved{MaxPods: 5})
	if got := c.cfgMax(); got != 5 {
		t.Errorf("config 5: %d", got)
	}
}

func TestSlotUpDown(t *testing.T) {
	w := &wiring{}
	w.cfg.Store(&config.Resolved{MaxPods: 3})
	c := &controls{w: w}

	// Pool not ready: both report it and do not fail.
	for name, f := range map[string]func() (string, error){"up": c.SlotUp, "down": c.SlotDown} {
		if msg, err := f(); err != nil || msg != "pool not ready" {
			t.Errorf("%s before pool: %q %v", name, msg, err)
		}
	}

	p := pool.New(pool.Options{Max: 3})
	w.pool.Store(p)

	if msg, err := c.SlotUp(); err != nil || msg != "max_pods 4 (config 3)" {
		t.Errorf("up: %q %v", msg, err)
	}
	if got := p.Stats().Max; got != 4 {
		t.Errorf("pool max after up: %d", got)
	}
	if msg, err := c.SlotDown(); err != nil || msg != "max_pods 3 (config 3)" {
		t.Errorf("down: %q %v", msg, err)
	}
	if got := p.Stats().Max; got != 3 {
		t.Errorf("pool max after down: %d", got)
	}

	// Lower bound.
	for i := 0; i < 2; i++ {
		if _, err := c.SlotDown(); err != nil {
			t.Fatal(err)
		}
	}
	if msg, err := c.SlotDown(); err != nil || msg != "max_pods 1: at limit (1..6)" {
		t.Errorf("down at limit: %q %v", msg, err)
	}

	// Upper bound.
	for i := 0; i < 5; i++ {
		if _, err := c.SlotUp(); err != nil {
			t.Fatal(err)
		}
	}
	if msg, err := c.SlotUp(); err != nil || msg != "max_pods 6: at limit (1..6)" {
		t.Errorf("up at limit: %q %v", msg, err)
	}
}

func TestBudgetKeys(t *testing.T) {
	clk := &budgetClock{t: time.Date(2026, 3, 4, 12, 0, 0, 0, time.UTC)}
	w, st := budgetWiring(t, t.TempDir(), clk)
	c := &controls{w: w}
	spend(t, st, "worker", "eng", 1, "s", 3)
	if msg, err := c.BudgetUp(); err != nil || msg != "daily cap $30 (config $20)" {
		t.Fatalf("up: %q %v", msg, err)
	}
	if eff, cfg, ov := w.budgetGate().EffectiveRepoCap(); eff != 30 || cfg != 20 || !ov {
		t.Errorf("gate cap: %v %v %v", eff, cfg, ov)
	}
	if msg, _ := c.BudgetUp(); msg != "daily cap $40 (config $20)" {
		t.Errorf("up 2: %q", msg)
	}
	if msg, _ := c.BudgetUp(); msg != "daily cap $40: at limit ($10..$40)" {
		t.Errorf("ceiling: %q", msg)
	}
	w.cfg.Store(nil)
	if msg, _ := c.BudgetDown(); msg != "no daily spend cap configured" {
		t.Errorf("no config: %q", msg)
	}
}

func TestBudgetKeysWake(t *testing.T) {
	clk := &budgetClock{t: time.Date(2026, 3, 4, 12, 0, 0, 0, time.UTC)}
	w, _ := budgetWiring(t, t.TempDir(), clk)
	var wakes int
	w.wakeHook = func(reason string, names ...string) {
		if reason == "budget" {
			wakes++
		}
	}
	c := &controls{w: w, loops: []string{"workers"}}
	_, _ = c.BudgetUp()
	_, _ = c.BudgetUp()
	if wakes != 2 {
		t.Fatalf("wakes after two changes: %d", wakes)
	}
	_, _ = c.BudgetUp() // at the ceiling
	if wakes != 2 {
		t.Errorf("a bound must not wake: %d", wakes)
	}
	_, _ = c.BudgetDown()
	if wakes != 3 {
		t.Errorf("down wakes: %d", wakes)
	}
}

func TestBudgetKeysSpendAboveCap(t *testing.T) {
	clk := &budgetClock{t: time.Date(2026, 3, 4, 12, 0, 0, 0, time.UTC)}
	w, st := budgetWiring(t, t.TempDir(), clk)
	c := &controls{w: w}
	spend(t, st, "worker", "eng", 1, "s", 37)
	// Lowering below today's spend is allowed: it only stops new claims.
	if msg, _ := c.BudgetDown(); msg != "daily cap $10 (config $20)" {
		t.Errorf("down with spend: %q", msg)
	}
	if eff, _, _ := w.budgetGate().EffectiveRepoCap(); eff != 10 {
		t.Errorf("effective cap: %v", eff)
	}
}
