package closeout

import (
	"context"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/albertcbrown/ard/internal/committer"
	"github.com/albertcbrown/ard/internal/effects"
	"github.com/albertcbrown/ard/internal/github"
	"github.com/albertcbrown/ard/internal/gitx"
	"github.com/albertcbrown/ard/internal/gitx/gittest"
	"github.com/albertcbrown/ard/internal/state"
)

func (e *env) lead() Job {
	e.write(".ard/7/triage-lead.md", roleFile("lead", "done", "next: [triage:architect, review:license-review]", "worker: engineer"))
	return e.claim(StageTriage, "lead")
}

// assertLeadClosed checks the end state of a lead close-out.
func (e *env) assertLeadClosed(j Job) {
	e.t.Helper()
	l := e.labels(7)
	for _, gone := range []string{"ard:triage:lead:running", "ard:pending"} {
		if l[gone] {
			e.t.Errorf("%s still present: %v", gone, l)
		}
	}
	for _, want := range []string{"ard:triage:lead:done", "ard:triage:architect", "ard:worker:engineer:running"} {
		if !l[want] {
			e.t.Errorf("%s missing: %v", want, l)
		}
	}
	if n := e.markerComments(7, j.ID); n != 1 {
		e.t.Errorf("marker comments = %d, want 1", n)
	}
	if len(e.cm.commits) != 1 {
		e.t.Errorf("distinct commits = %d, want 1", len(e.cm.commits))
	}
	sj := e.sjob(j.ID)
	if sj.CloseoutPhase != string(PhaseClosed) || sj.Status != state.StatusDone {
		e.t.Errorf("job = phase %q status %s", sj.CloseoutPhase, sj.Status)
	}
	if _, err := os.Stat(filepath.Join(e.staging, j.ID)); !errors.Is(err, os.ErrNotExist) {
		e.t.Errorf("staging dir remains: %v", err)
	}
}

func TestRunLeadDone(t *testing.T) {
	e := newEnv(t)
	j := e.lead()
	out, err := New(e.d).Run(context.Background(), j)
	if err != nil || out != OutcomeDone {
		t.Fatalf("Run = %s, %v", out, err)
	}
	e.assertLeadClosed(j)
	for _, want := range []string{".ard/7/triage-lead.md", logPath} {
		found := false
		for _, files := range e.cm.commits {
			if _, ok := files[want]; ok {
				found = true
			}
		}
		if !found {
			t.Errorf("%s not committed", want)
		}
	}
	if e.cm.branches[0] != "" {
		t.Errorf("triage committed to %q, want main", e.cm.branches[0])
	}
	if r := e.cm.reqs[0]; r.Stage != "triage" || r.Role != "lead" || r.JobID != j.ID || r.Summary != "Summary of the work." {
		t.Errorf("request = %+v", r)
	}
	if _, err := os.Stat(j.LogPath); !errors.Is(err, os.ErrNotExist) {
		t.Errorf("raw log not deleted: %v", err)
	}
	def, err := Deferred(context.Background(), e.store, 7)
	if err != nil || len(def) != 1 || def[0].String() != "review:license-review" {
		t.Errorf("Deferred = %v, %v", def, err)
	}
	// A second Run on the closed job changes nothing.
	calls := e.calls
	if out, err := New(e.d).Run(context.Background(), j); err != nil || out != OutcomeDone || e.calls != calls {
		t.Errorf("rerun = %s, %v, calls %d -> %d", out, err, calls, e.calls)
	}
}

