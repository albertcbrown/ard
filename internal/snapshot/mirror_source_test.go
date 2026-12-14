package snapshot

import (
	"context"
	"fmt"
	"testing"
	"time"

	"github.com/albertcbrown/ard/internal/github"
	"github.com/albertcbrown/ard/internal/mirror"
)

func TestMirrorFeedsSnapshotWithoutCap(t *testing.T) {
	at := time.Date(2026, 3, 10, 0, 30, 0, 0, time.UTC)
	m := mirror.New(func() time.Time { return at })
	var items []github.Issue
	for i := 1; i <= 350; i++ {
		items = append(items, github.Issue{Number: i, Title: fmt.Sprint("t", i), State: github.StateOpen, UpdatedAt: at, Labels: []string{"bug"}})
	}
	items = append(items, github.Issue{Number: 400, IsPR: true, State: github.StateOpen, UpdatedAt: at})
	m.Apply(items, at)
	m.SetBlockers(5, []mirror.Edge{{Number: 3, State: "open"}, {Repo: "o/r", Number: 9}})
	m.MarkPoll(at)

	snap := New(Sources{Mirror: m, Now: func() time.Time { return at }}).Take(context.Background())
	if snap.IssuesLoaded {
		t.Error("IssuesLoaded before MarkLoaded")
	}
	if len(snap.Open) != 350 {
		t.Fatalf("open = %d, want all 350 and no PR", len(snap.Open))
	}
	if !snap.OpenAsOf.Equal(at) {
		t.Errorf("OpenAsOf = %v", snap.OpenAsOf)
	}
	m.MarkLoaded()
	snap = New(Sources{Mirror: m, Now: func() time.Time { return at }}).Take(context.Background())
	if !snap.IssuesLoaded {
		t.Error("IssuesLoaded false after MarkLoaded")
	}
	c := IssuesFromMirror(m.Open())[4]
	if len(c.Blockers) != 2 || c.Blockers[0].Name != "#3" || c.Blockers[1].Name != "o/r#9" {
		t.Errorf("blockers = %+v", c.Blockers)
	}
}
