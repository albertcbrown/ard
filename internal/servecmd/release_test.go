package servecmd

import (
	"context"
	"errors"
	"strings"
	"testing"
	"time"

	"github.com/albertcbrown/ard/internal/controller"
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

func TestReleaseTriageWaiting(t *testing.T) {
	ctx := context.Background()
	closed := func(n int) github.IssueRef { return github.IssueRef{Number: n, State: github.StateClosed} }
	seed := func(f *fake.Fake, ls ...string) int {
		return f.SeedIssue(github.Issue{Title: "t", Labels: ls})
	}
	labelsOf := func(t *testing.T, f *fake.Fake, n int) string {
		t.Helper()
		is, err := f.GetIssue(ctx, n)
		if err != nil {
			t.Fatal(err)
		}
		return strings.Join(is.Labels, ",")
	}
	t.Run("lead and engineer re-requested", func(t *testing.T) {
		f := fake.New()
		ls := []string{"ard:waiting", "ard:approved", "ard:pending", "ard:triage:engineer:done", "ard:triage:architect"}
		n := seed(f, ls...)
		read := func(context.Context, int) ([]github.IssueRef, error) { return []github.IssueRef{closed(5)}, nil }
		if err := releaseTriageWaiting(ctx, f, read, n, ls); err != nil {
			t.Fatal(err)
		}
		got := labelsOf(t, f, n)
		for _, gone := range []string{"ard:waiting", "ard:approved", "ard:triage:engineer:done"} {
			if strings.Contains(got, gone) {
				t.Errorf("%s still present: %s", gone, got)
			}
		}
		for _, kept := range []string{"ard:pending", "ard:triage:architect", "ard:triage:engineer"} {
			if !strings.Contains(got, kept) {
				t.Errorf("%s missing: %s", kept, got)
			}
		}
	})
	t.Run("engineer never requested is not requested", func(t *testing.T) {
		f := fake.New()
		ls := []string{"ard:waiting", "ard:triage:architect"}
		n := seed(f, ls...)
		read := func(context.Context, int) ([]github.IssueRef, error) { return nil, nil }
		if err := releaseTriageWaiting(ctx, f, read, n, ls); err != nil {
			t.Fatal(err)
		}
		if got := labelsOf(t, f, n); strings.Contains(got, "ard:triage:engineer") || strings.Contains(got, "ard:waiting") {
			t.Errorf("labels: %s", got)
		}
	})
	t.Run("open blocker or failed read does nothing", func(t *testing.T) {
		ls := []string{"ard:waiting", "ard:pending"}
		for name, read := range map[string]func(context.Context, int) ([]github.IssueRef, error){
			"open": func(context.Context, int) ([]github.IssueRef, error) {
				return []github.IssueRef{{Number: 5, State: github.StateOpen}}, nil
			},
			"failed": func(context.Context, int) ([]github.IssueRef, error) { return nil, errors.New("boom") },
		} {
			f := fake.New()
			n := seed(f, ls...)
			_ = releaseTriageWaiting(ctx, f, read, n, ls)
			if got := labelsOf(t, f, n); !strings.Contains(got, "ard:waiting") {
				t.Errorf("%s: waiting removed: %s", name, got)
			}
		}
	})
}

func TestDropTriageWaiting(t *testing.T) {
	ctx := context.Background()
	f := fake.New()
	n := f.SeedIssue(github.Issue{Title: "t", Labels: []string{"ard:waiting", "ard:pending"}})
	if err := dropTriageWaiting(ctx, f, n, []controller.Drop{{Number: 7, Reason: github.ReasonNotPlanned}}); err != nil {
		t.Fatal(err)
	}
	is, _ := f.GetIssue(ctx, n)
	got := strings.Join(is.Labels, ",")
	if strings.Contains(got, "ard:waiting") || !strings.Contains(got, "ard:needs-human") {
		t.Errorf("labels: %s", got)
	}
	cs, _ := f.ListComments(ctx, n, time.Time{})
	if len(cs) != 1 || !strings.Contains(cs[0].Body, "#7 was closed as not planned") {
		t.Errorf("comments: %+v", cs)
	}
}

func TestApprovalReleaseChoosesByLabels(t *testing.T) {
	ctx := context.Background()
	closed := func(context.Context, int) ([]github.IssueRef, error) {
		return []github.IssueRef{{Number: 5, State: github.StateClosed}}, nil
	}
	run := func(ls []string, blockedBy func(context.Context, int) ([]github.IssueRef, error)) map[string]bool {
		f := fake.New()
		n := f.SeedIssue(github.Issue{Title: "t", Labels: ls})
		rel := approvalRelease(f, blockedBy, func(int) ([]string, bool) { return ls, true })
		if err := rel(ctx, n); err != nil {
			t.Fatal(err)
		}
		is, err := f.GetIssue(ctx, n)
		if err != nil {
			t.Fatal(err)
		}
		m := map[string]bool{}
		for _, l := range is.Labels {
			m[l] = true
		}
		return m
	}
	// Triage-waiting: the lead is re-requested (ard:pending kept), waiting removed.
	got := run([]string{"ard:waiting", "ard:pending"}, closed)
	if got["ard:waiting"] || !got["ard:pending"] {
		t.Errorf("triage release labels = %v", got)
	}
	// Triage-waiting without a reader is left alone, and does not panic.
	if got := run([]string{"ard:waiting", "ard:pending"}, nil); !got["ard:waiting"] {
		t.Errorf("no reader: labels = %v", got)
	}
	// Gate-waiting takes the gate release, which needs no reader.
	got = run([]string{"ard:waiting", "ard:approved", "ard:triage:engineer:done", "ard:triage:lead:done"}, nil)
	if got["ard:waiting"] || got["ard:approved"] || !got["ard:triage:engineer"] {
		t.Errorf("gate release labels = %v", got)
	}
}
