package agentjob

import (
	"bytes"
	"context"
	"errors"
	"io"
	"log/slog"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/albertcbrown/ard/internal/agent"
	"github.com/albertcbrown/ard/internal/config"
	"github.com/albertcbrown/ard/internal/executor"
	"github.com/albertcbrown/ard/internal/modelauth"
)

type resumeSpy struct {
	got       []agent.Spec
	canResume bool
}

func (s *resumeSpy) Name() string { return "spy" }
func (s *resumeSpy) Command(sp agent.Spec) (agent.Command, error) {
	s.got = append(s.got, sp)
	return agent.Command{Argv: []string{"x"}, PassEnv: []string{"K"}}, nil
}
func (s *resumeSpy) Parse(io.Reader, int) (agent.Result, error) { return agent.Result{}, nil }
func (s *resumeSpy) CanResume() bool                            { return s.canResume }

// plainSpy has no Resumer.
type plainSpy struct{ specSpy }

func (*plainSpy) Name() string { return "spy" }

// restartExec restarts an exited job; write is the role file it writes then.
type restartExec struct {
	executor.Executor
	restarts int
	err      error
	write    string
}

func (f *restartExec) Restart(_ context.Context, h executor.Handle, _ executor.Command) (executor.Handle, error) {
	f.restarts++
	if f.err != nil {
		return h, f.err
	}
	if f.write != "" {
		_ = os.MkdirAll(filepath.Dir(f.write), 0o755)
		_ = os.WriteFile(f.write, []byte("---\n"), 0o644)
	}
	return h, nil
}
func (f *restartExec) Status(context.Context, executor.Handle) (executor.Status, error) {
	return executor.Status{State: executor.Exited}, nil
}

type nudgeEnv struct {
	d    NudgeDeps
	spy  *resumeSpy
	ex   *restartExec
	h    executor.Handle
	path string
	logs *bytes.Buffer
}

func newNudgeEnv(t *testing.T, adapter agent.Adapter) *nudgeEnv {
	t.Helper()
	reg, err := agent.NewRegistry(adapter)
	if err != nil {
		t.Fatal(err)
	}
	dir := t.TempDir()
	e := &nudgeEnv{ex: &restartExec{}, logs: &bytes.Buffer{}}
	e.spy, _ = adapter.(*resumeSpy)
	e.path = filepath.Join(dir, filepath.FromSlash(agent.RoleFilePath(7, agent.StageReview, "eng-review")))
	e.ex.write = e.path
	e.h = executor.Handle{Worktree: dir, LogPath: filepath.Join(dir, "log"), Deadline: time.Now().Add(time.Hour),
		View: executor.Paths{Role: "/role", ConfigDir: "/cfg"}}
	e.d = NudgeDeps{
		Executor: e.ex, Agents: reg, Cfg: &config.Resolved{MaxBudgetUSD: 5},
		Role:  config.Role{Kind: config.KindReviewer, Name: "eng-review", Agent: "spy", MaxBudgetUSD: 2},
		Stage: agent.StageReview, Issue: 7, JobID: "J1",
		Creds: modelauth.Set{"spy": {Name: "K", Auth: agent.AuthAPIKey}},
		Parse: func(context.Context, executor.Handle, int) (agent.Result, error) {
			c, turns := 0.25, 2
			return agent.Result{OK: true, CostUSD: &c, Turns: &turns, Usage: &agent.Usage{Input: 5}}, nil
		},
		Poll: time.Millisecond, Log: slog.New(slog.NewTextHandler(e.logs, nil)),
	}
	return e
}

func okResult() agent.Result {
	c, turns := 0.5, 3
	return agent.Result{OK: true, SessionID: "sess-1", CostUSD: &c, Turns: &turns, Usage: &agent.Usage{Input: 10}}
}

func exited() executor.Status { return executor.Status{State: executor.Exited} }