func TestRunReviewChangesTargetsPR(t *testing.T) {
	e := newEnv(t)
	e.write(".ard/7/review-eng-review.md", roleFile("eng-review", "done", "verdict: changes"))
	j := e.claim(StageReview, "eng-review")
	out, err := New(e.d).Run(context.Background(), j)
	if err != nil || out != OutcomeChanges {
		t.Fatalf("Run = %s, %v", out, err)
	}
	l := e.labels(9)
	if !l["ard:review:eng-review:changes"] || l["ard:review:eng-review:running"] || l["ard:review:eng-review:done"] {
		t.Errorf("PR labels = %v", l)
	}
	if e.cm.branches[0] != "worker/engineer-x" {
		t.Errorf("review committed to %q", e.cm.branches[0])
	}
	if e.markerReviews(9, j.ID) != 1 || e.markerComments(9, j.ID) != 0 {
		t.Error("want one PR review and no comment")
	}
	if sj := e.sjob(j.ID); sj.Status != state.StatusDone {
		t.Errorf("status = %s", sj.Status)
	}
}

func TestRunWorkerDoneRequestsReviewOnPR(t *testing.T) {
	e := newEnv(t)
	e.write(".ard/7/worker-engineer.md", roleFile("engineer", "done", "next: [review:eng-review]"))
	j := e.claim(StageWorker, "engineer")
	j.PR = e.pr
	j.Worker = &WorkerResult{PR: e.pr, Tests: TestsPassed}
	if _, err := New(e.d).Run(context.Background(), j); err != nil {
		t.Fatal(err)
	}
	if l := e.labels(9); !l["ard:review:eng-review"] {
		t.Errorf("PR labels = %v", l)
	}
	if l := e.labels(7); !l["ard:worker:engineer:done"] || l["ard:worker:engineer:running"] {
		t.Errorf("issue labels = %v", l)
	}
}

func TestRunFailedAndNeedsHuman(t *testing.T) {
	t.Run("missing role file", func(t *testing.T) {
		e := newEnv(t)
		j := e.claim(StageTriage, "lead")
		out, err := New(e.d).Run(context.Background(), j)
		if err != nil || out != OutcomeFailed {
			t.Fatalf("Run = %s, %v", out, err)
		}
		l := e.labels(7)
		if !l["ard:executor:failed"] || l["ard:triage:lead:running"] || l["ard:triage:lead:done"] || !l["ard:pending"] {
			t.Errorf("labels = %v", l)
		}
		sj := e.sjob(j.ID)
		if sj.Status != state.StatusFailed || !strings.Contains(sj.FailReason, "role file missing") || sj.KeepUntil.IsZero() {
			t.Errorf("job = %+v", sj)
		}
		if len(e.cm.commits) != 1 {
			t.Errorf("commits = %d (only the log)", len(e.cm.commits))
		}
	})
	t.Run("blocked", func(t *testing.T) {
		e := newEnv(t)
		e.write(".ard/7/triage-lead.md", roleFile("lead", "blocked", "next: [triage:architect]"))
		j := e.claim(StageTriage, "lead")
		out, err := New(e.d).Run(context.Background(), j)
		if err != nil || out != OutcomeNeedsHuman {
			t.Fatalf("Run = %s, %v", out, err)
		}
		l := e.labels(7)
		if !l["ard:needs-human"] || l["ard:triage:architect"] || !l["ard:pending"] || l["ard:triage:lead:running"] {
			t.Errorf("labels = %v", l)
		}
		cs, _ := e.gh.ListComments(context.Background(), 7, timeZero)
		if len(cs) != 1 || !strings.Contains(cs[0].Body, "· blocked**") {
			t.Errorf("comments = %+v", cs)
		}
	})
	t.Run("secret in plan.md", func(t *testing.T) {
		e := newEnv(t)
		e.write(".ard/7/triage-engineer.md", roleFile("engineer", "done"))
		e.write(".ard/7/plan.md", "## Implementation\n"+planted())
		j := e.claim(StageTriage, "engineer")
		out, err := New(e.d).Run(context.Background(), j)
		if err != nil || out != OutcomeNeedsHuman {
			t.Fatalf("Run = %s, %v", out, err)
		}
		if l := e.labels(7); !l["ard:needs-human"] || l["ard:triage:engineer:done"] {
			t.Errorf("labels = %v", l)
		}
		for _, files := range e.cm.commits {
			for p, c := range files {
				if strings.Contains(c, planted()) || p == ".ard/7/plan.md" {
					t.Errorf("leaked %s", p)
				}
			}
		}
		cs, _ := e.gh.ListComments(context.Background(), 7, timeZero)
		if strings.Contains(cs[0].Body, planted()) {
			t.Error("comment leaks the secret")
		}
	})
}

