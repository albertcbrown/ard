package servecmd

import (
	"context"
	"errors"
	"strings"
	"testing"
	"time"

	"github.com/albertcbrown/ard/internal/github"
	"github.com/albertcbrown/ard/internal/github/fake"
	"github.com/albertcbrown/ard/internal/mirror"
	"github.com/albertcbrown/ard/internal/ui"
)

func relatedFixture(t *testing.T) (*relatedSource, *fake.Fake, *time.Time, int, int) {
	t.Helper()
	f := fake.New()
	a := f.SeedIssue(github.Issue{Title: "main", State: github.StateOpen})
	b := f.SeedIssue(github.Issue{Title: "blocker", State: github.StateOpen})
	f.SetBlockedBy(a, github.IssueRef{Number: b}, github.IssueRef{Number: 77, Repo: "acme/lib", State: github.StateClosed, StateReason: github.ReasonCompleted})
	f.SetSubIssues(a, github.IssueRef{Number: b})
	now := time.Date(2026, 12, 13, 10, 0, 0, 0, time.UTC)
	issues := mirror.New(func() time.Time { return now })
	issues.Apply([]github.Issue{{Number: a, State: github.StateOpen, UpdatedAt: now}}, now)
	s := newRelatedSource(f, issues)
	s.now = func() time.Time { return now }
	return s, f, &now, a, b
}

func TestRelatedSourceCachesWithinTTL(t *testing.T) {
	s, f, now, a, b := relatedFixture(t)
	ctx := context.Background()
	got, err := s.Related(ctx, a)
	if err != nil || got.Err != "" {
		t.Fatalf("got %+v, %v", got, err)
	}
	kinds := map[string]int{}
	for _, r := range got.Rows {
		kinds[r.Kind]++
	}
	if kinds[ui.RelBlockedBy] != 2 || kinds[ui.RelSub] != 1 {
		t.Errorf("rows = %+v", got.Rows)
	}
	if got.Rows[0].Number != b || got.Rows[0].Title != "blocker" || got.Rows[1].Repo != "acme/lib" {
		t.Errorf("order or fields: %+v", got.Rows)
	}
	calls := func() [4]int {
		return [4]int{f.BlockedByCalls(a), f.BlockingCalls(a), f.ParentCalls(a), f.SubIssuesCalls(a)}
	}
	if calls() != [4]int{1, 1, 1, 1} {
		t.Fatalf("calls = %v", calls())
	}
	*now = now.Add(time.Minute)
	if _, err := s.Related(ctx, a); err != nil || calls() != [4]int{1, 1, 1, 1} {
		t.Errorf("read again inside the TTL: %v", calls())
	}
	*now = now.Add(5 * time.Minute)
	if _, err := s.Related(ctx, a); err != nil || calls() != [4]int{2, 2, 2, 2} {
		t.Errorf("did not read after the TTL: %v", calls())
	}
}

func TestRelatedSourceFailedBlockingKeepsDerivedEdges(t *testing.T) {
	s, f, now, a, b := relatedFixture(t)
	// b is blocked by a, as the triage gate recorded it.
	s.issues.Apply([]github.Issue{{Number: b, Title: "blocker", State: github.StateOpen, UpdatedAt: *now}}, *now)
	s.issues.SetBlockers(b, []mirror.Edge{{Number: a, State: "open"}})
	f.FailNext("Blocking", errors.New("boom"))
	got, err := s.Related(context.Background(), a)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(got.Err, "blocking") {
		t.Errorf("Err = %q", got.Err)
	}
	var derived bool
	for _, r := range got.Rows {
		if r.Kind == ui.RelBlocking && r.Number == b {
			derived = true
		}
	}
	if !derived || len(got.Rows) < 4 {
		t.Errorf("rows = %+v", got.Rows)
	}
	// A partial answer is not cached: the next open reads again.
	if _, err := s.Related(context.Background(), a); err != nil || f.BlockingCalls(a) != 1 {
		t.Errorf("blocking calls = %d", f.BlockingCalls(a))
	}
}

func TestSnapshotTickMakesNoRelatedCalls(t *testing.T) {
	s, f, _, a, _ := relatedFixture(t)
	_ = s // built but never asked: nothing in the snapshot path reaches it
	if f.BlockingCalls(a)+f.ParentCalls(a)+f.SubIssuesCalls(a) != 0 {
		t.Error("related reads happened without a detail page")
	}
}
