package servecmd

import (
	"context"
	"testing"
	"time"

	"github.com/albertcbrown/ard/internal/github"
	"github.com/albertcbrown/ard/internal/snapshot"
)

type searchReader struct {
	github.Reader
	hits []github.Issue
}

func (r searchReader) SearchIssues(context.Context, string, github.SearchOpts) ([]github.Issue, error) {
	return r.hits, nil
}

func TestCachingReaderFillsCache(t *testing.T) {
	now := time.Date(2026, 12, 9, 10, 0, 0, 0, time.UTC)
	cache := snapshot.NewIssueCache()
	r := &cachingReader{cache: cache, now: func() time.Time { return now }, Reader: searchReader{hits: []github.Issue{
		{Number: 1, Title: "a", Body: "the body", State: github.StateOpen, Labels: []string{"ard:hold", "bug"}},
		{Number: 2, Title: "pr", State: github.StateOpen, IsPR: true},
		{Number: 3, Title: "closed", State: github.StateClosed},
	}}}
	cache.Add(now, snapshot.CachedIssue{Number: 3})
	hits, err := r.SearchIssues(context.Background(), "q", github.SearchOpts{})
	if err != nil || len(hits) != 3 {
		t.Fatalf("hits = %d, err = %v (the search result must pass through)", len(hits), err)
	}
	got, asOf := cache.View(now)
	if len(got) != 1 || got[0].Number != 1 || len(got[0].Labels) != 1 || got[0].Labels[0] != "ard:hold" || !asOf.Equal(now) || got[0].Body != "the body" {
		t.Fatalf("cache = %+v as of %v", got, asOf)
	}
}
