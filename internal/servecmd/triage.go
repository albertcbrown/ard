package servecmd

import (
	"context"
	"fmt"
	"strings"

	"github.com/albertcbrown/ard/internal/agentjob"
	"github.com/albertcbrown/ard/internal/closeout"
	"github.com/albertcbrown/ard/internal/controller"
	depslink "github.com/albertcbrown/ard/internal/deps"
	"github.com/albertcbrown/ard/internal/github"
	"github.com/albertcbrown/ard/internal/gitx"
	"github.com/albertcbrown/ard/internal/labels"
	"github.com/albertcbrown/ard/internal/triage"
)

// triageLoop builds the triage loop (#29). It reuses the process-wide
// executor, Finisher and result parser, so it adds no second Closer,
// committer or executor. It returns nil, and logs, when the executor cannot
// be built.
func triageLoop(w *wiring) controller.Loop {
	ex, err := w.newExecutor()
	if err != nil {
		w.Log.Error("triage.unavailable", "error", err)
		return nil
	}
	fin, err := w.finisher()
	if err != nil {
		w.Log.Error("triage.unavailable", "error", err)
		return nil
	}
	reg := newAgentRegistry()
	self, _ := w.selfLogin.Load().(string)
	return triage.New(triage.Deps{
		Self:   self,
		Mirror: w.mirror, Reader: w.Reader, Effects: w.Effects, Store: w.Store,
		Executor: ex, Finisher: fin,
		Pool: func() triage.Offerer { return w.Pool() },
		Wake: w.wakeLoops, Agents: reg, Parse: w.parseFunc(), Model: w.Model,
		Repo: w.Repo.String(), RepoDir: w.Root, Log: w.Log,
		PlanExists: planExists(w),
		OpenIssues: openIssues(w),
		MainSHA:    mainSHA(w), MainEntry: mainEntry(w),
		Approvals: &w.approvals, ReleaseParked: w.releaseParked(),
	})
}

const planRef = "refs/ard/gate/main"

// planExists returns the triage gate's plan check: it fetches main into a
// private ref and reports whether .ard/<issue>/plan.md is in that tree.
func planExists(w *wiring) func(context.Context, int) (bool, error) {
	return func(ctx context.Context, n int) (bool, error) {
		g := gitx.New("")
		if err := g.FetchRef(ctx, w.Root, w.RemoteURL, "+refs/heads/main:"+planRef, w.Token); err != nil {
			return false, fmt.Errorf("fetch main: %w", err)
		}
		_, ok, err := g.FileAt(ctx, w.Root, planRef, fmt.Sprintf(".ard/%d/plan.md", n), closeout.MaxRoleFileBytes)
		return ok, err
	}
}

// mainSHA fetches main into the gate's private ref and returns its SHA.
func mainSHA(w *wiring) func(context.Context) (string, error) {
	return func(ctx context.Context) (string, error) {
		g := gitx.New("")
		if err := g.FetchRef(ctx, w.Root, w.RemoteURL, "+refs/heads/main:"+planRef, w.Token); err != nil {
			return "", fmt.Errorf("fetch main: %w", err)
		}
		return g.RevParse(ctx, w.Root, planRef)
	}
}

// mainEntry reads one path's tree entry at sha; it never reads content.
func mainEntry(w *wiring) func(context.Context, string, string) (triage.TreeEntry, bool, error) {
	return func(ctx context.Context, sha, path string) (triage.TreeEntry, bool, error) {
		e, ok, err := gitx.New("").EntryAt(ctx, w.Root, sha, path)
		return triage.TreeEntry{Mode: e.Mode, Type: e.Type, Size: e.Size}, ok, err
	}
}

// openIssues lists the other open ard: issues with the files their plans name
// on main, for the triage roles' open-issues.md input.
func openIssues(w *wiring) func(context.Context, int) ([]agentjob.OpenIssue, error) {
	return func(ctx context.Context, except int) ([]agentjob.OpenIssue, error) {
		is, err := w.Reader.ListIssues(ctx, github.ListIssuesOpts{State: github.StateOpen})
		if err != nil {
			return nil, err
		}
		g := gitx.New("")
		if err := g.FetchRef(ctx, w.Root, w.RemoteURL, "+refs/heads/main:"+planRef, w.Token); err != nil {
			return nil, fmt.Errorf("fetch main: %w", err)
		}
		var out []agentjob.OpenIssue
		for _, i := range is {
			if i.Number == except || i.IsPR || len(out) >= agentjob.MaxOpenIssues || !hasARDLabel(i.Labels) {
				continue
			}
			o := agentjob.OpenIssue{Number: i.Number, Title: i.Title}
			b, ok, err := g.FileAt(ctx, w.Root, planRef, fmt.Sprintf(".ard/%d/plan.md", i.Number), closeout.MaxRoleFileBytes)
			if err == nil && ok {
				o.Files, _ = depslink.FilesOf(string(b), func(p string) bool {
					_, ok, err := g.EntryAt(ctx, w.Root, planRef, p)
					return err == nil && ok
				})
			}
			out = append(out, o)
		}
		return out, nil
	}
}

func hasARDLabel(ls []string) bool {
	for _, l := range ls {
		if strings.HasPrefix(strings.ToLower(l), labels.Prefix) {
			return true
		}
	}
	return false
}
