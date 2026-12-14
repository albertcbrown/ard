package snapshot

import (
	"strings"
	"time"
	"unicode/utf8"

	"github.com/albertcbrown/ard/internal/labels"
	"github.com/albertcbrown/ard/internal/mirror"
)

const (
	// maxTitleRunes bounds a title. Titles are raw; the UI cleans them.
	maxTitleRunes = 200
	// maxAuthorRunes bounds an author login.
	maxAuthorRunes = 100
	// ClosedWindow is how far back closed issues are kept (the mirror's window).
	ClosedWindow = mirror.ClosedKeep
)

// MirrorSource is the issue mirror as the snapshot reads it.
type MirrorSource interface {
	Open() []mirror.Item
	Closed() []mirror.Item
	LastPoll() time.Time
	Loaded() bool
}

// CachedIssue is an issue as the mirror last saw it. Labels holds the ard:
// labels only.
type CachedIssue struct {
	Number int
	Title  string // raw and untrusted: the UI passes it through Clean
	Labels []string
	// AllLabels holds every label, raw; Assignees the GitHub logins. Both are
	// untrusted text for the UI to clean.
	AllLabels []string
	Assignees []string
	UpdatedAt time.Time
	Body      string // raw and untrusted, capped at 16 KB; the UI cleans it
	// Author is the reporter's login (raw, untrusted); PR is the pull request
	// number when known, else 0.
	Author string
	PR     int
	// Blockers are the issue's native "Blocked by" dependencies. Empty when
	// none are known.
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

// cachedFromItem converts a mirror item (issues only; callers skip PRs).
func cachedFromItem(it mirror.Item) CachedIssue {
	var ard []string
	for _, l := range it.Labels {
		if strings.HasPrefix(strings.ToLower(l), labels.Prefix) {
			ard = append(ard, l)
		}
	}
	c := CachedIssue{
		Number: it.Number, Title: cut(it.Title, maxTitleRunes), Body: it.Body,
		Author: cut(it.Author, maxAuthorRunes), Labels: ard, AllLabels: it.Labels,
		Assignees: it.Assignees, UpdatedAt: it.UpdatedAt, ClosedAt: it.ClosedAt,
		StateReason: it.StateReason,
	}
	for _, e := range it.BlockedBy {
		name := "#" + itoa(e.Number)
		if e.Repo != "" {
			name = e.Repo + name
		}
		c.Blockers = append(c.Blockers, Blocker{Name: name, State: e.State, Reason: e.Reason})
	}
	return c
}

func itoa(n int) string {
	if n == 0 {
		return "0"
	}
	var b []byte
	for ; n > 0; n /= 10 {
		b = append([]byte{byte('0' + n%10)}, b...)
	}
	return string(b)
}

// IssuesFromMirror converts mirror items to cached issues, skipping pull requests.
func IssuesFromMirror(items []mirror.Item) []CachedIssue {
	out := make([]CachedIssue, 0, len(items))
	for _, it := range items {
		if !it.IsPR {
			out = append(out, cachedFromItem(it))
		}
	}
	return out
}

func (t *Taker) openIssues() []CachedIssue {
	if t.s.Mirror == nil {
		return nil
	}
	return IssuesFromMirror(t.s.Mirror.Open())
}

func (t *Taker) closedIssues() []CachedIssue {
	if t.s.Mirror == nil {
		return nil
	}
	return IssuesFromMirror(t.s.Mirror.Closed())
}

func cut(s string, n int) string {
	if utf8.RuneCountInString(s) <= n {
		return s
	}
	return string([]rune(s)[:n])
}
