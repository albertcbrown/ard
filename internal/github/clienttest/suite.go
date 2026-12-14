// Package clienttest is a conformance suite for github.Client. It runs
// against the in-memory fake in unit tests and against the real client under
// the integration build tag, so the fake cannot drift from GitHub's behaviour.
// It imports testing and must be used only from tests.
package clienttest

import (
	"context"
	"errors"
	"fmt"
	"sort"
	"strings"
	"testing"
	"time"

	"github.com/albertcbrown/ard/internal/github"
)

// Option tunes Run.
type Option func(*config)

type config struct {
	newPR    func(t *testing.T, c github.Client) (n int, headSHA string)
	transfer func(t *testing.T, c github.Client, n int)
	// settle and every are the eventual-consistency deadline and poll
	// interval; zero settle means a single call.
	settle, every time.Duration
	pin           bool
	requiredCheck string
	rulesPrivate  bool
	pinCleanup    func(t *testing.T, c github.Client, n int)
}

// WithEventualConsistency makes the list assertions in ListIssuesFilters and
// IssuesAndPRsShareNumbers retry every interval until they match or timeout
// passes, then fail with the last result. Real GitHub's label and state
// filters lag a new write by tens of seconds; the fake needs no polling.
func WithEventualConsistency(timeout, interval time.Duration) Option {
	return func(cfg *config) { cfg.settle, cfg.every = timeout, interval }
}

// WithPin enables the PinIssue case. GitHub allows at most three pinned issues
// per repository and the client cannot unpin, so cleanup (if not nil) runs when
// the case ends, typically closing the issue.
func WithPin(cleanup func(t *testing.T, c github.Client, n int)) Option {
	return func(cfg *config) { cfg.pin, cfg.pinCleanup = true, cleanup }
}

// WithRequiredCheck declares that the repository's default branch requires the
// status check named ctx, so RequiredChecksRead asserts it is reported.
func WithRequiredCheck(ctx string) Option {
	return func(cfg *config) { cfg.requiredCheck = ctx }
}

// WithRulesUnavailable declares that the repository has no rules API (a
// free-plan private repository answers 403 "Upgrade to GitHub Pro or make this
// repository public"), so RequiredChecksRead asserts Available is false.
func WithRulesUnavailable() Option {
	return func(cfg *config) { cfg.rulesPrivate = true }
}

// listUntil calls list until ok accepts the result or the deadline passes,
// returning the last result. Without WithEventualConsistency it calls once.
func (cfg *config) listUntil(t *testing.T, list func() ([]github.Issue, error), ok func([]github.Issue) bool) []github.Issue {
	t.Helper()
	deadline := time.Now().Add(cfg.settle)
	for {
		got, err := list()
		if err != nil {
			t.Fatal(err)
		}
		if ok(got) || !time.Now().Add(cfg.every).Before(deadline) {
			return got
		}
		time.Sleep(cfg.every)
	}
}

// WithTransfer supplies a way to move issue n out of the repository, as an
// issue transfer does. The transfer case is skipped without it (a real transfer
// needs a second repository).
func WithTransfer(f func(t *testing.T, c github.Client, n int)) Option {
	return func(cfg *config) { cfg.transfer = f }
}

// WithPR supplies a way to obtain an open, mergeable PR and its head SHA. The
// merge-guard case is skipped without it (a real repo needs real commits).
func WithPR(f func(t *testing.T, c github.Client) (int, string)) Option {
	return func(cfg *config) { cfg.newPR = f }
}