func TestRawLogKept(t *testing.T) {
	e := newEnv(t)
	e.write(".ard/7/triage-lead.md", roleFile("lead", "done"))
	j := e.claim(StageTriage, "lead")
	if err := os.WriteFile(j.LogPath, []byte(planted()), 0o600); err != nil {
		t.Fatal(err)
	}
	if _, err := New(e.d).Run(context.Background(), j); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(j.LogPath); err != nil {
		t.Errorf("flagged raw log was deleted: %v", err)
	}
	if l := e.labels(7); !l["ard:needs-human"] || l["ard:triage:lead:done"] {
		t.Errorf("labels = %v", l)
	}
	// Redaction failure also keeps it.
	e2 := newEnv(t)
	e2.d.NewRedactor = func(Job) (Redactor, error) { return brokenRedactor{}, nil }
	e2.write(".ard/7/triage-lead.md", roleFile("lead", "done"))
	j2 := e2.claim(StageTriage, "lead")
	if _, err := New(e2.d).Run(context.Background(), j2); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(j2.LogPath); err != nil {
		t.Errorf("raw log deleted after failed redaction: %v", err)
	}
}

func TestPermanentCommitError(t *testing.T) {
	e := newEnv(t)
	j := e.lead()
	e.cm.err = fmt.Errorf("push: %w", committer.ErrConflict)
	out, err := New(e.d).Run(context.Background(), j)
	if err != nil || out != OutcomeFailed {
		t.Fatalf("Run = %s, %v", out, err)
	}
	l := e.labels(7)
	if !l["ard:executor:failed"] || l["ard:triage:architect"] || l["ard:triage:lead:done"] || l["ard:triage:lead:running"] {
		t.Errorf("labels = %v", l)
	}
	if e.markerComments(7, j.ID) != 1 {
		t.Error("want one comment")
	}
	if sj := e.sjob(j.ID); !strings.Contains(sj.FailReason, "commit failed") {
		t.Errorf("reason = %q", sj.FailReason)
	}
}

func TestTransientCommitErrorRetries(t *testing.T) {
	e := newEnv(t)
	j := e.lead()
	e.cm.err = fmt.Errorf("push: %w", committer.ErrTransient)
	out, err := New(e.d).Run(context.Background(), j)
	if err != nil || out != OutcomeRetry {
		t.Fatalf("Run = %s, %v", out, err)
	}
	if l := e.labels(7); l["ard:executor:failed"] || l["ard:triage:lead:running"] {
		t.Errorf("labels = %v", l)
	}
	if sj := e.sjob(j.ID); !strings.Contains(sj.FailReason, "push_transient") {
		t.Errorf("reason = %q", sj.FailReason)
	}
}

func TestProtectedCommitErrorFails(t *testing.T) {
	e := newEnv(t)
	j := e.lead()
	e.cm.err = fmt.Errorf("push: %w", committer.ErrProtected)
	out, err := New(e.d).Run(context.Background(), j)
	if err != nil || out == OutcomeRetry {
		t.Fatalf("Run = %s, %v", out, err)
	}
	if l := e.labels(7); !l["ard:executor:failed"] {
		t.Errorf("labels = %v", l)
	}
	if sj := e.sjob(j.ID); !strings.Contains(sj.FailReason, "push_protected") || !strings.Contains(sj.FailReason, "ard setup --check") {
		t.Errorf("reason = %q", sj.FailReason)
	}
}

