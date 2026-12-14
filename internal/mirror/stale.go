package mirror

import (
	"sync"
	"time"
)

// StaleAfter is how old the last successful poll may be before loops stop
// claiming: three poll intervals (90 s by default).
func StaleAfter(interval time.Duration) time.Duration { return 3 * interval }

// Staleness judges whether the mirror is too old to claim from, and reports
// each change of that judgement once.
type Staleness struct {
	m       *Mirror
	started time.Time
	now     func() time.Time

	mu    sync.Mutex
	stale bool
}

// NewStaleness returns a judge. Before the first poll the age counts from
// started, so start-up gets the same grace as a missed poll.
func NewStaleness(m *Mirror, started time.Time, now func() time.Time) *Staleness {
	if now == nil {
		now = time.Now
	}
	return &Staleness{m: m, started: started, now: now}
}

// Check reports whether the mirror is stale for the poll interval, and
// whether that differs from the previous Check. A non-positive interval is
// never stale.
func (s *Staleness) Check(interval time.Duration) (stale, changed bool) {
	last := s.m.LastPoll()
	if last.Before(s.started) {
		last = s.started
	}
	stale = interval > 0 && s.now().Sub(last) > StaleAfter(interval)
	s.mu.Lock()
	defer s.mu.Unlock()
	changed = stale != s.stale
	s.stale = stale
	return stale, changed
}

// LastPoll is the time Check measures from.
func (s *Staleness) LastPoll() time.Time {
	last := s.m.LastPoll()
	if last.Before(s.started) {
		return s.started
	}
	return last
}
