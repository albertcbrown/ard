package controller

import (
	"context"
	"errors"
	"sync"
	"sync/atomic"
	"testing"
	"testing/synctest"
	"time"

	"github.com/albertcbrown/ard/internal/config"
	"github.com/albertcbrown/ard/internal/github"
)

const iv = 5 * time.Minute

func TestFirstAndLaterTicks(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		log, _ := newLog()
		l := &testLoop{name: "a", claims: true}
		begin := time.Now()
		stop := start(t, mustNew(t, Deps{Log: log, Rand: fixedRand(0.5)}, l))
		time.Sleep(iv * 3)
		if err := stop(); err != nil {
			t.Fatal(err)
		}
		if got := l.starts[0].Sub(begin); got != iv/20 { // 0.5 * 10% of the interval
			t.Errorf("first tick after %v, want %v", got, iv/20)
		}
		for _, g := range l.gaps() {
			if g != iv { // jitter factor 0.9+0.2*0.5 = 1
				t.Errorf("gap %v, want %v", g, iv)
			}
		}
		if l.ticks() < 3 {
			t.Errorf("ticks = %d, want >= 3", l.ticks())
		}
	})
}

func TestJitterBounds(t *testing.T) {
	for _, r := range []float64{0, 0.25, 0.999} {
		synctest.Test(t, func(t *testing.T) {
			log, _ := newLog()
			l := &testLoop{name: "a"}
			begin := time.Now()
			stop := start(t, mustNew(t, Deps{Log: log, Rand: fixedRand(r)}, l))
			time.Sleep(iv * 4)
			_ = stop()
			if f := l.starts[0].Sub(begin); f < 0 || f > iv/10 {
				t.Errorf("r=%v: first tick %v outside [0, 10%%]", r, f)
			}
			for _, g := range l.gaps() {
				if g < iv*9/10 || g > iv*11/10 {
					t.Errorf("r=%v: gap %v outside [0.9, 1.1]*interval", r, g)
				}
			}
		})
	}
}

func TestNoOverlapWhenTickIsSlow(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		log, _ := newLog()
		l := &testLoop{name: "slow", tick: func(ctx context.Context, _ Env) error {
			time.Sleep(2 * iv)
			return nil
		}, interval: func(*config.Resolved) time.Duration { return iv }}
		// tick timeout defaults to the interval, so the sleep is cut short
		// only if the loop honours ctx; here it does not, which is the point.
		stop := start(t, mustNew(t, Deps{Log: log, Rand: fixedRand(0.5)}, l))
		time.Sleep(iv * 20)
		_ = stop()
		if l.maxCur != 1 {
			t.Errorf("max concurrent ticks = %d, want 1", l.maxCur)
		}
		if l.ticks() < 3 {
			t.Errorf("ticks = %d", l.ticks())
		}
	})
}

func TestPanicIsRecovered(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		log, buf := newLog()
		var n atomic.Int32
		l := &testLoop{name: "p", tick: func(context.Context, Env) error {
			if n.Add(1) == 1 {
				panic("boom")
			}
			return nil
		}}
		stop := start(t, mustNew(t, Deps{Log: log, Rand: fixedRand(0.5)}, l))
		time.Sleep(iv * 3)
		_ = stop()
		if l.ticks() < 2 {
			t.Fatalf("ticks = %d, want the loop to survive the panic", l.ticks())
		}
		if buf.count("loop.error") != 1 || buf.count("boom") == 0 {
			t.Errorf("log:\n%s", buf.String())
		}
	})
}

func TestBackoff(t *testing.T) {
	tests := []struct {
		name     string
		interval time.Duration
		want     []time.Duration // gap after the k-th error, k = 1..
	}{
		{"5m", 5 * time.Minute, []time.Duration{5, 5, 10, 15, 15, 15}},
		{"4h never exceeds its interval", 4 * time.Hour, []time.Duration{240, 240, 240, 240}},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			synctest.Test(t, func(t *testing.T) {
				log, _ := newLog()
				l := &testLoop{name: "e", interval: func(*config.Resolved) time.Duration { return tc.interval },
					tick: func(context.Context, Env) error { return errors.New("nope") }}
				stop := start(t, mustNew(t, Deps{Log: log, Rand: fixedRand(0.5)}, l))
				time.Sleep(tc.interval * 40)
				_ = stop()
				gaps := l.gaps()
				for i, w := range tc.want {
					if i >= len(gaps) {
						t.Fatalf("only %d gaps, want %d", len(gaps), len(tc.want))
					}
					if want := w * time.Minute; gaps[i] != want {
						t.Errorf("gap after error %d = %v, want %v", i+1, gaps[i], want)
					}
				}
			})
		})
	}
}

