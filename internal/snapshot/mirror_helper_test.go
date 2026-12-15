package snapshot

import (
	"fmt"
	"strings"
	"time"

	"github.com/albertcbrown/ard/internal/github"
	"github.com/albertcbrown/ard/internal/mirror"
)

// testCache is a mirror filled from CachedIssue values, so snapshot tests
// can state their issues in the shape the UI reads.
type testCache struct{ *mirror.Mirror }

func NewIssueCache() *testCache {
	m := mirror.New(time.Now)
	m.MarkLoaded()
	return &testCache{m}
}

func toGitHub(c CachedIssue, state github.State) github.Issue {
	ls := c.AllLabels
	if len(ls) == 0 {
		ls = c.Labels
	}
	is := github.Issue{Number: c.Number, Title: c.Title, Body: c.Body, Author: c.Author, Labels: ls,
		Assignees: c.Assignees, State: state, StateReason: github.StateReason(c.StateReason), UpdatedAt: c.UpdatedAt}
	if !c.ClosedAt.IsZero() {
		t := c.ClosedAt
		is.ClosedAt = &t
	}
	return is
}

func (c *testCache) Add(now time.Time, issues ...CachedIssue) {
	c.MarkPoll(now)
	for _, is := range issues {
		c.Apply([]github.Issue{toGitHub(is, github.StateOpen)}, now)
		c.Mirror.SetBlockers(is.Number, toEdges(is.Blockers))
	}
}

func (c *testCache) Replace(now time.Time, issues []CachedIssue) { c.Add(now, issues...) }

func (c *testCache) ReplaceClosed(issues []CachedIssue) {
	for _, is := range issues {
		when := is.ClosedAt
		if when.IsZero() {
			when = is.UpdatedAt
		}
		c.Apply([]github.Issue{toGitHub(is, github.StateClosed)}, when)
		c.Mirror.SetBlockers(is.Number, toEdges(is.Blockers))
	}
}

func (c *testCache) SetBlockers(n int, bs []Blocker) { c.Mirror.SetBlockers(n, toEdges(bs)) }

func (c *testCache) View(time.Time) ([]CachedIssue, time.Time) {
	return IssuesFromMirror(c.Open()), c.LastPoll()
}

func toEdges(bs []Blocker) []mirror.Edge {
	var out []mirror.Edge
	for _, b := range bs {
		var e mirror.Edge
		name := b.Name
		if i := strings.Index(name, "#"); i > 0 {
			e.Repo, name = name[:i], name[i+1:]
		} else {
			name = strings.TrimPrefix(name, "#")
		}
		// A non-numeric name deliberately leaves Number at 0.
		_, _ = fmt.Sscanf(name, "%d", &e.Number)
		e.State, e.Reason = b.State, b.Reason
		out = append(out, e)
	}
	return out
}
