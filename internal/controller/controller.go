package controller

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"math/rand/v2"
	"slices"
	"sort"
	"strings"
	"sync"
	"time"

	"github.com/albertcbrown/ard/internal/config"
)

// DefaultGrace is how long shutdown waits for ticks and in-flight work.
const DefaultGrace = 2 * time.Minute

// DefaultFreedDebounce is how long the controller collects slot releases
// before waking the loops that have demand.
const DefaultFreedDebounce = 2 * time.Second

// abandonWait is how long Run waits for goroutines to notice the cancelled
// work context after the grace period expires or Force closes.
const abandonWait = 5 * time.Second

// Hook is a named startup step run before any loop starts.
type Hook struct {
	Name string
	Fn   func(ctx context.Context) error
}

// Deps are the controller's collaborators.
type Deps struct {
	Log *slog.Logger
	// Config is called before every tick for a fresh snapshot, and once at
	// startup. An error counts as paused (fail closed): claiming loops are
	// skipped, and when no config has ever loaded no loop runs until one does.
	Config func(ctx context.Context) (*config.Resolved, error)
	Pause  Pauser
	// Startup hooks run in order before any loop starts; any error aborts Run.
	Startup []Hook
	// Grace is the shutdown wait; 0 means DefaultGrace.
	Grace time.Duration
	// Force is closed on a second signal; it abandons the grace wait.
	Force <-chan struct{}
	// Wake, when non-nil, makes every loop run one tick now for each receive
	// (still behind the kill switch and the pool). Pending wakes coalesce.
	Wake <-chan struct{}
	// Freed, when non-nil, is called once after the startup hooks and returns
	// a channel that signals a freed job slot (nil means never). The loops
	// that DemandLoops reports get one tick, after FreedDebounce.
	Freed       func() <-chan struct{}
	DemandLoops func(now time.Time) []string
	// FreedDebounce is the collect window; 0 means DefaultFreedDebounce.
	FreedDebounce time.Duration
	// Stale, when non-nil, reports whether the issue mirror is too old to
	// claim from (stale), and whether that changed since the last call. While
	// stale, loops that claim do not tick; running jobs continue. Nil means
	// never stale.
	Stale func(cfg *config.Resolved) (stale, changed bool)
	// Rand returns a value in [0,1); nil means math/rand/v2.Float64.
	Rand func() float64
}

// Controller schedules loops.
type Controller struct {
	deps  Deps
	loops []Loop

	inflight *Inflight // set by Run

	mu     sync.Mutex
	active map[string]bool
	pauses map[string]PauseState // loop name -> last kill-switch result
	ticks  map[string]TickInfo   // loop name -> last tick

	// runners, wakePending and wakeTimer implement WakeLoops; all guarded by mu.
	runners     map[string]*runner
	wakeStopped bool
	wakePending map[string]map[string]bool // reason -> loop names
	wakeTimer   *time.Timer
}

// New validates deps and loop names. It returns an error for a nil Log,
// Config or Pause, or an empty or duplicate loop name.
func New(d Deps, loops ...Loop) (*Controller, error) {
	switch {
	case d.Log == nil:
		return nil, errors.New("controller: nil Log")
	case d.Config == nil:
		return nil, errors.New("controller: nil Config")
	case d.Pause == nil:
		return nil, errors.New("controller: nil Pause")
	}
	seen := map[string]bool{}
	for _, l := range loops {
		n := l.Name()
		if n == "" {
			return nil, errors.New("controller: loop with empty name")
		}
		if seen[n] {
			return nil, fmt.Errorf("controller: duplicate loop name %q", n)
		}
		seen[n] = true
	}
	return &Controller{deps: d, loops: loops, active: map[string]bool{}, pauses: map[string]PauseState{}, ticks: map[string]TickInfo{}}, nil
}

func (c *Controller) rand() float64 {
	if c.deps.Rand != nil {
		return c.deps.Rand()
	}
	return rand.Float64()
}