// TestCrashMatrix interrupts the close-out at every effect, commit and
// state write in turn, then resumes with fresh collaborators.
func TestCrashMatrix(t *testing.T) {
	// A clean run counts the calls.
	probe := newEnv(t)
	j0 := probe.lead()
	if _, err := New(probe.d).Run(context.Background(), j0); err != nil {
		t.Fatal(err)
	}
	calls, saves := probe.calls, probe.fstore.n
	if calls < 6 || saves < 5 {
		t.Fatalf("calls = %d, saves = %d", calls, saves)
	}

	finish := func(t *testing.T, e *env, j Job) {
		t.Helper()
		e.fstore.failAt = 0
		cl := New(e.deps(0))
		if err := cl.Resume(context.Background()); err != nil {
			t.Fatalf("Resume: %v", err)
		}
		// A close-out that never reached its first save is re-run by its caller.
		if out, err := cl.Run(context.Background(), j); err != nil || out != OutcomeDone {
			t.Fatalf("Run after resume = %s, %v", out, err)
		}
		e.assertLeadClosed(j)
	}
	for n := 1; n <= calls; n++ {
		t.Run(fmt.Sprintf("effect %d fails", n), func(t *testing.T) {
			e := newEnv(t)
			j := e.lead()
			if _, err := New(e.deps(n)).Run(context.Background(), j); err == nil {
				t.Fatal("want an error")
			}
			finish(t, e, j)
		})
	}
	for n := 1; n <= saves; n++ {
		t.Run(fmt.Sprintf("save %d fails after its effect", n), func(t *testing.T) {
			e := newEnv(t)
			j := e.lead()
			e.fstore.failAt = n
			if _, err := New(e.d).Run(context.Background(), j); err == nil {
				t.Fatal("want an error")
			}
			finish(t, e, j)
		})
	}
}

func TestResumeUsesStagedCopy(t *testing.T) {
	e := newEnv(t)
	j := e.lead()
	cl := New(e.d)
	rec, err := Prepare(context.Background(), j, e.d)
	if err != nil {
		t.Fatal(err)
	}
	if err := cl.save(context.Background(), rec); err != nil {
		t.Fatal(err)
	}
	// The agent's file changes after Prepare; the worktree is even removed.
	e.write(".ard/7/triage-lead.md", roleFile("lead", "blocked"))
	if err := os.RemoveAll(e.repo); err != nil {
		t.Fatal(err)
	}
	if err := cl.Resume(context.Background()); err != nil {
		t.Fatal(err)
	}
	e.assertLeadClosed(j)
	for _, files := range e.cm.commits {
		if !strings.Contains(files[".ard/7/triage-lead.md"], "status: done") {
			t.Errorf("committed changed bytes: %v", files)
		}
	}
	// A shared file is committed from its staged copy too.
	e3 := newEnv(t)
	e3.write(".ard/7/triage-engineer.md", roleFile("engineer", "done"))
	e3.write(".ard/7/plan.md", "## Implementation\nthe plan\n")
	j3 := e3.claim(StageTriage, "engineer")
	rec3, err := Prepare(context.Background(), j3, e3.d)
	if err != nil {
		t.Fatal(err)
	}
	cl3 := New(e3.d)
	if err := cl3.save(context.Background(), rec3); err != nil {
		t.Fatal(err)
	}
	e3.write(".ard/7/plan.md", "tampered")
	if err := os.RemoveAll(e3.repo); err != nil {
		t.Fatal(err)
	}
	if err := cl3.Resume(context.Background()); err != nil {
		t.Fatal(err)
	}
	for _, files := range e3.cm.commits {
		if got := files[".ard/7/plan.md"]; got != "## Implementation\nthe plan\n" {
			t.Errorf("committed plan.md = %q", got)
		}
	}
	// Run on a job that already has a record does not read the worktree.
	e2 := newEnv(t)
	j2 := e2.lead()
	rec2, _ := Prepare(context.Background(), j2, e2.d)
	cl2 := New(e2.d)
	if err := cl2.save(context.Background(), rec2); err != nil {
		t.Fatal(err)
	}
	if err := os.RemoveAll(e2.repo); err != nil {
		t.Fatal(err)
	}
	if out, err := cl2.Run(context.Background(), j2); err != nil || out != OutcomeDone {
		t.Fatalf("Run = %s, %v", out, err)
	}
}

