package servecmd

import (
	"context"
	"errors"
	"slices"
	"strings"
	"testing"

	"github.com/albertcbrown/ard/internal/effects"
	"github.com/albertcbrown/ard/internal/github"
	"github.com/albertcbrown/ard/internal/github/fake"
	"github.com/albertcbrown/ard/internal/labels"
)

func labelsOf(t *testing.T, f *fake.Fake, n int) []string {
	t.Helper()
	is, err := f.GetIssue(t.Context(), n)
	if err != nil {
		t.Fatal(err)
	}
	return is.Labels
}

func holdFixture() (*fake.Fake, int, int, int) {
	f := fake.New()
	issue := f.SeedIssue(github.Issue{Title: "x", State: github.StateOpen, Labels: []string{"ard:needs-human", "ard:executor:failed", "ard:tests:failed", "ard:hold"}})
	pr := f.SeedPR(github.PullRequest{Title: "p", State: github.StateOpen, HeadRef: "worker/engineer-1-thing", Labels: []string{"ard:needs-human", "ard:hold"}})
	other := f.SeedPR(github.PullRequest{Title: "o", State: github.StateOpen, HeadRef: "worker/engineer-99-other", Labels: []string{"ard:needs-human"}})
	return f, issue, pr, other
}

func TestHoldFnRelease(t *testing.T) {
	f, issue, pr, other := holdFixture()
	if issue != 1 {
		t.Fatalf("fixture issue number %d, branch assumes 1", issue)
	}
	var wakes int
	fn := holdFn(effects.NewLive(f, nil, nil), f, func(string, ...string) { wakes++ })
	line, err := fn(issue, labels.NeedsHuman, true)
	if err != nil {
		t.Fatal(err)
	}
	if want := "released #1 (and PR #2)"; line != want {
		t.Fatalf("line %q, want %q", line, want)
	}
	if got := labelsOf(t, f, issue); slices.Contains(got, "ard:needs-human") || !slices.Contains(got, "ard:executor:failed") || !slices.Contains(got, "ard:tests:failed") || !slices.Contains(got, "ard:hold") {
		t.Fatalf("issue labels %v", got)
	}
	if got := labelsOf(t, f, pr); slices.Contains(got, "ard:needs-human") || !slices.Contains(got, "ard:hold") {
		t.Fatalf("pr labels %v", got)
	}
	if got := labelsOf(t, f, other); !slices.Contains(got, "ard:needs-human") {
		t.Fatalf("other issue's PR changed: %v", got)
	}
	if wakes != 1 {
		t.Fatalf("wakes %d", wakes)
	}
}

func TestHoldFnReleaseNoPR(t *testing.T) {
	f := fake.New()
	n := f.SeedIssue(github.Issue{Title: "x", State: github.StateOpen, Labels: []string{"ard:needs-human"}})
	line, err := holdFn(effects.NewLive(f, nil, nil), f, nil)(n, labels.NeedsHuman, true)
	if err != nil || line != "released #1" {
		t.Fatalf("%q %v", line, err)
	}
}

func TestHoldFnHoldIssueOnly(t *testing.T) {
	f := fake.New()
	n := f.SeedIssue(github.Issue{Title: "x", State: github.StateOpen})
	pr := f.SeedPR(github.PullRequest{Title: "p", State: github.StateOpen, HeadRef: "worker/engineer-1-thing"})
	line, err := holdFn(effects.NewLive(f, nil, nil), f, nil)(n, labels.NeedsHuman, false)
	if err != nil || line != "held #1" {
		t.Fatalf("%q %v", line, err)
	}
	if !slices.Contains(labelsOf(t, f, n), "ard:needs-human") {
		t.Fatal("issue not held")
	}
	if len(labelsOf(t, f, pr)) != 0 {
		t.Fatal("PR was labeled")
	}
}

func TestHoldFnDryRun(t *testing.T) {
	for _, release := range []bool{true, false} {
		f, issue, pr, _ := holdFixture()
		dry, err := effects.NewDryRun(effects.DryRunOptions{})
		if err != nil {
			t.Fatal(err)
		}
		beforeI, beforePR := slices.Clone(labelsOf(t, f, issue)), slices.Clone(labelsOf(t, f, pr))
		line, err := holdFn(dry, f, func(string, ...string) { t.Fatal("woke in dry-run") })(issue, labels.NeedsHuman, release)
		if err != nil || !strings.HasPrefix(line, "dry-run: would ") {
			t.Fatalf("%q %v", line, err)
		}
		if !slices.Equal(beforeI, labelsOf(t, f, issue)) || !slices.Equal(beforePR, labelsOf(t, f, pr)) {
			t.Fatal("dry-run changed labels")
		}
	}
}

type failLister struct{}

func (failLister) ListPRs(_ context.Context, _ github.ListPRsOpts) ([]github.PullRequest, error) {
	return nil, errors.New("boom")
}

func TestHoldFnListError(t *testing.T) {
	f := fake.New()
	n := f.SeedIssue(github.Issue{Title: "x", State: github.StateOpen, Labels: []string{"ard:needs-human"}})
	_, err := holdFn(effects.NewLive(f, nil, nil), failLister{}, nil)(n, labels.NeedsHuman, true)
	if err == nil || !strings.Contains(err.Error(), "boom") || !strings.Contains(err.Error(), "#1") {
		t.Fatalf("err %v", err)
	}
}