func (c *Controller) setActive(name string, on bool) {
	c.mu.Lock()
	defer c.mu.Unlock()
	if on {
		c.active[name] = true
	} else {
		delete(c.active, name)
	}
}

func (c *Controller) activeTicks() []string {
	c.mu.Lock()
	defer c.mu.Unlock()
	var out []string
	for n := range c.active {
		out = append(out, "tick:"+n)
	}
	sort.Strings(out)
	return out
}

// Run runs startup hooks, then every loop, and blocks until ctx is done and
// shutdown completes. A clean drain returns nil. When the grace period ends
// or Force closes, work contexts are cancelled and Run returns an error
// naming what was abandoned.
func (c *Controller) Run(ctx context.Context) error {
	log := c.deps.Log
	for _, h := range c.deps.Startup {
		start := time.Now()
		if err := h.Fn(ctx); err != nil {
			return fmt.Errorf("startup %s: %w", h.Name, err)
		}
		log.Info("controller.hook", "name", h.Name, "duration", time.Since(start).String())
	}
	// A config that cannot be loaded does not abort startup: the controller
	// starts paused, with no config, and retries on every tick.
	lctx, cancelLoad := context.WithTimeout(ctx, configTimeout)
	cfg, err := c.deps.Config(lctx)
	cancelLoad()
	if err != nil {
		log.Error("config.initial_failed", "error", err)
		cfg = nil
	}

	// Work contexts outlive the first signal; only grace expiry or Force
	// cancels them.
	workCtx, cancelWork := context.WithCancel(context.WithoutCancel(ctx))
	defer cancelWork()
	c.inflight = NewInflight(workCtx, log)
	stopping := make(chan struct{})

	names := make([]string, len(c.loops))
	var wg sync.WaitGroup
	var runners []*runner
	for i, l := range c.loops {
		names[i] = l.Name()
		r := &runner{c: c, loop: l, log: log.With("loop", l.Name()), cfg: cfg, cfgBroken: err != nil, wake: make(chan struct{}, 1)}
		runners = append(runners, r)
		wg.Add(1)
		go func() {
			defer wg.Done()
			r.run(workCtx, stopping)
		}()
	}
	c.mu.Lock()
	c.runners = make(map[string]*runner, len(runners))
	for _, r := range runners {
		c.runners[r.loop.Name()] = r
	}
	c.mu.Unlock()
	log.Info("controller.start", "loops", names)
	if c.deps.Wake != nil {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for {
				select {
				case <-stopping:
					return
				case <-c.deps.Wake:
					select { // a wake racing shutdown starts nothing
					case <-stopping:
						return
					default:
					}
					log.Info("controller.wake", "loops", names)
					for _, r := range runners {
						select {
						case r.wake <- struct{}{}:
						default: // one already pending
						}
					}
				}
			}
		}()
	}

	if c.deps.Freed != nil && c.deps.DemandLoops != nil {
		if freed := c.deps.Freed(); freed != nil {
			wg.Add(1)
			go func() {
				defer wg.Done()
				c.wakeOnFreed(freed, runners, stopping)
			}()
		}
	}

	<-ctx.Done()
	log.Info("controller.stopping")
	close(stopping)
	c.mu.Lock()
	c.wakeStopped = true
	if c.wakeTimer != nil {
		c.wakeTimer.Stop()
	}
	c.mu.Unlock()

	grace := c.deps.Grace
	if grace == 0 {
		grace = DefaultGrace
	}
	timer := time.NewTimer(grace)
	defer timer.Stop()

	drained := make(chan struct{})
	go func() {
		wg.Wait() // every in-progress tick has returned
		c.inflight.close()
		<-c.inflight.Wait()
		close(drained)
	}()

	var result error
	select {
	case <-drained:
	case <-timer.C:
		abandoned := append(c.activeTicks(), c.inflight.Pending()...)
		result = fmt.Errorf("shutdown grace %s exceeded; abandoned: %s", grace, strings.Join(abandoned, ", "))
		c.abandon(cancelWork, drained)
	case <-c.deps.Force:
		result = errors.New("forced shutdown")
		c.abandon(cancelWork, drained)
	}
	log.Info("controller.stopped", "clean", result == nil)
	return result
}