func TestCommentReusedWhenPresent(t *testing.T) {
	e := newEnv(t)
	j := e.lead()
	e.gh.SeedComment(7, github.Comment{ID: 4242, Body: marker(j.ID, 1) + "\nearlier"})
	if _, err := New(e.d).Run(context.Background(), j); err != nil {
		t.Fatal(err)
	}
	if n := e.markerComments(7, j.ID); n != 1 {
		t.Errorf("marker comments = %d", n)
	}
	rec, _ := decode(e.sjob(j.ID))
	if rec.CommentID != 4242 {
		t.Errorf("comment id = %d", rec.CommentID)
	}
}

func TestContextCancelKeepsPhase(t *testing.T) {
	e := newEnv(t)
	j := e.lead()
	e.d = e.deps(1) // the commit is the first counted call
	if _, err := New(e.d).Run(context.Background(), j); !errors.Is(err, context.Canceled) {
		t.Fatalf("err = %v", err)
	}
	if got := e.sjob(j.ID).CloseoutPhase; got != string(PhasePrepared) {
		t.Errorf("phase = %q, want prepared", got)
	}
}

func TestDryRun(t *testing.T) {
	e := newEnv(t)
	dir := t.TempDir()
	dr, err := effects.NewDryRun(effects.DryRunOptions{LedgerPath: filepath.Join(dir, "effects.jsonl"), Log: quiet})
	if err != nil {
		t.Fatal(err)
	}
	defer func() {
		if err := dr.Close(); err != nil {
			t.Errorf("dr.Close: %v", err)
		}
	}()
	e.d.Effects = dr
	j := e.lead()
	before := len(e.gh.Writes())
	out, err := New(e.d).Run(context.Background(), j)
	if err != nil || out != OutcomeDone {
		t.Fatalf("Run = %s, %v", out, err)
	}
	if got := len(e.gh.Writes()); got != before {
		t.Errorf("dry-run wrote to GitHub: %d writes", got-before)
	}
	if sj := e.sjob(j.ID); sj.CloseoutPhase != string(PhaseClosed) {
		t.Errorf("phase = %q", sj.CloseoutPhase)
	}
	if _, err := os.Stat(j.LogPath); err != nil {
		t.Errorf("dry-run deleted the raw log: %v", err)
	}
	b, err := os.ReadFile(filepath.Join(dir, "effects.jsonl"))
	if err != nil {
		t.Fatal(err)
	}
	led := string(b)
	for _, want := range []string{"CreateComment", "AddLabels", "RemoveLabel", "ard:triage:lead:done"} {
		if !strings.Contains(led, want) {
			t.Errorf("ledger lacks %s", want)
		}
	}
	if strings.Contains(led, "](https://github.com") {
		t.Error("dry-run comment has blob links")
	}
}

var timeZero time.Time

func TestConcurrentRunAndResume(t *testing.T) {
	e := newEnv(t)
	j := e.lead()
	rec, err := Prepare(context.Background(), j, e.d)
	if err != nil {
		t.Fatal(err)
	}
	cl := New(e.d)
	if err := cl.save(context.Background(), rec); err != nil {
		t.Fatal(err)
	}
	var wg sync.WaitGroup
	for i := 0; i < 4; i++ {
		wg.Add(2)
		go func() { defer wg.Done(); _, _ = cl.Run(context.Background(), j) }()
		go func() { defer wg.Done(); _ = cl.Resume(context.Background()) }()
	}
	wg.Wait()
	if err := cl.Resume(context.Background()); err != nil {
		t.Fatal(err)
	}
	if n := e.markerComments(7, j.ID); n != 1 {
		t.Errorf("marker comments = %d, want 1", n)
	}
	if len(e.cm.commits) != 1 {
		t.Errorf("commits = %d", len(e.cm.commits))
	}
	// A busy job is refused by Run and skipped by Resume.
	if !cl.acquire("x") || cl.acquire("x") {
		t.Error("acquire is not exclusive")
	}
}

