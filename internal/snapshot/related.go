package snapshot

import (
	"sort"
	"sync"
	"time"
)

const (
	relatedTTL = 2 * time.Minute
	relatedCap = 50
)

// RelatedIssue is one issue linked to another. Name is "#n" or
// "owner/repo#n"; Repo is "" for this repository. Title is untrusted.
type RelatedIssue struct {
	Name, Repo, State, Reason, Title string
	Number                           int
}

// Related holds what GitHub says about the issues linked to one issue.
type Related struct {
	BlockedBy, Blocking, SubIssues []RelatedIssue
	Parent                         *RelatedIssue
	PR                             int
	At                             time.Time
	Err                            string // the first read that failed; the rest is still filled
}

// SortRelated puts open issues first, then orders by number.
func SortRelated(rs []RelatedIssue) {
	sort.SliceStable(rs, func(i, j int) bool {
		oi, oj := rs[i].State != "closed", rs[j].State != "closed"
		if oi != oj {
			return oi
		}
		if rs[i].Repo != rs[j].Repo {
			return rs[i].Repo < rs[j].Repo
		}
		return rs[i].Number < rs[j].Number
	})
}

type relatedEntry struct {
	Related
	at time.Time
}

// RelatedCache holds Related results for a short time, so opening a detail
// page again does not read GitHub again. It keeps at most relatedCap entries.
type RelatedCache struct {
	mu sync.Mutex
	m  map[int]relatedEntry
}

// NewRelatedCache returns an empty cache.
func NewRelatedCache() *RelatedCache { return &RelatedCache{m: map[int]relatedEntry{}} }

// Get returns the entry for n when it is younger than the TTL at now.
func (c *RelatedCache) Get(n int, now time.Time) (Related, bool) {
	c.mu.Lock()
	defer c.mu.Unlock()
	e, ok := c.m[n]
	if !ok || now.Sub(e.at) >= relatedTTL {
		return Related{}, false
	}
	return e.Related, true
}

// Put stores r for n as read at now, dropping the oldest entry over the cap.
func (c *RelatedCache) Put(n int, r Related, now time.Time) {
	c.mu.Lock()
	defer c.mu.Unlock()
	r.At = now
	c.m[n] = relatedEntry{Related: r, at: now}
	for len(c.m) > relatedCap {
		oldest, first := 0, true
		var at time.Time
		for k, e := range c.m {
			if first || e.at.Before(at) || (e.at.Equal(at) && k < oldest) {
				oldest, at, first = k, e.at, false
			}
		}
		delete(c.m, oldest)
	}
}