// abandon cancels the work context and gives goroutines a moment to return.
func (c *Controller) abandon(cancel context.CancelFunc, drained <-chan struct{}) {
	cancel()
	t := time.NewTimer(abandonWait)
	defer t.Stop()
	select {
	case <-drained:
	case <-t.C:
	}
}

// wakeOnFreed waits for slot-freed signals, debounces them, and wakes the
// runners with live demand for one tick each.
func (c *Controller) wakeOnFreed(freed <-chan struct{}, runners []*runner, stopping <-chan struct{}) {
	window := c.deps.FreedDebounce
	if window <= 0 {
		window = DefaultFreedDebounce
	}
	for {
		select {
		case <-stopping:
			return
		case <-freed:
		}
		timer := time.NewTimer(window)
		for waiting := true; waiting; {
			select {
			case <-stopping:
				timer.Stop()
				return
			case <-freed: // coalesced into this window
			case <-timer.C:
				waiting = false
			}
		}
		loops := c.deps.DemandLoops(time.Now())
		if len(loops) == 0 {
			continue
		}
		want := map[string]bool{}
		for _, n := range loops {
			want[n] = true
		}
		var woken []string
		for _, r := range runners {
			if !want[r.loop.Name()] {
				continue
			}
			woken = append(woken, r.loop.Name())
			select {
			case r.wake <- struct{}{}:
			default: // one already pending
			}
		}
		if len(woken) > 0 {
			c.deps.Log.Info("controller.wake", "reason", "slot_freed", "loops", woken)
		}
	}
}

// TickInfo is what the controller last saw of one loop's ticks.
type TickInfo struct {
	Loop  string
	Count int       // ticks started
	Start time.Time // last tick start; zero before the first
	End   time.Time // last tick end; zero while the first is running
	Err   string    // last tick's error; "" when it succeeded

	NextAt  time.Time     // deadline of the armed timer; zero while a tick runs or before the first schedule
	Backoff bool          // NextAt comes from the error backoff
	Active  bool          // a tick is running its work now
	Overrun time.Duration // elapsed time once the running tick passed its deadline plus grace; zero otherwise
}

func (c *Controller) recordNext(loop string, at time.Time, backoff bool) {
	c.mu.Lock()
	t := c.ticks[loop]
	t.Loop, t.NextAt, t.Backoff = loop, at, backoff
	c.ticks[loop] = t
	c.mu.Unlock()
}

func (c *Controller) recordPause(loop string, st PauseState) {
	c.mu.Lock()
	c.pauses[loop] = st
	c.mu.Unlock()
}

func (c *Controller) recordTickStart(loop string, n int, at time.Time) {
	c.mu.Lock()
	t := c.ticks[loop]
	t.Loop, t.Count, t.Start = loop, n, at
	t.NextAt = time.Time{} // a tick is starting: no timer is armed
	c.ticks[loop] = t
	c.mu.Unlock()
}

// recordOverrun marks the running tick of loop as past its deadline. The
// c.active and Count checks, made under c.mu, reject a late timer: if
// watchdog.Stop races with the callback, a tick that already ended (or was
// replaced by a newer one) cannot get Overrun set after recordTickEnd cleared it.
func (c *Controller) recordOverrun(loop string, n int, elapsed time.Duration) {
	c.mu.Lock()
	t := c.ticks[loop]
	if t.Count == n && c.active[loop] {
		t.Loop, t.Overrun = loop, elapsed
		c.ticks[loop] = t
	}
	c.mu.Unlock()
}