// staleListStore finishes the job with a real Run while Resume is listing
// open close-outs, so Resume receives a record that is already stale.
type staleListStore struct {
	Store
	once  sync.Once
	close func()
}

func (s *staleListStore) OpenCloseouts(ctx context.Context) ([]state.Job, error) {
	jobs, err := s.Store.OpenCloseouts(ctx)
	s.once.Do(s.close)
	return jobs, err
}

func TestResumeRereadsAfterLock(t *testing.T) {
	e := newEnv(t)
	j := e.lead()
	rec, err := Prepare(context.Background(), j, e.d)
	if err != nil {
		t.Fatal(err)
	}
	cl := New(e.d)
	if err := cl.save(context.Background(), rec); err != nil {
		t.Fatal(err)
	}
	st := &staleListStore{Store: e.d.Store}
	st.close = func() {
		if _, err := cl.Run(context.Background(), j); err != nil {
			t.Errorf("Run: %v", err)
		}
	}
	e.d.Store = st
	resumer := New(e.d)
	resumer.busy = cl.busy // share the lock table, as one Closer would
	if err := resumer.Resume(context.Background()); err != nil {
		t.Fatalf("Resume on a record a Run already closed: %v", err)
	}
	if n := e.markerComments(7, j.ID); n != 1 {
		t.Errorf("marker comments = %d, want 1", n)
	}
	sj, err := e.d.Store.Job(context.Background(), j.ID)
	if err != nil {
		t.Fatal(err)
	}
	if sj.CloseoutPhase != string(PhaseClosed) {
		t.Errorf("closeout phase = %q, want %q (a stale record was saved over the closed one)", sj.CloseoutPhase, PhaseClosed)
	}
}

func TestCommentsRequiredLive(t *testing.T) {
	e := newEnv(t)
	e.d.Comments = nil
	cl := New(e.d)
	if _, err := cl.Run(context.Background(), e.lead()); err == nil || !strings.Contains(err.Error(), "Comments") {
		t.Errorf("Run err = %v", err)
	}
	if err := cl.Resume(context.Background()); err == nil {
		t.Error("Resume accepted a nil Comments")
	}
}

func TestRunWriteDenied(t *testing.T) {
	e := newEnv(t)
	j := e.claim(StageWorker, "engineer")
	e.write(".ard/7/worker-engineer.md", roleFile("engineer", "done"))
	e.write(".ard/7/plan.md", "rewritten")
	e.write(".ard/7/@octocat<!--x.md", "x")
	out, err := New(e.d).Run(context.Background(), j)
	if err != nil || out != OutcomeNeedsHuman {
		t.Fatalf("Run = %s, %v", out, err)
	}
	l := e.labels(7)
	if !l["ard:needs-human"] || l["ard:worker:engineer:running"] || l["ard:worker:engineer:done"] {
		t.Errorf("labels = %v", l)
	}
	for _, files := range e.cm.commits {
		for p := range files {
			if !strings.HasPrefix(p, ".ard/7/logs/") && !strings.HasPrefix(p, ".ard/7/costs/") {
				t.Errorf("committed %s, want only the log and the usage record", p)
			}
		}
	}
	cs, _ := e.gh.ListComments(context.Background(), 7, timeZero)
	if len(cs) != 1 {
		t.Fatalf("comments = %d, want 1", len(cs))
	}
	b := cs[0].Body
	if !strings.Contains(b, "write not allowed") || !strings.Contains(b, ".ard/7/plan.md") {
		t.Errorf("comment lacks the reason: %s", b)
	}
	// The path is sanitised: no live ping, no HTML comment opener.
	if strings.Contains(b, "@octocat") || strings.Contains(b, "<!--x") ||
		!strings.Contains(b, "`write not allowed: .ard/7/@\u200boctocat&lt;!--x.md") {
		t.Errorf("comment not sanitised: %s", b)
	}
}