func TestBackoffRespectsJitterBound(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		log, _ := newLog()
		l := &testLoop{name: "e", interval: func(*config.Resolved) time.Duration { return 4 * time.Hour },
			tick: func(context.Context, Env) error { return errors.New("nope") }}
		stop := start(t, mustNew(t, Deps{Log: log, Rand: fixedRand(0.999)}, l))
		time.Sleep(100 * time.Hour)
		_ = stop()
		for _, g := range l.gaps() {
			if g > 4*time.Hour*11/10 {
				t.Errorf("gap %v exceeds 1.1 * interval", g)
			}
		}
	})
}

func TestRateLimitDelaysUntilReset(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		log, _ := newLog()
		var n atomic.Int32
		l := &testLoop{name: "r", tick: func(context.Context, Env) error {
			if n.Add(1) == 1 {
				return &github.RateLimitError{ResetAt: time.Now().Add(time.Hour)}
			}
			return nil
		}}
		stop := start(t, mustNew(t, Deps{Log: log, Rand: fixedRand(0.5)}, l))
		time.Sleep(3 * time.Hour)
		_ = stop()
		if g := l.gaps()[0]; g < time.Hour {
			t.Errorf("gap after rate limit = %v, want >= 1h", g)
		}
	})
}

func TestIntervalClamped(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		log, buf := newLog()
		l := &testLoop{name: "c", interval: func(*config.Resolved) time.Duration { return 10 * time.Second }}
		stop := start(t, mustNew(t, Deps{Log: log, Rand: fixedRand(0.5)}, l))
		time.Sleep(10 * time.Minute)
		_ = stop()
		for _, g := range l.gaps() {
			if g != MinInterval {
				t.Fatalf("gap %v, want %v", g, MinInterval)
			}
		}
		if buf.count("loop.interval_clamped") != 1 {
			t.Errorf("clamp warning count = %d, want 1", buf.count("loop.interval_clamped"))
		}
	})
}

// floorLoop is a testLoop with its own, lower interval floor.
type floorLoop struct {
	*testLoop
	floor time.Duration
}

func (f floorLoop) MinInterval() time.Duration { return f.floor }

func TestIntervalFloorer(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		log, _ := newLog()
		l := floorLoop{&testLoop{name: "f", interval: func(*config.Resolved) time.Duration { return 5 * time.Second }}, 5 * time.Second}
		stop := start(t, mustNew(t, Deps{Log: log, Rand: fixedRand(0.5)}, l))
		time.Sleep(time.Minute)
		_ = stop()
		gaps := l.gaps()
		if len(gaps) < 5 {
			t.Fatalf("only %d ticks in a minute at a 5s floor", len(gaps))
		}
		for _, g := range gaps {
			if g != 5*time.Second {
				t.Fatalf("gap %v, want 5s", g)
			}
		}
	})
}

func TestConfigReloadFailureFailsClosed(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		log, buf := newLog()
		var broken atomic.Bool
		cfgFn := func(context.Context) (*config.Resolved, error) {
			if broken.Load() {
				return nil, errors.New("bad yaml")
			}
			return &config.Resolved{}, nil
		}
		claim := &testLoop{name: "claim", claims: true}
		reap := &testLoop{name: "reaper"}
		stop := start(t, mustNew(t, Deps{Log: log, Config: cfgFn, Rand: fixedRand(0.5)}, claim, reap))
		time.Sleep(iv * 3)
		broken.Store(true)
		c0, r0 := claim.ticks(), reap.ticks()
		time.Sleep(iv * 5)
		if claim.ticks() > c0+1 { // one tick may already be in flight
			t.Errorf("claiming loop ticked %d times with invalid config", claim.ticks()-c0)
		}
		if reap.ticks() <= r0+2 {
			t.Errorf("non-claiming loop stalled: %d -> %d", r0, reap.ticks())
		}
		broken.Store(false)
		c1 := claim.ticks()
		time.Sleep(iv * 3)
		_ = stop()
		if claim.ticks() == c1 {
			t.Error("claiming loop did not resume after config recovered")
		}
		if buf.count("loop.paused") != 1 || buf.count("reason=config-invalid") != 1 || buf.count("loop.resumed") != 1 {
			t.Errorf("transition logs wrong:\n%s", buf.String())
		}
		if n := buf.count("config.reload_failed"); n != 2 { // once per loop, not once per tick
			t.Errorf("reload_failed logged %d times, want 2", n)
		}
	})
}

