package snapshot

import (
	"sort"
	"sync"
	"time"
	"unicode/utf8"
)

const (
	// IssueCacheCap bounds the open-issues cache; the lowest numbers go first.
	IssueCacheCap = 200
	// issueTTL is how long an issue stays in the cache without being seen again.
	issueTTL = time.Hour
	// maxTitleRunes bounds a cached title. Titles are raw; the UI cleans them.
	maxTitleRunes = 200
	// maxBodyRunes bounds a cached body (about 16 KB of ASCII).
	maxBodyRunes = 16000
	// maxAuthorRunes bounds a cached author login.
	maxAuthorRunes = 100
	// ClosedWindow is how far back the closed cache reaches; the issues loop
	// lists closed issues over this window.
	ClosedWindow = 7 * 24 * time.Hour
)

// CachedIssue is an open issue as the loops' searches last saw it. Labels
// holds the ard: labels only.
type CachedIssue struct {
	Number int
	Title  string // raw and untrusted: the UI passes it through Clean
	Labels []string
	// AllLabels holds every label, raw; Assignees the GitHub logins. Both are
	// untrusted text for the UI to clean.
	AllLabels []string
	Assignees []string
	UpdatedAt time.Time
	Body      string // raw and untrusted, capped at maxBodyRunes; the UI cleans it
	// Author is the reporter's login (raw, untrusted); PR is the pull request
	// number when known, else 0.
	Author string
	PR     int
	// Blockers are the issue's native "Blocked by" dependencies as the triage
	// gate last read them. Empty when none are known.
	Blockers []Blocker
	// ClosedAt and StateReason are set for closed issues only: when it was
	// closed and why ("completed", "not_planned", "duplicate").
	ClosedAt    time.Time
	StateReason string
}

// Blocker is one issue this issue is blocked by. Name is "#741" or
// "owner/repo#741"; State is "open", "closed" or "" when unreadable.
// Reason is the close reason ("completed", "not_planned", ...).
type Blocker struct {
	Name   string
	State  string
	Reason string
}

type cachedEntry struct {
	CachedIssue
	seen time.Time
}

// IssueCache is the controller-side cache of open issues. The issues loop
// replaces it from a full listing and the loops' existing searches add to it, so the UI never calls GitHub. It is bounded and safe for
// concurrent use.
type IssueCache struct {
	mu     sync.Mutex
	m      map[int]cachedEntry
	closed map[int]CachedIssue
	deps   map[int][]Blocker
	asOf   time.Time
}

// NewIssueCache returns an empty cache.
func NewIssueCache() *IssueCache {
	return &IssueCache{m: map[int]cachedEntry{}, deps: map[int][]Blocker{}}
}

// Add records issues seen open at now, replacing earlier entries of the same
// number. Over the cap, the lowest numbers are dropped.
func (c *IssueCache) Add(now time.Time, issues ...CachedIssue) {
	c.mu.Lock()
	defer c.mu.Unlock()
	for _, is := range issues {
		if is.Number <= 0 {
			continue
		}
		c.m[is.Number] = cachedEntry{CachedIssue: c.withBlockers(prepare(is)), seen: now}
	}
	if now.After(c.asOf) {
		c.asOf = now
	}
	c.trim()
}

// prepare returns is with the title and body cuts applied and its labels copied.
func prepare(is CachedIssue) CachedIssue {
	is.Title = cut(is.Title, maxTitleRunes)
	is.Body = cut(is.Body, maxBodyRunes)
	is.Author = cut(is.Author, maxAuthorRunes)
	is.Labels = append([]string(nil), is.Labels...)
	is.AllLabels = append([]string(nil), is.AllLabels...)
	is.Assignees = append([]string(nil), is.Assignees...)
	return is
}

// withBlockers fills in the blockers last recorded for is when it carries
// none. The caller holds c.mu.
func (c *IssueCache) withBlockers(is CachedIssue) CachedIssue {
	if is.Blockers == nil {
		is.Blockers = c.deps[is.Number]
	}
	return is
}

