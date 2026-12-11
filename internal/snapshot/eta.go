package snapshot

import (
	"github.com/albertcbrown/ard/internal/timefmt"
	"sort"
	"time"

	"github.com/albertcbrown/ard/internal/budget"
)

// ETA samples: a role's median duration comes from its last etaSamples ended
// jobs and needs at least etaMinSamples of them; below that it is unknown and
// the UI shows `?`. Every ETA is an estimate: the UI marks each with `~`.
const (
	etaSamples    = 20
	etaMinSamples = 3
)

// ETA is an estimated time of completion or start. Known is false when there
// are too few samples (or no tick yet) to estimate.
type ETA struct {
	At    time.Time
	Known bool
	// PastMedianAt is zero unless a running job has outlasted its median; it
	// is the moment it did.
	PastMedianAt time.Time
}

// Median returns the median of ds and true, or false with fewer than
// etaMinSamples values. At most the first etaSamples values are used (callers
// pass newest first). ds is not modified.
func Median(ds []time.Duration) (time.Duration, bool) {
	if len(ds) > etaSamples {
		ds = ds[:etaSamples]
	}
	if len(ds) < etaMinSamples {
		return 0, false
	}
	s := append([]time.Duration(nil), ds...)
	sort.Slice(s, func(i, j int) bool { return s[i] < s[j] })
	n := len(s)
	if n%2 == 1 {
		return s[n/2], true
	}
	return (s[n/2-1] + s[n/2]) / 2, true
}

// RunningETA is when a running job is expected to end: now plus what is left
// of the median. A job past its median is due now.
func RunningETA(now time.Time, median time.Duration, ok bool, elapsed time.Duration) ETA {
	if !ok {
		return ETA{}
	}
	if elapsed > median {
		return ETA{At: now, Known: true, PastMedianAt: now.Add(-(elapsed - median))}
	}
	return ETA{At: now.Add(median - elapsed), Known: true}
}

// QueuedETA is when queued work is expected to finish: the claiming loop's
// next tick plus the role's median. A next tick in the past (a late loop)
// counts as now. An unknown tick (zero time) or median gives an unknown ETA.
func QueuedETA(now, nextTick time.Time, median time.Duration, ok bool) ETA {
	if !ok || nextTick.IsZero() {
		return ETA{}
	}
	if nextTick.Before(now) {
		nextTick = now
	}
	return ETA{At: nextTick.Add(median), Known: true}
}

// QueuedETAView is queued (slot-waiting) work of one role with its ETA.
type QueuedETAView struct {
	Class, Role string
	Count       int
	NextTick    time.Time // zero when the loop has not ticked yet
	Median      time.Duration
	MedianOK    bool
	ETA         ETA
}

// Pause kinds of PausedETA.
const (
	PausedLimit  = "limit"  // a usage-limit block
	PausedBudget = "budget" // a daily cap
)

// PausedETA is work held back, with when it resumes.
type PausedETA struct {
	Kind   string
	Family string // limit blocks: the model family, "" for unknown
	Role   string // budget caps: the capped role, "" for the whole repo
	Stage  string
	At     time.Time
}

// ResumeAt lists when paused work resumes: a limit block at its Until, a
// budget cap at the next local midnight after dayFrom.
func ResumeAt(blocks []BlockView, caps []budget.Cap, dayFrom time.Time) []PausedETA {
	var out []PausedETA
	for _, b := range blocks {
		out = append(out, PausedETA{Kind: PausedLimit, Family: b.Family, At: b.Until})
	}
	for _, c := range caps {
		out = append(out, PausedETA{Kind: PausedBudget, Stage: c.Stage, Role: c.Role, At: timefmt.Current().NextDayStart(dayFrom)})
	}
	return out
}
