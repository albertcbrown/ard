package ui

import (
	"fmt"
	"github.com/albertcbrown/ard/internal/timefmt"
	"time"

	"github.com/albertcbrown/ard/internal/snapshot"
)

// remaining formats a duration as a short relative time: `6s`, `1m 4s`,
// `2h 5m`, `1d 3h`. It rounds to whole seconds and clamps negatives to 0s.
// It is the one shared formatter for live countdowns in the command center.
func remaining(d time.Duration) string {
	s := int64((max(d, 0) + time.Second/2) / time.Second)
	switch {
	case s < 60:
		return fmt.Sprintf("%ds", s)
	case s < 3600:
		return fmt.Sprintf("%dm %ds", s/60, s%60)
	case s < 86400:
		return fmt.Sprintf("%dh %dm", s/3600, s%3600/60)
	}
	return fmt.Sprintf("%dd %dh", s/86400, s%86400/3600)
}

// etaRemaining is the time left to e at now, `~1m 4s`, or `overdue 2m 10s`
// for a running job past its median. The caller handles an unknown ETA.
func etaRemaining(e snapshot.ETA, now time.Time) string {
	if !e.PastMedianAt.IsZero() {
		return "overdue " + remaining(now.Sub(e.PastMedianAt))
	}
	return "~" + remaining(e.At.Sub(now))
}

// absTime is a wall-clock time as `23:41` in the display zone (the header names the zone).
func absTime(t time.Time) string { return tz().Short(t) }

// tz is the display zone every user-facing time is rendered in.
func tz() timefmt.Zone { return timefmt.Current() }