// The plan.md of a triage job carries a merge func that keeps the sections
// other roles committed to main after the job's base.
func TestCommitMergesPlanSectionOntoMain(t *testing.T) {
	e := newEnv(t)
	e.write(".ard/7/triage-engineer.md", roleFile("engineer", "done"))
	e.write(".ard/7/plan.md", "## Implementation\nsteps\n")
	j := e.claim(StageTriage, "engineer")
	if oc, err := New(e.d).Run(context.Background(), j); err != nil || oc != OutcomeDone {
		t.Fatalf("outcome %q, err %v", oc, err)
	}
	var merge func([]byte, bool, []byte) ([]byte, error)
	for _, r := range e.cm.reqs {
		for _, f := range r.Files {
			if f.Path == ".ard/7/plan.md" {
				merge = f.Merge
			}
		}
	}
	if merge == nil {
		t.Fatal("plan.md has no Merge func")
	}
	got, err := merge([]byte("## Requirements\nv2\n"), true, []byte("## Implementation\nsteps\n"))
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(got), "v2") || !strings.Contains(string(got), "steps") {
		t.Errorf("merged = %q", got)
	}
}

func TestCommitPlanConflictNeedsHuman(t *testing.T) {
	e := newEnv(t)
	e.cm.mergeErr = fmt.Errorf("%w: .ard/7/plan.md: section twice", committer.ErrMerge)
	e.write(".ard/7/triage-engineer.md", roleFile("engineer", "done"))
	e.write(".ard/7/plan.md", "## Implementation\nsteps\n")
	j := e.claim(StageTriage, "engineer")
	rec, err := Prepare(context.Background(), j, e.d)
	if err != nil {
		t.Fatal(err)
	}
	if err := New(e.d).commit(context.Background(), &rec); err != nil {
		t.Fatal(err)
	}
	if rec.Plan.Outcome != OutcomeNeedsHuman || !strings.Contains(rec.Plan.Reason, "plan.md conflict") {
		t.Errorf("plan = %s: %s", rec.Plan.Outcome, rec.Plan.Reason)
	}
	if len(e.cm.commits) != 1 {
		t.Fatalf("commits = %d, want 1 (log and usage record)", len(e.cm.commits))
	}
	for _, files := range e.cm.commits {
		var logs, costs int
		for p := range files {
			switch {
			case strings.HasPrefix(p, ".ard/7/logs/"):
				logs++
			case p == ".ard/7/costs/"+j.ID+".json":
				costs++
			default:
				t.Errorf("committed %s, want only the log and the usage record", p)
			}
		}
		if logs != 1 || costs != 1 {
			t.Errorf("committed %v, want the log and the usage record", files)
		}
	}
	if !strings.HasPrefix(rec.Plan.LogPath, ".ard/7/logs/") || len(rec.Plan.Files) != 2 {
		t.Errorf("plan log = %q, files = %v", rec.Plan.LogPath, rec.Plan.Files)
	}
}

// realCommitter adapts the main-branch committer to the close-out interface.
type realCommitter struct{ c *committer.Committer }

func (r realCommitter) Commit(ctx context.Context, _ string, req committer.Request) (committer.Result, error) {
	return r.c.Commit(ctx, req)
}