func TestIntervalChangeAppliesOnNextWait(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		log, _ := newLog()
		var fast atomic.Bool
		cfgFn := func(context.Context) (*config.Resolved, error) {
			r := &config.Resolved{}
			if fast.Load() {
				r.Intervals.Workers = config.Duration(2 * time.Minute)
			} else {
				r.Intervals.Workers = config.Duration(10 * time.Minute)
			}
			return r, nil
		}
		l := &testLoop{name: "w", interval: func(c *config.Resolved) time.Duration {
			return time.Duration(c.Intervals.Workers)
		}}
		stop := start(t, mustNew(t, Deps{Log: log, Config: cfgFn, Rand: fixedRand(0.5)}, l))
		time.Sleep(25 * time.Minute)
		fast.Store(true)
		time.Sleep(30 * time.Minute)
		_ = stop()
		gaps := l.gaps()
		if gaps[0] != 10*time.Minute || gaps[len(gaps)-1] != 2*time.Minute {
			t.Errorf("gaps = %v; want 10m first and 2m last", gaps)
		}
	})
}

func TestTickTimeoutOverride(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		log, _ := newLog()
		var got atomic.Int64
		l := &timeoutLoop{testLoop: testLoop{name: "t", tick: func(ctx context.Context, _ Env) error {
			d, _ := ctx.Deadline()
			got.Store(int64(time.Until(d)))
			return nil
		}}}
		stop := start(t, mustNew(t, Deps{Log: log, Rand: fixedRand(0)}, l))
		time.Sleep(time.Minute)
		_ = stop()
		if d := time.Duration(got.Load()); d != 90*time.Second {
			t.Errorf("tick deadline in %v, want 90s", d)
		}
		def := &testLoop{name: "d", tick: func(ctx context.Context, _ Env) error {
			d, _ := ctx.Deadline()
			got.Store(int64(time.Until(d)))
			return nil
		}}
		stop = start(t, mustNew(t, Deps{Log: log, Rand: fixedRand(0)}, def))
		time.Sleep(time.Minute)
		_ = stop()
		if d := time.Duration(got.Load()); d != iv {
			t.Errorf("default tick deadline in %v, want the interval %v", d, iv)
		}
	})
}

type timeoutLoop struct{ testLoop }

func (*timeoutLoop) TickTimeout(*config.Resolved) time.Duration { return 90 * time.Second }

func TestWakeRunsTickNow(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		log, buf := newLog()
		wake := make(chan struct{})
		l := &testLoop{name: "a", claims: true}
		stop := start(t, mustNew(t, Deps{Log: log, Rand: fixedRand(0.5), Wake: wake}, l))
		time.Sleep(iv / 2)
		wake <- struct{}{}
		time.Sleep(time.Second)
		if got := l.ticks(); got != 2 {
			t.Errorf("ticks = %d, want 2", got)
		}
		_ = stop()
		if n := buf.count("controller.wake"); n != 1 {
			t.Errorf("controller.wake lines = %d, want 1", n)
		}
	})
}

func TestWakeRespectsKillSwitch(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		log, buf := newLog()
		wake := make(chan struct{})
		l := &testLoop{name: "a", claims: true}
		paused := pauseFunc(func() PauseState { return PauseState{Paused: true, Reason: ReasonConfigInvalid} })
		stop := start(t, mustNew(t, Deps{Log: log, Rand: fixedRand(0.5), Wake: wake, Pause: paused}, l))
		time.Sleep(iv / 2)
		wake <- struct{}{}
		time.Sleep(time.Second)
		_ = stop()
		if l.ticks() != 0 {
			t.Errorf("ticks = %d, want 0", l.ticks())
		}
		if buf.count("loop.paused") != 1 {
			t.Errorf("want one loop.paused line:\n%s", buf.String())
		}
	})
}

func TestWakeDuringTickCoalesces(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		log, _ := newLog()
		wake := make(chan struct{})
		l := &testLoop{name: "slow", tick: func(ctx context.Context, _ Env) error {
			time.Sleep(time.Minute)
			return nil
		}, interval: func(*config.Resolved) time.Duration { return time.Hour }}
		stop := start(t, mustNew(t, Deps{Log: log, Rand: fixedRand(0.5), Wake: wake}, l))
		time.Sleep(time.Second) // first tick is running
		for range 3 {
			wake <- struct{}{}
		}
		time.Sleep(10 * time.Minute)
		_ = stop()
		if l.maxCur != 1 {
			t.Errorf("max concurrent ticks = %d", l.maxCur)
		}
		if got := l.ticks(); got != 2 {
			t.Errorf("ticks = %d, want 2", got)
		}
	})
}