func TestNudgeWrittenAfterNudge(t *testing.T) {
	e := newNudgeEnv(t, &resumeSpy{canResume: true})
	_, st, res, stopped := Nudge(context.Background(), e.d, e.h, exited(), okResult())
	if stopped || e.ex.restarts != 1 || st.State != executor.Exited {
		t.Fatalf("restarts %d stopped %v st %v", e.ex.restarts, stopped, st)
	}
	sp := e.spy.got[0]
	if sp.ResumeSession != "sess-1" || sp.MaxTurns != nudgeTurns || sp.MaxBudgetUSD != 1.5 ||
		sp.ResumeMessage != "Write your report to `.ard/7/review-eng-review.md` now. Make no other changes." {
		t.Errorf("spec %+v", sp)
	}
	if res.SessionID != "sess-1" || *res.CostUSD != 0.75 || *res.Turns != 5 || res.Usage.Input != 15 {
		t.Errorf("merged result %+v", res)
	}
	if !strings.Contains(e.logs.String(), "closeout.role_file_nudge") || !strings.Contains(e.logs.String(), "outcome=written") {
		t.Errorf("log: %s", e.logs)
	}
}

func TestNudgeStillMissingIsOneNudge(t *testing.T) {
	e := newNudgeEnv(t, &resumeSpy{canResume: true})
	e.ex.write = ""
	Nudge(context.Background(), e.d, e.h, exited(), okResult())
	if e.ex.restarts != 1 || !strings.Contains(e.logs.String(), "outcome=still_missing") {
		t.Errorf("restarts %d log %s", e.ex.restarts, e.logs)
	}
}

func TestNudgeSkips(t *testing.T) {
	timedOut := executor.Status{State: executor.TimedOut}
	failed := executor.Status{State: executor.Exited, ExitCode: 1}
	notOK := func(r *agent.Result) { r.OK = false }
	noSession := func(r *agent.Result) { r.SessionID = "" }
	tests := []struct {
		name   string
		st     executor.Status
		res    func(*agent.Result)
		setup  func(*nudgeEnv)
		reason string
	}{
		{"exit error", failed, nil, nil, ""},
		{"timed out", timedOut, nil, nil, ""},
		{"gone", executor.Status{State: executor.Gone}, nil, nil, ""},
		{"result not ok", exited(), notOK, nil, ""},
		{"no session", exited(), noSession, nil, ""},
		{"file present", exited(), nil, func(e *nudgeEnv) {
			_ = os.MkdirAll(filepath.Dir(e.path), 0o755)
			_ = os.WriteFile(e.path, []byte("x"), 0o644)
		}, ""},
		{"out of time", exited(), nil, func(e *nudgeEnv) { e.h.Deadline = time.Now().Add(10 * time.Second) }, "out_of_time"},
		{"out of budget", exited(), nil, func(e *nudgeEnv) { e.d.Budget = 0.4 }, "out_of_budget"},
		{"adapter cannot resume", exited(), nil, func(e *nudgeEnv) { e.d.Agents = mustReg(t, &resumeSpy{canResume: false}) }, "no_resume"},
		{"adapter lacks Resumer", exited(), nil, func(e *nudgeEnv) { e.d.Agents = mustReg(t, &plainSpy{}) }, "no_resume"},
		{"executor cannot restart", exited(), nil, func(e *nudgeEnv) { e.ex.err = executor.ErrNoRestart }, "no_restart"},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			e := newNudgeEnv(t, &resumeSpy{canResume: true})
			if tc.setup != nil {
				tc.setup(e)
			}
			res := okResult()
			if tc.res != nil {
				tc.res(&res)
			}
			_, st, got, _ := Nudge(context.Background(), e.d, e.h, tc.st, res)
			if st.State != tc.st.State || got.CostUSD != res.CostUSD {
				t.Errorf("status or result changed")
			}
			if tc.name != "executor cannot restart" && e.ex.restarts != 0 {
				t.Errorf("restarts = %d", e.ex.restarts)
			}
			if tc.reason != "" && !strings.Contains(e.logs.String(), "reason="+tc.reason) {
				t.Errorf("log %s, want reason %s", e.logs, tc.reason)
			}
		})
	}
}

