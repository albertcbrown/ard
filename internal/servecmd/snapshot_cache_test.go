package servecmd

import (
	"context"
	"errors"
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

type issueReader struct {
	github.Reader
	issue github.Issue
	err   error
}

func (r issueReader) GetIssue(context.Context, int) (github.Issue, error) { return r.issue, r.err }
func (r issueReader) ListIssues(context.Context, github.ListIssuesOpts) ([]github.Issue, error) {
	return []github.Issue{r.issue}, r.err
}

func TestCachingReaderGetAndList(t *testing.T) {
	now := time.Date(2026, 12, 9, 10, 0, 0, 0, time.UTC)
	cache := snapshot.NewIssueCache()
	cache.Add(now, snapshot.CachedIssue{Number: 7, Labels: []string{"ard:pending"}})
	mk := func(rd issueReader) *cachingReader {
		return &cachingReader{cache: cache, now: func() time.Time { return now }, Reader: rd}
	}
	ctx := context.Background()
	open := github.Issue{Number: 7, State: github.StateOpen, Labels: []string{"ard:approved", "bug"}}
	if _, err := mk(issueReader{issue: open}).GetIssue(ctx, 7); err != nil {
		t.Fatal(err)
	}
	got, _ := cache.View(now)
	if len(got) != 1 || len(got[0].Labels) != 1 || got[0].Labels[0] != "ard:approved" {
		t.Fatalf("labels not refreshed: %+v", got)
	}
	closed := open
	closed.State = github.StateClosed
	if _, err := mk(issueReader{issue: closed, err: errors.New("boom")}).GetIssue(ctx, 7); err == nil {
		t.Fatal("error must pass through")
	}
	if got, _ := cache.View(now); len(got) != 1 {
		t.Fatalf("an error must leave the cache alone: %+v", got)
	}
	if _, err := mk(issueReader{issue: closed}).GetIssue(ctx, 7); err != nil {
		t.Fatal(err)
	}
	if got, _ := cache.View(now); len(got) != 0 {
		t.Fatalf("closed issue stayed: %+v", got)
	}
	cache.Add(now, snapshot.CachedIssue{Number: 7})
	if _, err := mk(issueReader{issue: closed}).ListIssues(ctx, github.ListIssuesOpts{}); err != nil {
		t.Fatal(err)
	}
	if got, _ := cache.View(now); len(got) != 0 {
		t.Fatalf("closed issue stayed after ListIssues: %+v", got)
	}
}