func TestWakeAfterStopIgnored(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		log, _ := newLog()
		wake := make(chan struct{}, 1)
		l := &testLoop{name: "a", claims: true}
		stop := start(t, mustNew(t, Deps{Log: log, Rand: fixedRand(0.5), Wake: wake}, l))
		time.Sleep(time.Second)
		before := l.ticks()
		err := stop()
		wake <- struct{}{}
		if err != nil {
			t.Fatal(err)
		}
		time.Sleep(time.Second)
		if l.ticks() != before {
			t.Errorf("tick started after stop")
		}
	})
}

func tickOf(c *Controller, name string) TickInfo {
	for _, k := range c.Ticks() {
		if k.Loop == name {
			return k
		}
	}
	return TickInfo{}
}

func TestNextAtCountsDown(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		log, _ := newLog()
		l := &testLoop{name: "n", interval: func(*config.Resolved) time.Duration { return 5 * time.Minute }}
		c := mustNew(t, Deps{Log: log, Rand: fixedRand(0.5)}, l)
		stop := start(t, c)
		time.Sleep(time.Hour) // first tick done, timer armed
		first := tickOf(c, "n").NextAt
		if first.IsZero() || !first.After(time.Now()) {
			t.Fatalf("NextAt = %v, want a future deadline", first)
		}
		remaining := first.Sub(time.Now())
		time.Sleep(time.Second)
		if got := tickOf(c, "n").NextAt; !got.Equal(first) {
			t.Errorf("NextAt moved from %v to %v", first, got)
		}
		if got := first.Sub(time.Now()); got != remaining-time.Second {
			t.Errorf("remaining = %v, want %v", got, remaining-time.Second)
		}
		_ = stop()
	})
}

func TestWakeResetsNextAt(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		log, _ := newLog()
		release := make(chan struct{})
		var n atomic.Int32
		l := &testLoop{name: "w", interval: func(*config.Resolved) time.Duration { return time.Hour },
			tick: func(context.Context, Env) error {
				if n.Add(1) == 2 {
					<-release
				}
				return nil
			}}
		c := mustNew(t, Deps{Log: log, Rand: fixedRand(0.5)}, l)
		stop := start(t, c)
		time.Sleep(10 * time.Minute)
		old := tickOf(c, "w").NextAt
		c.WakeLoops(WakeCloseout, "w")
		time.Sleep(time.Minute) // debounce passes; tick 2 is blocked
		if k := tickOf(c, "w"); !k.NextAt.IsZero() || !k.Active {
			t.Errorf("during tick: NextAt=%v Active=%v, want zero and active", k.NextAt, k.Active)
		}
		close(release)
		time.Sleep(time.Second)
		if k := tickOf(c, "w"); k.NextAt.IsZero() || !k.NextAt.After(old) {
			t.Errorf("after wake NextAt = %v, want later than %v", k.NextAt, old)
		}
		_ = stop()
	})
}

func TestBackoffSetsNextAtAndFlag(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		log, _ := newLog()
		var n atomic.Int32
		l := &testLoop{name: "b", interval: func(*config.Resolved) time.Duration { return 5 * time.Minute },
			tick: func(context.Context, Env) error {
				if n.Add(1) > 3 {
					return nil
				}
				return errors.New("nope")
			}}
		c := mustNew(t, Deps{Log: log, Rand: fixedRand(0.5)}, l)
		stop := start(t, c)
		// ticks 1 and 2: no backoff
		for n.Load() < 2 {
			time.Sleep(time.Minute)
		}
		time.Sleep(time.Second)
		if k := tickOf(c, "b"); k.Backoff || k.NextAt.Sub(k.End) != 5*time.Minute {
			t.Errorf("after error 2: Backoff=%v wait=%v", k.Backoff, k.NextAt.Sub(k.End))
		}
		for n.Load() < 3 {
			time.Sleep(time.Minute)
		}
		time.Sleep(time.Second)
		if k := tickOf(c, "b"); !k.Backoff || k.NextAt.Sub(k.End) != 10*time.Minute {
			t.Errorf("after error 3: Backoff=%v wait=%v", k.Backoff, k.NextAt.Sub(k.End))
		}
		for n.Load() < 4 {
			time.Sleep(time.Minute)
		}
		time.Sleep(time.Second)
		if k := tickOf(c, "b"); k.Backoff {
			t.Errorf("Backoff still set after success")
		}
		_ = stop()
	})
}

