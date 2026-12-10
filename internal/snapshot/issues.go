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
)

// CachedIssue is an open issue as the loops' searches last saw it. Labels
// holds the ard: labels only.
type CachedIssue struct {
	Number int
	Title  string // raw and untrusted: the UI passes it through Clean
	Labels []string
	Body   string // raw and untrusted, capped at maxBodyRunes; the UI cleans it
}

type cachedEntry struct {
	CachedIssue
	seen time.Time
}

// IssueCache is the controller-side cache of open issues. The loops' existing
// searches fill it, so the UI never calls GitHub. It is bounded and safe for
// concurrent use.
type IssueCache struct {
	mu   sync.Mutex
	m    map[int]cachedEntry
	asOf time.Time
}

// NewIssueCache returns an empty cache.
func NewIssueCache() *IssueCache { return &IssueCache{m: map[int]cachedEntry{}} }

// Add records issues seen open at now, replacing earlier entries of the same
// number. Over the cap, the lowest numbers are dropped.
func (c *IssueCache) Add(now time.Time, issues ...CachedIssue) {
	c.mu.Lock()
	defer c.mu.Unlock()
	for _, is := range issues {
		if is.Number <= 0 {
			continue
		}
		is.Title = cut(is.Title, maxTitleRunes)
		is.Body = cut(is.Body, maxBodyRunes)
		is.Labels = append([]string(nil), is.Labels...)
		c.m[is.Number] = cachedEntry{CachedIssue: is, seen: now}
	}
	if now.After(c.asOf) {
		c.asOf = now
	}
	if len(c.m) > IssueCacheCap {
		nums := make([]int, 0, len(c.m))
		for n := range c.m {
			nums = append(nums, n)
		}
		sort.Ints(nums)
		for _, n := range nums[:len(nums)-IssueCacheCap] {
			delete(c.m, n)
		}
	}
}

// Remove drops issue n (it was seen closed).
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