func TestHoldFnHoldLabel(t *testing.T) {
	f, issue, pr, other := holdFixture()
	f2 := fake.New()
	n := f2.SeedIssue(github.Issue{Title: "x", State: github.StateOpen, Labels: []string{"ard:needs-human"}})
	p := f2.SeedPR(github.PullRequest{Title: "p", State: github.StateOpen, HeadRef: "worker/engineer-1-thing"})
	line, err := holdFn(effects.NewLive(f2, nil, nil), failLister{}, nil)(n, labels.Hold, false)
	if err != nil || line != "held #1" {
		t.Fatalf("%q %v", line, err)
	}
	if got := labelsOf(t, f2, n); !slices.Contains(got, "ard:hold") || !slices.Contains(got, "ard:needs-human") {
		t.Fatalf("issue labels %v", got)
	}
	if len(labelsOf(t, f2, p)) != 0 {
		t.Fatal("PR was labeled")
	}
	_, _, _ = f, pr, other
	_ = issue
}

func TestHoldFnReleaseHoldLabel(t *testing.T) {
	f, issue, pr, other := holdFixture()
	var wakes int
	fn := holdFn(effects.NewLive(f, nil, nil), failLister{}, func(string, ...string) { wakes++ })
	line, err := fn(issue, labels.Hold, true)
	if err != nil || line != "released hold on #1" {
		t.Fatalf("%q %v", line, err)
	}
	got := labelsOf(t, f, issue)
	if slices.Contains(got, "ard:hold") || !slices.Contains(got, "ard:needs-human") || !slices.Contains(got, "ard:executor:failed") || !slices.Contains(got, "ard:tests:failed") {
		t.Fatalf("issue labels %v", got)
	}
	if got := labelsOf(t, f, pr); !slices.Contains(got, "ard:hold") || !slices.Contains(got, "ard:needs-human") {
		t.Fatalf("pr labels %v", got)
	}
	if got := labelsOf(t, f, other); !slices.Equal(got, []string{"ard:needs-human"}) {
		t.Fatalf("other PR %v", got)
	}
	if wakes != 1 {
		t.Fatalf("wakes %d", wakes)
	}
}

func TestHoldFnHoldLabelDryRun(t *testing.T) {
	for _, release := range []bool{true, false} {
		f, issue, pr, _ := holdFixture()
		dry, err := effects.NewDryRun(effects.DryRunOptions{})
		if err != nil {
			t.Fatal(err)
		}
		beforeI, beforePR := slices.Clone(labelsOf(t, f, issue)), slices.Clone(labelsOf(t, f, pr))
		line, err := holdFn(dry, f, func(string, ...string) { t.Fatal("woke in dry-run") })(issue, labels.Hold, release)
		if err != nil || !strings.HasPrefix(line, "dry-run: would ") {
			t.Fatalf("%q %v", line, err)
		}
		if !slices.Equal(beforeI, labelsOf(t, f, issue)) || !slices.Equal(beforePR, labelsOf(t, f, pr)) {
			t.Fatal("dry-run changed labels")
		}
	}
}

func TestHoldFnUnknownLabel(t *testing.T) {
	f := fake.New()
	n := f.SeedIssue(github.Issue{Title: "x", State: github.StateOpen})
	if _, err := holdFn(effects.NewLive(f, nil, nil), f, nil)(n, "ard:approved", false); err == nil {
		t.Fatal("want error")
	}
	if len(labelsOf(t, f, n)) != 0 {
		t.Fatal("labels changed")
	}
}

func TestHoldFnRetry(t *testing.T) {
	f, issue, _, _ := holdFixture()
	var wakes int
	fn := holdFn(effects.NewLive(f, nil, nil), f, func(string, ...string) { wakes++ })
	line, err := fn(issue, labels.ExecutorFailed, true)
	if err != nil {
		t.Fatal(err)
	}
	if want := "retried #1; the next worker tick picks it up"; line != want {
		t.Fatalf("line %q, want %q", line, want)
	}
	got := labelsOf(t, f, issue)
	if slices.Contains(got, "ard:executor:failed") || !slices.Contains(got, "ard:needs-human") || !slices.Contains(got, "ard:tests:failed") || !slices.Contains(got, "ard:hold") || wakes != 1 {
		t.Fatalf("labels %v wakes %d", got, wakes)
	}
	if _, err := fn(issue, labels.ExecutorFailed, false); err == nil {
		t.Fatal("hold of executor-failed should error")
	}
}

func TestHoldFnRetryDryRun(t *testing.T) {
	f, issue, _, _ := holdFixture()
	var wakes int
	dry, err := effects.NewDryRun(effects.DryRunOptions{})
	if err != nil {
		t.Fatal(err)
	}
	fn := holdFn(dry, f, func(string, ...string) { wakes++ })
	line, err := fn(issue, labels.ExecutorFailed, true)
	if err != nil || !strings.HasPrefix(line, "dry-run:") || wakes != 0 {
		t.Fatalf("line %q err %v wakes %d", line, err, wakes)
	}
	if !slices.Contains(labelsOf(t, f, issue), "ard:executor:failed") {
		t.Fatal("dry-run removed the label")
	}
}