// Replace swaps the whole open set for issues, all seen open at now: open
// issues missing from the list leave the cache. Over the cap, the lowest
// numbers are dropped. It sets the "as of" stamp to now.
func (c *IssueCache) Replace(now time.Time, issues []CachedIssue) {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.m = map[int]cachedEntry{}
	for _, is := range issues {
		if is.Number <= 0 {
			continue
		}
		c.m[is.Number] = cachedEntry{CachedIssue: c.withBlockers(prepare(is)), seen: now}
	}
	c.trim()
	c.asOf = now
}

// ReplaceClosed swaps the closed set for issues. It keeps at most
// IssueCacheCap of them, the highest numbers first.
func (c *IssueCache) ReplaceClosed(issues []CachedIssue) {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.closed = map[int]CachedIssue{}
	for _, is := range issues {
		if is.Number > 0 {
			c.closed[is.Number] = c.withBlockers(prepare(is))
		}
	}
	if len(c.closed) <= IssueCacheCap {
		return
	}
	nums := make([]int, 0, len(c.closed))
	for n := range c.closed {
		nums = append(nums, n)
	}
	sort.Ints(nums)
	for _, n := range nums[:len(nums)-IssueCacheCap] {
		delete(c.closed, n)
	}
}

// Closed returns the recently closed issues by number.
func (c *IssueCache) Closed() []CachedIssue {
	c.mu.Lock()
	defer c.mu.Unlock()
	out := make([]CachedIssue, 0, len(c.closed))
	for _, is := range c.closed {
		out = append(out, is)
	}
	sort.Slice(out, func(i, j int) bool { return out[i].Number < out[j].Number })
	return out
}

// trim drops the lowest numbers over the cap. The caller holds c.mu.
func (c *IssueCache) trim() {
	if len(c.m) <= IssueCacheCap {
		return
	}
	nums := make([]int, 0, len(c.m))
	for n := range c.m {
		nums = append(nums, n)
	}
	sort.Ints(nums)
	for _, n := range nums[:len(nums)-IssueCacheCap] {
		delete(c.m, n)
	}
}

// SetBlockers records the blockers read for issue n (none clears them). The
// list is capped so a hostile dependency list cannot grow the cache.
func (c *IssueCache) SetBlockers(n int, bs []Blocker) {
	if n <= 0 {
		return
	}
	if len(bs) > 20 {
		bs = bs[:20]
	}
	bs = append([]Blocker(nil), bs...)
	c.mu.Lock()
	defer c.mu.Unlock()
	if len(bs) == 0 {
		delete(c.deps, n)
	} else if len(c.deps) < 4*IssueCacheCap || c.deps[n] != nil {
		c.deps[n] = bs
	}
	if e, ok := c.m[n]; ok {
		e.Blockers = bs
		if len(bs) == 0 {
			e.Blockers = nil
		}
		c.m[n] = e
	}
	if e, ok := c.closed[n]; ok {
		e.Blockers = bs
		if len(bs) == 0 {
			e.Blockers = nil
		}
		c.closed[n] = e
	}
}

// Remove drops issue n from the open set (it was seen closed). Its blockers
// stay known so the closed entry can show them.
func (c *IssueCache) Remove(n int) {
	c.mu.Lock()
	delete(c.m, n)
	c.mu.Unlock()
}

// View returns the cached issues by number and the "as of" stamp. Entries
// not seen for an hour are dropped.
func (c *IssueCache) View(now time.Time) ([]CachedIssue, time.Time) {
	c.mu.Lock()
	defer c.mu.Unlock()
	out := make([]CachedIssue, 0, len(c.m))
	for n, e := range c.m {
		if now.Sub(e.seen) > issueTTL {
			delete(c.m, n)
			continue
		}
		out = append(out, e.CachedIssue)
	}
	sort.Slice(out, func(i, j int) bool { return out[i].Number < out[j].Number })
	return out, c.asOf
}

func cut(s string, n int) string {
	if utf8.RuneCountInString(s) <= n {
		return s
	}
	return string([]rune(s)[:n])
}