// End to end with a real committer: a section another role committed to main
// after the job's base survives the job's close-out commit.
func TestCommitKeepsNewerSectionOnMain(t *testing.T) {
	e := newEnv(t)
	ctx := context.Background()
	bare := strings.TrimSpace(gittest.Run(t, e.repo, "remote", "get-url", "origin"))
	v1 := "# Plan for #7\n\n## Requirements\nv1\n"
	e.write(".ard/7/plan.md", v1)
	e.commitAll("plan v1")
	gittest.Run(t, e.repo, "push", "origin", "HEAD:main")

	// Main moves on: another role's section changes after the job's base.
	other := filepath.Join(t.TempDir(), "other")
	gittest.Run(t, filepath.Dir(other), "clone", bare, other)
	if err := os.WriteFile(filepath.Join(other, ".ard", "7", "plan.md"), []byte("# Plan for #7\n\n## Requirements\nv2\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	gittest.Run(t, other, "add", "-A")
	gittest.Run(t, other, "-c", "user.name=t", "-c", "user.email=t@example.com", "commit", "-m", "requirements v2")
	gittest.Run(t, other, "push", "origin", "HEAD:main")

	e.write(".ard/7/triage-engineer.md", roleFile("engineer", "done"))
	e.write(".ard/7/plan.md", v1+"\n## Implementation\nsteps\n")
	j := e.claim(StageTriage, "engineer")

	cfg := committer.Config{RepoDir: e.repo, WorkDir: t.TempDir(), RemoteURL: "file://" + bare, Bot: github.Identity{Login: "ard[bot]", ID: 4242, Kind: github.AuthApp},
		Backoff: func(int) time.Duration { return 0 }, Log: quiet}
	rc, err := committer.NewMain(ctx, cfg, effects.NewLive(e.gh, gitx.New(""), quiet), gitx.New(""))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = rc.Close(ctx) })
	e.d.Committer = realCommitter{rc}
	// The committer rejects a src path through a symlink (/var on macOS).
	st, err := filepath.EvalSymlinks(e.staging)
	if err != nil {
		t.Fatal(err)
	}
	e.d.StagingDir = st

	if oc, err := New(e.d).Run(ctx, j); err != nil || oc != OutcomeDone {
		t.Fatalf("outcome %q, err %v", oc, err)
	}
	got := gittest.Run(t, bare, "show", "main:.ard/7/plan.md")
	if !strings.Contains(got, "v2") || strings.Contains(got, "v1") {
		t.Errorf("Requirements reverted on main:\n%s", got)
	}
	if !strings.Contains(got, "## Implementation\nsteps") {
		t.Errorf("job's Implementation section missing:\n%s", got)
	}
}

func TestTriageRolesOnlyClosedDone(t *testing.T) {
	ctx := context.Background()
	e := newEnv(t)
	j := e.lead()
	if got, err := TriageRoles(ctx, e.store, 7); err != nil || len(got) != 0 {
		t.Fatalf("before close-out = %v, %v; want none", got, err)
	}
	if out, err := New(e.d).Run(ctx, j); err != nil || out != OutcomeDone {
		t.Fatalf("Run = %s, %v", out, err)
	}
	got, err := TriageRoles(ctx, e.store, 7)
	if err != nil || len(got) != 1 || !got["lead"] {
		t.Errorf("after done close-out = %v, %v; want {lead}", got, err)
	}
	if got, err := TriageRoles(ctx, e.store, 8); err != nil || len(got) != 0 {
		t.Errorf("other issue = %v, %v; want none", got, err)
	}
}

func TestRunWorkerNeedsNetwork(t *testing.T) {
	e := newEnv(t)
	e.write(".ard/7/worker-engineer.md", roleFile("engineer", "needs-network",
		"network:\n  - what: the spec\n    url: https://example.com/spec\n    why: to read it"))
	j := e.claim(StageWorker, "engineer")
	j.Worker = &WorkerResult{Tests: TestsPassed}
	prBefore := e.labels(9)
	out, err := New(e.d).Run(context.Background(), j)
	if err != nil || out != OutcomeNeedsNetwork {
		t.Fatalf("Run = %s, %v", out, err)
	}
	l := e.labels(7)
	if !l["ard:needs-human"] || l["ard:worker:engineer:running"] || l["ard:worker:engineer:done"] || l["ard:review:eng-review"] {
		t.Errorf("issue labels = %v", l)
	}
	if l := e.labels(9); fmt.Sprint(l) != fmt.Sprint(prBefore) {
		t.Errorf("PR labels = %v, were %v", l, prBefore)
	}
	cs, _ := e.gh.ListComments(context.Background(), 7, timeZero)
	if len(cs) != 1 || !strings.Contains(cs[0].Body, "https://example.com/spec") {
		t.Errorf("comments = %+v", cs)
	}
	for _, files := range e.cm.commits {
		for p := range files {
			if !strings.HasPrefix(p, ".ard/") {
				t.Errorf("committed %s outside .ard/", p)
			}
		}
	}
}