func (c *Controller) recordTickEnd(loop string, at time.Time, err error) {
	c.mu.Lock()
	t := c.ticks[loop]
	t.Loop, t.End, t.Err, t.Overrun = loop, at, "", 0
	if err != nil {
		t.Err = err.Error()
	}
	c.ticks[loop] = t
	c.mu.Unlock()
}

// PauseStates returns the last kill-switch result of each claiming loop, as
// recorded by its latest tick. It never calls the PauseGate, so it makes no
// GitHub request and is cheap to call often.
func (c *Controller) PauseStates() map[string]PauseState {
	c.mu.Lock()
	defer c.mu.Unlock()
	out := make(map[string]PauseState, len(c.pauses))
	for k, v := range c.pauses {
		out[k] = v
	}
	return out
}

// Ticks returns the last tick of every loop that has ticked, sorted by loop name.
func (c *Controller) Ticks() []TickInfo {
	c.mu.Lock()
	out := make([]TickInfo, 0, len(c.ticks))
	for k, v := range c.ticks {
		v.Active = c.active[k]
		out = append(out, v)
	}
	c.mu.Unlock()
	sort.Slice(out, func(i, j int) bool { return out[i].Loop < out[j].Loop })
	return out
}

// WakeLoops asks the named loops to run one tick soon, for a hand-off (a
// close-out that requested the next stage, an approval, an unblock). Calls
// within the debounce window merge into one wake per loop, a loop that is
// mid-tick runs once more after it finishes, unknown names and calls before
// Run or after shutdown are ignored. A woken loop still goes through the
// kill switch and the pool like a scheduled tick, so a wake while paused
// starts nothing. It is safe to call from any goroutine.
func (c *Controller) WakeLoops(reason string, names ...string) {
	c.mu.Lock()
	defer c.mu.Unlock()
	if c.wakeStopped || c.runners == nil {
		return
	}
	for _, n := range names {
		if _, ok := c.runners[n]; !ok {
			continue
		}
		if c.wakePending == nil {
			c.wakePending = map[string]map[string]bool{}
		}
		if c.wakePending[reason] == nil {
			c.wakePending[reason] = map[string]bool{}
		}
		c.wakePending[reason][n] = true
	}
	if len(c.wakePending) == 0 || c.wakeTimer != nil {
		return
	}
	window := c.deps.FreedDebounce
	if window <= 0 {
		window = DefaultFreedDebounce
	}
	c.wakeTimer = time.AfterFunc(window, c.flushWakes)
}

// flushWakes wakes every loop collected by WakeLoops, one log line per reason.
func (c *Controller) flushWakes() {
	c.mu.Lock()
	defer c.mu.Unlock()
	pending := c.wakePending
	c.wakePending, c.wakeTimer = nil, nil
	if c.wakeStopped {
		return
	}
	reasons := make([]string, 0, len(pending))
	for reason := range pending {
		reasons = append(reasons, reason)
	}
	slices.Sort(reasons)
	for _, reason := range reasons {
		var woken []string
		for n := range pending[reason] {
			woken = append(woken, n)
		}
		slices.Sort(woken)
		for _, n := range woken {
			select {
			case c.runners[n].wake <- struct{}{}:
			default: // one already pending
			}
		}
		c.deps.Log.Info("controller.wake", "reason", reason, "loops", woken)
	}
}

// staleTransition logs the start and end of a stale-mirror pause once each.
// When it ends, the claiming loops are woken so claims resume without
// waiting for their intervals.
func (c *Controller) staleTransition(stale bool) {
	if stale {
		c.deps.Log.Warn("mirror.stale", "claims", "paused")
		return
	}
	c.deps.Log.Info("mirror.fresh")
	var names []string
	for _, l := range c.loops {
		if l.Claims() {
			names = append(names, l.Name())
		}
	}
	c.WakeLoops(WakeMirrorFresh, names...)
}
