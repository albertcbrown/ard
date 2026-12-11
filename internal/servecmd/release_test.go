package servecmd

import (
	"context"
	"strings"
	"testing"

	"github.com/albertcbrown/ard/internal/github"
	"github.com/albertcbrown/ard/internal/github/fake"
)

func TestReleaseWaiting(t *testing.T) {
	ctx := context.Background()
	f := fake.New()
	n := f.SeedIssue(github.Issue{Title: "t", Labels: []string{"ard:waiting", "ard:approved", "ard:triage:engineer:done", "ard:triage:lead:done"}})
	for range 2 { // a retry after a crash is safe
		if err := releaseWaiting(ctx, f, n); err != nil {
			t.Fatal(err)
		}
	}
	is, err := f.GetIssue(ctx, n)
	if err != nil {
		t.Fatal(err)
	}
	got := strings.Join(is.Labels, ",")
	for _, gone := range []string{"ard:waiting", "ard:approved", "ard:triage:engineer:done"} {
		if strings.Contains(got, gone) {
			t.Errorf("%s still present: %s", gone, got)
		}
	}
	for _, kept := range []string{"ard:triage:engineer", "ard:triage:lead:done"} {
		if !strings.Contains(got, kept) {
			t.Errorf("%s missing: %s", kept, got)
		}
	}
}
