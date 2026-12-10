package servecmd

import (
	"context"

	"github.com/albertcbrown/ard/internal/controller"
	"github.com/albertcbrown/ard/internal/limits"
	"github.com/albertcbrown/ard/internal/limits/notify"
)

// lazyGate opens the limits book on first use, so building the loop needs no
// state store. While the book cannot be opened Ready fails and the loop skips
// the tick.
type lazyGate struct{ w *wiring }

func (g lazyGate) Ready() error {
	_, err := g.w.limitsBook(context.Background())
	return err
}

func (g lazyGate) Summarize(p limits.Policy) (limits.Summary, bool) {
	if b, err := g.w.limitsBook(context.Background()); err == nil {
		return b.Summarize(p)
	}
	return limits.Summary{}, false
}

func (g lazyGate) MissedCount() int {
	if b, err := g.w.limitsBook(context.Background()); err == nil {
		return b.MissedCount()
	}
	return 0
}

// limitsNotifyLoop posts the pause, resume and no-signal notices (#63). It
// never claims a job.
func limitsNotifyLoop(w *wiring) controller.Loop {
	return notify.NewLoop(notify.Deps{
		Gate: lazyGate{w}, Store: w.Store, Reader: w.Reader, Effects: w.Effects,
		Policy: func() limits.Policy {
			if cfg := w.cfg.Load(); cfg != nil {
				return policyOf(cfg.Limits)
			}
			p := limits.Policy{StopWorkersPct: 101, StopAllPct: 101, WeeklyStopAllPct: 101}
			for i := range p.WeeklyByDay {
				p.WeeklyByDay[i] = 101
			}
			return p
		},
		StatusIssue: func() int { return int(w.statusIssue.Load()) },
		Log:         w.Log, Now: w.budgetNow,
	})
}