// Run executes the suite. newClient must return a client on an isolated
// repository state for each call.
func Run(t *testing.T, newClient func(t *testing.T) github.Client, opts ...Option) {
	var cfg config
	for _, o := range opts {
		o(&cfg)
	}
	ctx := context.Background()
	uniq := fmt.Sprintf("ct%d", time.Now().UnixNano()%1e9)

	t.Run("CreateThenGet", func(t *testing.T) {
		c := newClient(t)
		in, err := c.CreateIssue(ctx, github.NewIssue{Title: "t1", Body: "b1", Labels: []string{uniq + "-a"}})
		if err != nil {
			t.Fatal(err)
		}
		got, err := c.GetIssue(ctx, in.Number)
		if err != nil {
			t.Fatal(err)
		}
		if got.Title != "t1" || got.Body != "b1" || got.State != github.StateOpen || got.IsPR {
			t.Errorf("got %+v", got)
		}
		if len(got.Labels) != 1 || got.Labels[0] != uniq+"-a" {
			t.Errorf("labels = %v", got.Labels)
		}
		if got.NodeID == "" || got.URL == "" {
			t.Errorf("missing node id or url: %+v", got)
		}
		_, err = c.GetIssue(ctx, 999999)
		if !errors.Is(err, github.ErrNotFound) {
			t.Errorf("missing issue err = %v", err)
		}
	})

	t.Run("LabelAddIsIdempotentAndAutoCreates", func(t *testing.T) {
		c := newClient(t)
		is := mustIssue(t, c, "labels")
		l := uniq + "-new"
		for i := 0; i < 2; i++ {
			if err := c.AddLabels(ctx, is.Number, l); err != nil {
				t.Fatal(err)
			}
		}
		got, _ := c.GetIssue(ctx, is.Number)
		if len(got.Labels) != 1 {
			t.Errorf("labels = %v, want exactly one", got.Labels)
		}
		if n := countEvents(t, c, is.Number, "labeled", l); n != 1 {
			t.Errorf("labeled events = %d, want 1", n)
		}
		labels, err := c.ListLabels(ctx)
		if err != nil {
			t.Fatal(err)
		}
		found := false
		for _, x := range labels {
			found = found || x.Name == l
		}
		if !found {
			t.Errorf("label %q not auto-created", l)
		}
		if err := c.RemoveLabel(ctx, is.Number, l); err != nil {
			t.Fatal(err)
		}
		if err := c.RemoveLabel(ctx, is.Number, l); err != nil {
			t.Errorf("removing an absent label: %v", err)
		}
		if n := countEvents(t, c, is.Number, "unlabeled", l); n != 1 {
			t.Errorf("unlabeled events = %d, want 1", n)
		}
	})

	t.Run("CreateLabelConflict", func(t *testing.T) {
		c := newClient(t)
		l := github.Label{Name: uniq + "-lbl", Color: "ff0000", Description: "d"}
		if err := c.CreateLabel(ctx, l); err != nil {
			t.Fatal(err)
		}
		if err := c.CreateLabel(ctx, l); !errors.Is(err, github.ErrConflict) {
			t.Errorf("second create err = %v, want ErrConflict", err)
		}
		l.Color = "00ff00"
		if err := c.UpdateLabel(ctx, l.Name, l); err != nil {
			t.Fatal(err)
		}
	})

	t.Run("ListIssuesFilters", func(t *testing.T) {
		c := newClient(t)
		a, b := uniq+"-x", uniq+"-y"
		i1 := mustIssue(t, c, "both", a, b)
		_ = mustIssue(t, c, "only-a", a)
		i3 := mustIssue(t, c, "closed", a, b)
		closed := github.StateClosed
		if err := c.UpdateIssue(ctx, i3.Number, github.IssueUpdate{State: &closed}); err != nil {
			t.Fatal(err)
		}
		list := func(o github.ListIssuesOpts) func() ([]github.Issue, error) {
			return func() ([]github.Issue, error) { return c.ListIssues(ctx, o) }
		}
		open := cfg.listUntil(t, list(github.ListIssuesOpts{Labels: []string{a, b}}), func(g []github.Issue) bool { return len(g) == 1 })
		if nums(open) != fmt.Sprint([]int{i1.Number}) {
			t.Errorf("open AND = %s, want [%d]", nums(open), i1.Number)
		}
		all := cfg.listUntil(t, list(github.ListIssuesOpts{Labels: []string{a, b}, State: github.StateAll}), func(g []github.Issue) bool { return len(g) == 2 })
		if len(all) != 2 {
			t.Errorf("state=all returned %d, want 2", len(all))
		}
		since, err := c.ListIssues(ctx, github.ListIssuesOpts{Labels: []string{a}, Since: time.Now().Add(time.Hour)})
		if err != nil {
			t.Fatal(err)
		}
		if len(since) != 0 {
			t.Errorf("future since returned %d", len(since))
		}
		capped := cfg.listUntil(t, list(github.ListIssuesOpts{Labels: []string{a}, State: github.StateAll, Max: 2}), func(g []github.Issue) bool { return len(g) == 2 })
		if len(capped) != 2 {
			t.Errorf("Max=2 returned %d", len(capped))
		}
	})

	t.Run("IssuesAndPRsShareNumbers", func(t *testing.T) {
		if cfg.newPR == nil {
			t.Skip("no PR factory")
		}
		c := newClient(t)
		is := mustIssue(t, c, "first")
		pr, _ := cfg.newPR(t, c)
		is2 := mustIssue(t, c, "third")
		if pr <= is.Number || is2.Number <= pr {
			t.Errorf("numbers not from one sequence: issue %d, pr %d, issue %d", is.Number, pr, is2.Number)
		}
		plain := cfg.listUntil(t, func() ([]github.Issue, error) {
			return c.ListIssues(ctx, github.ListIssuesOpts{State: github.StateAll})
		}, func(g []github.Issue) bool {
			for _, x := range g {
				if x.Number == is2.Number {
					return true
				}
			}
			return false
		})
		for _, x := range plain {
			if x.IsPR {
				t.Errorf("PR #%d leaked into ListIssues by default", x.Number)
			}
		}
		withPRs := cfg.listUntil(t, func() ([]github.Issue, error) {
			return c.ListIssues(ctx, github.ListIssuesOpts{State: github.StateAll, IncludePRs: true})
		}, func(g []github.Issue) bool {
			for _, x := range g {
				if x.Number == pr && x.IsPR {
					return true
				}
			}
			return false
		})
		found := false
		for _, x := range withPRs {
			found = found || (x.Number == pr && x.IsPR)
		}
		if !found {
			t.Errorf("PR #%d missing with IncludePRs", pr)
		}
	})

	t.Run("IssuesDelta", func(t *testing.T) {
		c := newClient(t)
		is := mustIssue(t, c, "delta")
		since := time.Now().Add(-time.Hour)
		var d github.IssuesDelta
		cfg.listUntil(t, func() ([]github.Issue, error) {
			var err error
			d, err = c.ListIssuesDelta(ctx, since, "")
			return d.Issues, err
		}, func(g []github.Issue) bool {
			for _, x := range g {
				if x.Number == is.Number {
					return true
				}
			}
			return false
		})
		if d.NotModified || d.ETag == "" {
			t.Fatalf("first call: NotModified=%v ETag=%q", d.NotModified, d.ETag)
		}
		for i := 1; i < len(d.Issues); i++ {
			if d.Issues[i].UpdatedAt.After(d.Issues[i-1].UpdatedAt) {
				t.Errorf("not newest-updated first at %d", i)
			}
		}
		if cfg.settle == 0 { // real GitHub's etag and since filter are not exact enough
			again, err := c.ListIssuesDelta(ctx, since, d.ETag)
			if err != nil {
				t.Fatal(err)
			}
			if !again.NotModified || len(again.Issues) != 0 {
				t.Errorf("repeat with etag: NotModified=%v issues=%d", again.NotModified, len(again.Issues))
			}
			far, err := c.ListIssuesDelta(ctx, time.Now().Add(time.Hour), "")
			if err != nil {
				t.Fatal(err)
			}
			if len(far.Issues) != 0 {
				t.Errorf("since in the future returned %d issues", len(far.Issues))
			}
			if err := c.AddLabels(ctx, is.Number, uniq+"-delta"); err != nil {
				t.Fatal(err)
			}
			changed, err := c.ListIssuesDelta(ctx, since, d.ETag)
			if err != nil {
				t.Fatal(err)
			}
			if changed.NotModified || changed.ETag == d.ETag {
				t.Errorf("etag did not change after an update")
			}
		}
	})

	t.Run("IssuesDeltaIncludesPRs", func(t *testing.T) {
		if cfg.newPR == nil {
			t.Skip("no PR factory")
		}
		c := newClient(t)
		pr, _ := cfg.newPR(t, c)
		got := cfg.listUntil(t, func() ([]github.Issue, error) {
			d, err := c.ListIssuesDelta(ctx, time.Now().Add(-time.Hour), "")
			for _, x := range d.Issues {
				if x.Number == pr && x.IsPR {
					return []github.Issue{x}, err
				}
			}
			return nil, err
		}, func(g []github.Issue) bool { return len(g) > 0 })
		if len(got) == 0 {
			t.Errorf("PR #%d missing from ListIssuesDelta", pr)
		}
	})

	t.Run("PRsETag", func(t *testing.T) {
		if cfg.newPR == nil {
			t.Skip("no PR factory")
		}
		c := newClient(t)
		pr, _ := cfg.newPR(t, c)
		var l github.PRList
		found := cfg.listUntil(t, func() ([]github.Issue, error) {
			var err error
			l, err = c.ListPRsETag(ctx, "")
			for _, p := range l.PRs {
				if p.Number == pr {
					return []github.Issue{{Number: pr}}, err
				}
			}
			return nil, err
		}, func(g []github.Issue) bool { return len(g) > 0 })
		if len(found) == 0 {
			t.Fatalf("PR #%d missing from ListPRsETag", pr)
		}
		if l.NotModified || l.ETag == "" {
			t.Fatalf("first call: NotModified=%v ETag=%q", l.NotModified, l.ETag)
		}
		if cfg.settle == 0 {
			again, err := c.ListPRsETag(ctx, l.ETag)
			if err != nil {
				t.Fatal(err)
			}
			if !again.NotModified || len(again.PRs) != 0 {
				t.Errorf("repeat with etag: NotModified=%v prs=%d", again.NotModified, len(again.PRs))
			}
		}
	})

	t.Run("PinIssue", func(t *testing.T) {
		if !cfg.pin {
			t.Skip("pin case not enabled (GitHub caps pinned issues at 3 and the client cannot unpin)")
		}
		c := newClient(t)
		is := mustIssue(t, c, "pin me")
		if cfg.pinCleanup != nil {
			t.Cleanup(func() { cfg.pinCleanup(t, c, is.Number) })
		}
		if err := c.PinIssue(ctx, is.Number); err != nil {
			t.Fatal(err)
		}
		if err := c.PinIssue(ctx, 999999); !errors.Is(err, github.ErrNotFound) {
			t.Errorf("pin unknown issue err = %v, want ErrNotFound", err)
		}
	})

	t.Run("Search", func(t *testing.T) {
		c := newClient(t)
		req, st, guard := uniq+":req", uniq+":req:running", uniq+":hold"
		want := mustIssue(t, c, "match", req)
		mustIssue(t, c, "has-state", req, st)
		mustIssue(t, c, "has-guard", req, guard)
		mustIssue(t, c, "no-req", st)
		q := fmt.Sprintf(`is:open label:%q -label:%q -label:%s`, req, st, guard)
		var got []github.Issue
		poll(t, func() bool {
			var err error
			got, err = c.SearchIssues(ctx, q, github.SearchOpts{})
			if err != nil {
				t.Fatal(err)
			}
			return len(got) >= 1
		})
		if nums(got) != fmt.Sprint([]int{want.Number}) {
			t.Errorf("search = %s, want [%d]", nums(got), want.Number)
		}
	})

	t.Run("CloseNotPlannedThenReopen", func(t *testing.T) {
		c := newClient(t)
		is := mustIssue(t, c, "close me")
		closed, open := github.StateClosed, github.StateOpen
		np := github.ReasonNotPlanned
		if err := c.UpdateIssue(ctx, is.Number, github.IssueUpdate{State: &closed, StateReason: &np}); err != nil {
			t.Fatal(err)
		}
		got, _ := c.GetIssue(ctx, is.Number)
		if got.State != github.StateClosed || got.StateReason != github.ReasonNotPlanned || got.ClosedAt == nil {
			t.Errorf("after close: %+v", got)
		}
		if err := c.UpdateIssue(ctx, is.Number, github.IssueUpdate{State: &open}); err != nil {
			t.Fatal(err)
		}
		got, _ = c.GetIssue(ctx, is.Number)
		if got.State != github.StateOpen || got.ClosedAt != nil || got.StateReason == github.ReasonNotPlanned {
			t.Errorf("after reopen: %+v", got)
		}
		// Default reason is completed.
		is2 := mustIssue(t, c, "close default")
		if err := c.UpdateIssue(ctx, is2.Number, github.IssueUpdate{State: &closed}); err != nil {
			t.Fatal(err)
		}
		got, _ = c.GetIssue(ctx, is2.Number)
		if got.StateReason != github.ReasonCompleted {
			t.Errorf("default reason = %q, want completed", got.StateReason)
		}
	})

	t.Run("UpdateTitleBody", func(t *testing.T) {
		c := newClient(t)
		is := mustIssue(t, c, "old")
		nt, nb := "new", "body"
		if err := c.UpdateIssue(ctx, is.Number, github.IssueUpdate{Title: &nt, Body: &nb}); err != nil {
			t.Fatal(err)
		}
		got, _ := c.GetIssue(ctx, is.Number)
		if got.Title != nt || got.Body != nb {
			t.Errorf("got %+v", got)
		}
	})

	t.Run("CommentThenList", func(t *testing.T) {
		c := newClient(t)
		is := mustIssue(t, c, "comments")
		cm, err := c.CreateComment(ctx, is.Number, "hello")
		if err != nil {
			t.Fatal(err)
		}
		if cm.ID == 0 || cm.Body != "hello" {
			t.Errorf("comment = %+v", cm)
		}
		list, err := c.ListComments(ctx, is.Number, time.Time{})
		if err != nil {
			t.Fatal(err)
		}
		if len(list) != 1 || list[0].Body != "hello" {
			t.Errorf("list = %+v", list)
		}
		id, _ := c.Identity(ctx)
		if list[0].Author != id.Login {
			t.Errorf("author = %q, want %q", list[0].Author, id.Login)
		}
	})

	t.Run("TimelineOrderAndActor", func(t *testing.T) {
		c := newClient(t)
		is := mustIssue(t, c, "timeline")
		l := uniq + "-tl"
		if err := c.AddLabels(ctx, is.Number, l); err != nil {
			t.Fatal(err)
		}
		if _, err := c.CreateComment(ctx, is.Number, "c"); err != nil {
			t.Fatal(err)
		}
		if err := c.RemoveLabel(ctx, is.Number, l); err != nil {
			t.Fatal(err)
		}
		tl, err := c.ListTimeline(ctx, is.Number)
		if err != nil {
			t.Fatal(err)
		}
		var kinds []string
		for _, ev := range tl {
			kinds = append(kinds, ev.Event)
		}
		want := "labeled commented unlabeled"
		if got := strings.Join(kinds, " "); got != want {
			t.Errorf("events = %q, want %q", got, want)
		}
		id, _ := c.Identity(ctx)
		for _, ev := range tl {
			if ev.Actor != id.Login {
				t.Errorf("%s actor = %q, want %q", ev.Event, ev.Actor, id.Login)
			}
		}
		if !sort.SliceIsSorted(tl, func(i, j int) bool { return tl[i].CreatedAt.Before(tl[j].CreatedAt) }) {
			t.Error("timeline not oldest first")
		}
	})

	t.Run("TransferredIssueIsNotFound", func(t *testing.T) {
		if cfg.transfer == nil {
			t.Skip("no transfer hook")
		}
		c := newClient(t)
		is := mustIssue(t, c, "transfer me")
		if _, err := c.CreateComment(ctx, is.Number, "c"); err != nil {
			t.Fatal(err)
		}
		cfg.transfer(t, c, is.Number)
		// RemoveLabel is not asserted: GitHub may answer a label DELETE on a
		// transferred issue with a 404, which the client treats as "absent".
		calls := map[string]func() error{
			"GetIssue":      func() error { _, err := c.GetIssue(ctx, is.Number); return err },
			"ListComments":  func() error { _, err := c.ListComments(ctx, is.Number, time.Time{}); return err },
			"ListTimeline":  func() error { _, err := c.ListTimeline(ctx, is.Number); return err },
			"AddLabels":     func() error { return c.AddLabels(ctx, is.Number, uniq+"-x") },
			"CreateComment": func() error { _, err := c.CreateComment(ctx, is.Number, "again"); return err },
		}
		for name, call := range calls {
			if err := call(); !errors.Is(err, github.ErrNotFound) {
				t.Errorf("%s on a transferred issue err = %v, want ErrNotFound", name, err)
			}
		}
		all, err := c.ListIssues(ctx, github.ListIssuesOpts{State: github.StateAll})
		if err != nil {
			t.Fatal(err)
		}
		for _, i := range all {
			if i.Number == is.Number {
				t.Errorf("transferred issue #%d still listed", is.Number)
			}
		}
	})

	t.Run("ReviewThenList", func(t *testing.T) {
		if cfg.newPR == nil {
			t.Skip("no PR factory")
		}
		c := newClient(t)
		n, sha := cfg.newPR(t, c)
		rid, err := c.CreateReview(ctx, n, github.ReviewInput{CommitSHA: sha, Body: "marker body"})
		if err != nil {
			t.Fatal(err)
		}
		if rid == 0 {
			t.Error("CreateReview returned no review id")
		}
		rs, err := c.ListReviews(ctx, n)
		if err != nil {
			t.Fatal(err)
		}
		if len(rs) == 0 || rs[len(rs)-1].Body != "marker body" || rs[len(rs)-1].CommitSHA != sha {
			t.Fatalf("reviews = %+v", rs)
		}
		if rs[len(rs)-1].ID != rid {
			t.Errorf("review id = %d, listed %d", rid, rs[len(rs)-1].ID)
		}
	})

	t.Run("MergeSHAGuard", func(t *testing.T) {
		if cfg.newPR == nil {
			t.Skip("no PR factory")
		}
		c := newClient(t)
		n, sha := cfg.newPR(t, c)
		_, err := c.MergePR(ctx, n, github.MergeInput{SHA: "0000000000000000000000000000000000000000"})
		if !errors.Is(err, github.ErrConflict) {
			t.Fatalf("stale SHA err = %v, want ErrConflict", err)
		}
		res, err := c.MergePR(ctx, n, github.MergeInput{SHA: sha})
		if err != nil {
			t.Fatal(err)
		}
		if res.SHA == "" {
			t.Error("empty merge SHA")
		}
		pr, err := c.GetPR(ctx, n)
		if err != nil {
			t.Fatal(err)
		}
		if !pr.Merged || pr.State != github.StateClosed {
			t.Errorf("after merge: %+v", pr)
		}
	})

	t.Run("RequiredChecksRead", func(t *testing.T) {
		c := newClient(t)
		res, err := c.RequiredChecks(ctx, "main")
		if err != nil {
			t.Fatal(err)
		}
		if cfg.rulesPrivate {
			if res.Available || len(res.Checks) != 0 {
				t.Fatalf("got %+v, want rules unavailable", res)
			}
			return
		}
		if !res.Available {
			t.Fatalf("rules unavailable: %+v", res)
		}
		found := false
		for _, rc := range res.Checks {
			if rc.Context == "" {
				t.Errorf("empty context in %+v", res.Checks)
			}
			found = found || rc.Context == cfg.requiredCheck
		}
		if cfg.requiredCheck != "" && !found {
			t.Errorf("required check %q missing from %+v", cfg.requiredCheck, res.Checks)
		}
	})

	t.Run("CheckRunsRead", func(t *testing.T) {
		if cfg.newPR == nil {
			t.Skip("no PR factory")
		}
		c := newClient(t)
		_, sha := cfg.newPR(t, c)
		if _, err := c.ListCheckRuns(ctx, sha); err != nil {
			t.Fatal(err)
		}
	})

	t.Run("AppID", func(t *testing.T) {
		c := newClient(t)
		id, err := c.AppID(ctx, "github-actions")
		if err != nil || id != 15368 {
			t.Fatalf("AppID(github-actions) = %d, %v; want 15368", id, err)
		}
	})

	t.Run("CommitStatusesRead", func(t *testing.T) {
		if cfg.newPR == nil {
			t.Skip("no PR factory")
		}
		c := newClient(t)
		_, sha := cfg.newPR(t, c)
		if _, err := c.ListCommitStatuses(ctx, sha); err != nil {
			t.Fatal(err)
		}
	})

	t.Run("UpdateBranchSHAGuard", func(t *testing.T) {
		if cfg.newPR == nil {
			t.Skip("no PR factory")
		}
		c := newClient(t)
		n, _ := cfg.newPR(t, c)
		err := c.UpdateBranch(ctx, n, "0000000000000000000000000000000000000000")
		if !errors.Is(err, github.ErrConflict) {
			t.Fatalf("stale SHA err = %v, want ErrConflict", err)
		}
	})

	t.Run("MergeClosesLinkedIssue", func(t *testing.T) {
		if cfg.newPR == nil {
			t.Skip("no PR factory")
		}
		c := newClient(t)
		n, sha := cfg.newPR(t, c)
		is := mustIssue(t, c, "linked")
		body := fmt.Sprintf("Closes #%d", is.Number)
		if err := c.UpdatePR(ctx, n, github.PRUpdate{Body: &body}); err != nil {
			t.Fatal(err)
		}
		if _, err := c.MergePR(ctx, n, github.MergeInput{SHA: sha}); err != nil {
			t.Fatal(err)
		}
		deadline := time.Now().Add(cfg.settle)
		for {
			got, err := c.GetIssue(ctx, is.Number)
			if err != nil {
				t.Fatal(err)
			}
			if got.State == github.StateClosed {
				return
			}
			if !time.Now().Add(cfg.every).Before(deadline) {
				t.Fatalf("issue #%d not closed by merge: %+v", is.Number, got)
			}
			time.Sleep(cfg.every)
		}
	})
}

func mustIssue(t *testing.T, c github.Client, title string, labels ...string) github.Issue {
	t.Helper()
	is, err := c.CreateIssue(context.Background(), github.NewIssue{Title: title, Labels: labels})
	if err != nil {
		t.Fatal(err)
	}
	return is
}

func countEvents(t *testing.T, c github.Client, n int, event, label string) int {
	t.Helper()
	tl, err := c.ListTimeline(context.Background(), n)
	if err != nil {
		t.Fatal(err)
	}
	cnt := 0
	for _, ev := range tl {
		if ev.Event == event && ev.Label == label {
			cnt++
		}
	}
	return cnt
}

func nums(is []github.Issue) string {
	out := []int{}
	for _, i := range is {
		out = append(out, i.Number)
	}
	sort.Ints(out)
	return fmt.Sprint(out)
}

// poll retries f for up to 30s; search indexing on real GitHub lags.
func poll(t *testing.T, f func() bool) {
	t.Helper()
	deadline := time.Now().Add(30 * time.Second)
	for !f() && time.Now().Before(deadline) {
		time.Sleep(time.Second)
	}
}
