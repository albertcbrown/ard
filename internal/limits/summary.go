package limits

import (
	"fmt"
	"github.com/albertcbrown/ard/internal/timefmt"
	"strings"
	"time"
)

// Summary describes the limits episode that currently denies worker jobs.
// An episode is one window and one reset time: a rise from the stop-workers to
// the stop-all value, or from the 5-hour to the weekly window, inside it keeps
// the same Episode (Reason changes only).
type Summary struct {
	Episode  string    // "<window>:<resets_at unix>"; ":0" when the reset is unknown
	Window   string    // WindowFiveHour or WindowSevenDay
	Reason   string    // the threshold that decided now
	Percent  float64   // usage of the deciding window
	ResetsAt time.Time // zero when unknown
	Until    time.Time // when the gate looks again; zero when unknown
	Serial   bool
}

// Summarize reports whether a worker-tier job is denied by the readings and,
// if so, the episode. The episode key comes from the first window, in the
// order five_hour then seven_day, whose reading denies, so a later escalation
// to a second window does not start a new episode.
func (b *Book) Summarize(p Policy) (Summary, bool) {
	g := b.Gate(p, TierWorker)
	if !g.Deny {
		return Summary{}, false
	}
	s := Summary{Window: g.Window, Reason: g.Reason, ResetsAt: g.ResetsAt, Until: g.Until, Serial: g.Serial}
	for _, r := range b.Readings() {
		if r.Window == g.Window {
			s.Percent = Percent(r.Utilization)
		}
	}
	s.Episode = fmt.Sprintf("%s:%d", g.Window, unixOrZero(g.ResetsAt))
	return s, true
}

func unixOrZero(t time.Time) int64 {
	if t.IsZero() {
		return 0
	}
	return t.Unix()
}

// Text is a one-line description with numbers, window names and times only.
func (s Summary) Text() string {
	var b strings.Builder
	fmt.Fprintf(&b, "%s window at %.0f%%", strings.ReplaceAll(s.Window, "_", "-"), s.Percent)
	if !s.ResetsAt.IsZero() {
		fmt.Fprintf(&b, ", resets %s", timefmt.Current().DateTime(s.ResetsAt))
	}
	return b.String()
}