func TestRateLimitNextAt(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		log, _ := newLog()
		reset := time.Now().Add(2 * time.Hour)
		l := &testLoop{name: "r", tick: func(context.Context, Env) error {
			return &github.RateLimitError{ResetAt: reset}
		}}
		c := mustNew(t, Deps{Log: log, Rand: fixedRand(0.5)}, l)
		stop := start(t, c)
		time.Sleep(10 * time.Minute)
		if got := tickOf(c, "r").NextAt; got.Before(reset) {
			t.Errorf("NextAt = %v, want >= %v", got, reset)
		}
		_ = stop()
	})
}

func TestStalePausesClaims(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		log, buf := newLog()
		var mu sync.Mutex
		stale, last := true, false
		claim := &testLoop{name: "claim", claims: true}
		read := &testLoop{name: "read"}
		d := Deps{Log: log, Rand: fixedRand(0.5), Stale: func(*config.Resolved) (bool, bool) {
			mu.Lock()
			defer mu.Unlock()
			ch := stale != last
			last = stale
			return stale, ch
		}}
		c := mustNew(t, d, claim, read)
		stop := start(t, c)
		time.Sleep(iv * 3)
		if claim.ticks() != 0 || read.ticks() < 3 {
			t.Errorf("stale: claim ticks %d (want 0), read ticks %d (want >= 3)", claim.ticks(), read.ticks())
		}
		if p := c.PauseStates()["claim"]; p.Paused {
			t.Errorf("a stale mirror must not change the recorded pause: %+v", p)
		}
		mu.Lock()
		stale = false
		mu.Unlock()
		time.Sleep(iv * 2)
		_ = stop()
		if claim.ticks() == 0 {
			t.Error("claims did not resume after the mirror turned fresh")
		}
		if buf.count("mirror.stale") != 1 || buf.count("mirror.fresh") != 1 {
			t.Errorf("want one mirror.stale and one mirror.fresh:\n%s", buf.String())
		}
	})
}

func TestWatchdogLogsOverrunOnce(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		log, buf := newLog()
		block := make(chan struct{})
		stuck := &testLoop{name: "stuck", interval: func(*config.Resolved) time.Duration { return iv },
			tick: func(context.Context, Env) error { <-block; return nil }}
		other := &testLoop{name: "other", interval: func(*config.Resolved) time.Duration { return iv }}
		c := mustNew(t, Deps{Log: log, Rand: fixedRand(0.5)}, stuck, other)
		stop := start(t, c)
		time.Sleep(iv + overrunGrace + 10*iv)
		var overrun time.Duration
		for _, ti := range c.Ticks() {
			if ti.Loop == "stuck" {
				overrun = ti.Overrun
			}
		}
		if n := buf.count("loop.overrun"); n != 1 {
			t.Errorf("loop.overrun logged %d times, want 1:\n%s", n, buf.String())
		}
		if overrun <= 0 {
			t.Errorf("status overrun = %v, want > 0", overrun)
		}
		if other.ticks() < 3 {
			t.Errorf("other loop ticks = %d, want >= 3", other.ticks())
		}
		close(block)
		time.Sleep(iv)
		if got := tickOf(c, "stuck").Overrun; got != 0 {
			t.Errorf("overrun after release = %v, want 0", got)
		}
		_ = stop()
	})
}

func TestNoOverrunForFastTick(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		log, buf := newLog()
		l := &testLoop{name: "fast", interval: func(*config.Resolved) time.Duration { return iv }}
		c := mustNew(t, Deps{Log: log, Rand: fixedRand(0.5)}, l)
		stop := start(t, c)
		time.Sleep(iv + overrunGrace + 10*iv)
		if n := buf.count("loop.overrun"); n != 0 {
			t.Errorf("loop.overrun logged %d times, want 0:\n%s", n, buf.String())
		}
		if l.ticks() < 3 {
			t.Errorf("ticks = %d, want >= 3", l.ticks())
		}
		if got := tickOf(c, "fast").Overrun; got != 0 {
			t.Errorf("overrun = %v, want 0", got)
		}
		_ = stop()
	})
}

func TestRecordOverrunIgnoresEndedTick(t *testing.T) {
	log, _ := newLog()
	c := mustNew(t, Deps{Log: log, Rand: fixedRand(0.5)}, &testLoop{name: "n"})
	c.recordOverrun("n", 1, time.Minute) // never started
	if got := tickOf(c, "n").Overrun; got != 0 {
		t.Errorf("overrun on a loop with no tick = %v", got)
	}
	c.recordTickStart("n", 1, time.Now())
	c.recordTickEnd("n", time.Now(), nil)
	c.recordOverrun("n", 1, time.Minute) // late timer
	if got := tickOf(c, "n").Overrun; got != 0 {
		t.Errorf("late timer set overrun = %v", got)
	}
}
