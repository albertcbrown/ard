// Package mirrortest gives loop tests a candidate source that mirrors a fake
// GitHub on every call, so tests need not keep a mirror in step by hand.
package mirrortest

import (
	"context"
	"time"

	"github.com/albertcbrown/ard/internal/github"
	"github.com/albertcbrown/ard/internal/mirror"
)

// Lister is the part of a GitHub client Live reads.
type Lister interface {
	ListIssues(ctx context.Context, o github.ListIssuesOpts) ([]github.Issue, error)
}

// Live builds a fresh, loaded mirror from L on each call. Blocked-by edges
// are unknown unless Edges is set: Edges(n) returns the edges to store for
// issue n, which marks them known (nil means none).
type Live struct {
	L     Lister
	Edges func(n int) []mirror.Edge
}

func (l Live) build() *mirror.Mirror { return l.buildState(github.StateOpen) }

func (l Live) buildState(st github.State) *mirror.Mirror {
	m := mirror.New(nil)
	items, _ := l.L.ListIssues(context.Background(), github.ListIssuesOpts{State: st, IncludePRs: true})
	m.Apply(items, time.Now())
	if l.Edges != nil {
		for _, is := range items {
			m.SetBlockers(is.Number, l.Edges(is.Number))
		}
	}
	m.MarkLoaded()
	return m
}

// Loaded is always true.
func (l Live) Loaded() bool { return true }

// Candidates selects from the current state of L.
func (l Live) Candidates(f mirror.Filter) []mirror.Item { return l.build().Candidates(f) }

// Get returns item n from the current state of L.
func (l Live) Get(n int) (mirror.Item, bool) { return l.build().Get(n) }

// All returns every issue of L, open and closed.
func (l Live) All() []mirror.Item { return l.buildState(github.StateAll).All() }

// EdgeSource is the part of the fake GitHub FakeEdges reads.
type EdgeSource interface {
	PeekBlockedBy(n int) []github.IssueRef
}

// FakeEdges returns a Live.Edges function that mirrors the fake's blocked-by
// edges. r is any value; one that is not an EdgeSource gives no edges.
func FakeEdges(r any) func(n int) []mirror.Edge {
	src, _ := r.(EdgeSource)
	return func(n int) []mirror.Edge {
		if src == nil {
			return nil
		}
		var out []mirror.Edge
		for _, ref := range src.PeekBlockedBy(n) {
			out = append(out, mirror.Edge{Repo: ref.Repo, Number: ref.Number, State: string(ref.State), Reason: string(ref.StateReason)})
		}
		return out
	}
}