func TestNudgeStartErrorKeepsOriginal(t *testing.T) {
	e := newNudgeEnv(t, &resumeSpy{canResume: true})
	e.ex.err = errors.New("boom")
	res := okResult()
	_, st, got, stopped := Nudge(context.Background(), e.d, e.h, exited(), res)
	if stopped || st.State != executor.Exited || got.CostUSD != res.CostUSD || e.ex.restarts != 1 || !strings.Contains(e.logs.String(), "outcome=error") {
		t.Errorf("st %v got %+v log %s", st, got, e.logs)
	}
}

func mustReg(t *testing.T, a agent.Adapter) *agent.Registry {
	t.Helper()
	r, err := agent.NewRegistry(a)
	if err != nil {
		t.Fatal(err)
	}
	return r
}

// A nudge whose output cannot be parsed keeps the first run's result, so a
// written role file is not closed out as a failed run.
func TestNudgeParseErrorKeepsOriginal(t *testing.T) {
	e := newNudgeEnv(t, &resumeSpy{canResume: true})
	e.d.Parse = func(context.Context, executor.Handle, int) (agent.Result, error) {
		return agent.Result{}, errors.New("no result event")
	}
	res := okResult()
	_, _, got, stopped := Nudge(context.Background(), e.d, e.h, exited(), res)
	if stopped || !got.OK || got.CostUSD != res.CostUSD || got.SessionID != "sess-1" {
		t.Errorf("got %+v", got)
	}
	if _, err := os.Stat(e.path); err != nil {
		t.Error("role file not written")
	}
	if !strings.Contains(e.logs.String(), "outcome=written") {
		t.Errorf("log: %s", e.logs)
	}
}

func TestNudgeMessage(t *testing.T) {
	tests := []struct {
		stage, role string
		issue       int
		want        string
	}{
		{"review", "eng-review", 7, "Write your report to `.ard/7/review-eng-review.md` now. Make no other changes."},
		{"triage", "engineer", 1347, "Write your report to `.ard/1347/triage-engineer.md` now. Make no other changes."},
	}
	for _, tc := range tests {
		if got := NudgeMessage(tc.stage, tc.role, tc.issue); got != tc.want {
			t.Errorf("NudgeMessage(%q, %q, %d) = %q, want %q", tc.stage, tc.role, tc.issue, got, tc.want)
		}
	}
}

func TestResumeCommand(t *testing.T) {
	call := func(e *nudgeEnv, role config.Role, creds modelauth.Set) (executor.Command, error) {
		return ResumeCommand(e.d.Agents, e.d.Cfg, role, e.d.Stage, e.d.Issue, 1.5, 5, nil, e.h, creds, "sess-1", "hello")
	}
	t.Run("success", func(t *testing.T) {
		e := newNudgeEnv(t, &resumeSpy{canResume: true})
		cmd, err := call(e, e.d.Role, e.d.Creds)
		if err != nil || cmd.Path == "" || len(e.spy.got) != 1 {
			t.Fatalf("cmd %+v err %v specs %d", cmd, err, len(e.spy.got))
		}
		sp := e.spy.got[0]
		if !sp.KeepSession || sp.ResumeSession != "sess-1" || sp.ResumeMessage != "hello" || sp.MaxTurns != 5 ||
			sp.MaxBudgetUSD != 1.5 || sp.Stage != e.d.Stage || sp.Role != e.d.Role.Name || sp.Issue != 7 {
			t.Errorf("spec %+v", sp)
		}
	})
	t.Run("no credential", func(t *testing.T) {
		e := newNudgeEnv(t, &resumeSpy{canResume: true})
		_, err := call(e, e.d.Role, modelauth.Set{})
		if !errors.Is(err, modelauth.ErrNoCredential) || len(e.spy.got) != 0 {
			t.Errorf("err %v specs %d", err, len(e.spy.got))
		}
	})
	t.Run("unknown agent", func(t *testing.T) {
		e := newNudgeEnv(t, &resumeSpy{canResume: true})
		role := e.d.Role
		role.Agent = "nope"
		if _, err := call(e, role, e.d.Creds); err == nil {
			t.Error("want error")
		}
	})
}
