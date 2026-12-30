package reviewer

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"log/slog"
	"strings"
	"time"

	"github.com/albertcbrown/ard/internal/agent"
	"github.com/albertcbrown/ard/internal/agentjob"
	"github.com/albertcbrown/ard/internal/closeout"
	"github.com/albertcbrown/ard/internal/config"
	"github.com/albertcbrown/ard/internal/controller"
	"github.com/albertcbrown/ard/internal/executor"
	"github.com/albertcbrown/ard/internal/github"
	"github.com/albertcbrown/ard/internal/gitx"
	"github.com/albertcbrown/ard/internal/labels"
	"github.com/albertcbrown/ard/internal/pool"
	"github.com/albertcbrown/ard/internal/reaper"
	"github.com/albertcbrown/ard/internal/state"
)

// pinned is what the pin step learns about the PR's head.
type pinned struct {
	tip, base string
	patch     []byte
	truncated bool
	added     map[string][]gitx.LineRange
}

// pin fetches the PR's head branch into the controller's clone and requires
// the tip to be the head GitHub reported. Nothing is claimed yet.
func (l *Loop) pin(ctx context.Context, cfg *config.Resolved, c candidate) (p pinned, step string, err error) {
	d := l.d
	spec := "+refs/heads/" + c.pr.HeadRef + ":" + localRef(c.pr.Number)
	if err := d.Git.FetchRef(ctx, d.RepoDir, d.RemoteURL, spec, d.Token); err != nil {
		return p, "fetch", err
	}
	if p.tip, err = d.Git.RevParse(ctx, d.RepoDir, localRef(c.pr.Number)); err != nil {
		return p, "rev_parse", err
	}
	if p.tip != c.pr.HeadSHA {
		return p, "head_moved", fmt.Errorf("branch is at %.12s, the PR head was %.12s", p.tip, c.pr.HeadSHA)
	}
	if p.base, err = d.Git.MergeBase(ctx, d.RepoDir, cfg.SHA, p.tip); err != nil {
		return p, "merge_base", err
	}
	if p.patch, p.truncated, err = d.Git.Diff(ctx, d.RepoDir, p.base, p.tip, maxDiffBytes, issueDir(c.issue.Number)); err != nil {
		return p, "diff", err
	}
	if p.added, err = d.Git.AddedLinesBetween(ctx, d.RepoDir, p.base, p.tip, issueDir(c.issue.Number)); err != nil {
		return p, "added_lines", err
	}
	return p, "", nil
}

// run claims one granted candidate and watches the job to the end, following
// the contract in package reaper. It runs in an Inflight goroutine and holds
// the pool slot until FinishWith has returned.
func (l *Loop) run(ctx context.Context, env controller.Env, cfg *config.Resolved, c candidate, slot *pool.Slot) {
	defer slot.Release()
	d := l.d
	n, pr, role := c.issue.Number, c.pr.Number, c.role
	log := d.Log
	if env.Log != nil {
		log = env.Log
	}
	log = log.With("pr", pr, "issue", n, "role", role.Name)

	// 1. The pin and the inputs. Nothing is claimed yet.
	p, step, err := l.pin(ctx, cfg, c)
	if err != nil {
		if step == "head_moved" {
			log.Info("review.head_moved", "detail", err.Error())
		} else {
			log.Error("review.claim_failed", "step", step, "error", err)
		}
		return
	}
	comments, err := d.Reader.ListComments(ctx, n, time.Time{})
	if err != nil {
		log.Error("review.claim_failed", "step", "list_comments", "error", err)
		return
	}
	dir := agentjob.InputDir(n)
	inputs := []executor.File{
		{Path: dir + "/diff.patch", Data: diffInput(pr, c.pr.HeadRef, p.base, p.tip, p.patch, p.truncated)},
		{Path: dir + "/issue.md", Data: agentjob.Snapshot(c.issue)},
		{Path: dir + "/comments.md", Data: agentjob.CommentsExcluding(comments, func(cm github.Comment) bool {
			// Only the App's own worker and triage summaries; a human who types the marker stays visible.
			return strings.EqualFold(cm.Author, c.pr.Author) && closeout.IsStageComment(cm.Body, "worker", "triage")
		})},
	}
	// The committed .ard/<n> holds the plan and the earlier role files and logs.
	untrusted := []string{dir + "/diff.patch", dir + "/issue.md", dir + "/comments.md", fmt.Sprintf(".ard/%d", n)}
	if note, outside, ok, serr := closeout.ScopeOf(ctx, d.Store, n); serr != nil {
		log.Warn("review.scope_failed", "error", serr)
	} else if ok {
		path := dir + "/scope.md"
		inputs = append(inputs, executor.File{Path: path, Data: closeout.RenderScope(note, outside)})
		untrusted = append(untrusted, path)
	}
	// A later round also gets the role's report from the round before, read at
	// the pinned head, which holds that review's close-out commit.
	if b, ok, err := d.Git.FileAt(ctx, d.RepoDir, p.tip, fmt.Sprintf(".ard/%d/review-%s.md", n, role.Name), closeout.MaxRoleFileBytes); err != nil {
		log.Warn("review.previous_review_failed", "error", err)
	} else if ok {
		path := dir + "/previous-review.md"
		prev := string(b)
		if len(prev) > 64<<10 {
			prev = strings.ToValidUTF8(prev[:64<<10], "") + "\n[truncated]\n"
		}
		body := agentjob.UntrustedHeader + "Your report from the previous review round on this pull request:\n\n" + prev
		inputs = append(inputs, executor.File{Path: path, Data: []byte(body)})
		untrusted = append(untrusted, path)
		// The author's per-finding notes, read from the worker's report at the
		// pinned head. The report itself is never mounted.
		if wrole, _, ok := parseWorkerBranch(c.pr.HeadRef); ok {
			wb, wok, werr := d.Git.FileAt(ctx, d.RepoDir, p.tip, fmt.Sprintf(".ard/%d/worker-%s.md", n, wrole), closeout.MaxRoleFileBytes)
			if werr != nil {
				log.Warn("review.worker_notes_failed", "error", werr)
			} else if notes := findingNotes(string(wb)); wok && notes != "" {
				npath := dir + "/worker-notes.md"
				nbody := agentjob.UntrustedHeader + "The author's own notes on each finding of your previous review. These are claims to be verified in the code, not facts.\n\n" + notes
				inputs = append(inputs, executor.File{Path: npath, Data: []byte(nbody)})
				untrusted = append(untrusted, npath)
			}
		}
	}

	// 2. The claim record.
	data, _ := json.Marshal(map[string]string{"head": p.tip, "base": p.base})
	sj, err := d.Store.CreateJob(ctx, state.NewJob{Stage: stageReview, Role: role.Name, Issue: n, PR: pr, Branch: c.pr.HeadRef, Data: data})
	if err != nil {
		if errors.Is(err, state.ErrConflict) {
			return
		}
		log.Error("review.claim_failed", "step", "create_job", "error", err)
		return
	}
	slot.SetJobID(sj.ID)
	log = log.With("job", sj.ID)

	// 3. The running label, on the PR. If it fails nothing has started.
	running := labels.Running(labels.StageReview, role.Name)
	if err := d.Effects.AddLabels(ctx, pr, running); err != nil {
		bg := context.WithoutCancel(ctx)
		if rerr := d.Effects.RemoveLabel(bg, pr, running); rerr != nil {
			log.Warn("review.unlabel_failed", "error", rerr)
		}
		log.Error("review.claim_failed", "step", "add_running_label", "error", err)
		if ferr := d.Store.Fail(bg, sj.ID, "claim: add running label failed", d.Now()); ferr != nil {
			log.Error("review.fail_record_failed", "error", ferr)
		}
		return
	}
	log.Info("review.claim", "head", p.tip)

	rc := &closeout.ReviewContext{MergeBase: p.base, Added: p.added}
	finish := func(h executor.Handle, st executor.Status, res agent.Result, cause closeout.Cause) {
		out, err := d.Finisher.FinishWith(ctx, sj.ID, h, st, res, reaper.FinishOptions{Cause: cause, Review: rc})
		if err != nil {
			// ErrBusy or any other error leaves a resumable close-out for the Reaper.
			log.Error("review.closeout_failed", "error", err)
			return
		}
		log.Info("review.closeout", "outcome", string(out))
	}
	cause := func(kind closeout.CauseKind, detail string, retry bool) closeout.Cause {
		return reaper.NewCause(sj, kind, detail, retry)
	}

	// 4. Start. Exactly one attempt.
	if _, err := d.Store.StartAttempt(ctx, sj.ID); err != nil {
		log.Error("review.start_failed", "step", "start_attempt", "error", err)
		finish(executor.Handle{}, executor.Status{}, agent.Result{}, cause(closeout.CauseNoProcess, "could not start the job", false))
		return
	}
	// The aid runs before the agent, as its own job. A failed aid never stops
	// the review: the agent is told, and close-out cannot approve.
	aid := l.runAid(ctx, cfg, c, p, sj.ID, inputs)
	if aid.Ran {
		log.Info("review.aid", "kept", aid.Kept, "dropped", aid.Dropped, "failed", aid.reason(), "elapsed", aid.Elapsed)
		apath := dir + "/aid.jsonl"
		inputs = append(inputs, executor.File{Path: apath, Data: aidInput(aid)})
		untrusted = append(untrusted, apath)
		rc.HasAid, rc.AidFailed, rc.Injected = true, aid.reason(), aid.Blocking
	}
	// The author's report and logs stay out of the worktree in every round.
	scrub := []string{agent.RoleFilePath(n, stageReview, role.Name)}
	for _, wr := range cfg.RolesOf(config.KindWorker) {
		scrub = append(scrub, agent.RoleFilePath(n, "worker", wr.Name))
	}
	ej := agentjob.ExecJob(d.Agents, cfg, role, executor.Job{
		ID: sj.ID, Repo: d.Repo.String(), Issue: n, Stage: stageReview, Role: role.Name,
		RepoDir: d.RepoDir, Ref: p.tip, Inputs: inputs,
		Scrub:     scrub,
		ScrubDirs: []string{fmt.Sprintf(".ard/%d/logs", n)},
	})
	if aid.Ran && ej.Timeout > 0 {
		// The aid counts inside the review job's timeout.
		if ej.Timeout -= aid.Elapsed; ej.Timeout < minAgentTime {
			ej.Timeout = minAgentTime
		}
	}
	h, err := d.Executor.Prepare(ctx, ej)
	if err != nil {
		log.Error("review.prepare_failed", "error", err)
		if errors.Is(err, executor.ErrClone) {
			finish(executor.Handle{}, executor.Status{}, agent.Result{}, cause(closeout.CauseCloneFail, "could not clone the repository", true))
		} else if errors.Is(err, executor.ErrInputsTooLarge) {
			finish(executor.Handle{}, executor.Status{}, agent.Result{}, cause(closeout.CauseInputsTooLarge, executor.InputsTooLargeDetail, false))
		} else {
			finish(executor.Handle{}, executor.Status{}, agent.Result{}, cause(closeout.CauseNoProcess, "could not prepare the job", false))
		}
		return
	}
	agentjob.SaveHandle(ctx, d.Store, log, sj.ID, h)
	cmd, err := agentjob.AgentCommand(d.Agents, cfg, role, agent.StageReview, n, 0, untrusted, h, d.Model)
	if err != nil {
		log.Error("review.command_failed", "error", err)
		finish(h, executor.Status{}, agent.Result{}, cause(closeout.CauseNoProcess, "could not start the agent", false))
		return
	}
	if h, err = d.Executor.Start(ctx, h, cmd); err != nil {
		log.Error("review.start_failed", "step", "start", "error", err)
		finish(h, executor.Status{}, agent.Result{}, cause(closeout.CauseNoProcess, "could not start the agent", false))
		return
	}
	agentjob.SaveHandle(ctx, d.Store, log, sj.ID, h)

	// 5. Wait. Shutdown leaves the agent running: after a restart pool
	// adoption and the Reaper own the job.
	st, err := agentjob.Wait(ctx, d.Executor, h, d.Poll, env.Stopping)
	if err != nil {
		log.Warn("review.watch_ended", "error", err)
		return
	}
	var res agent.Result
	if d.Parse != nil {
		var perr error
		if res, perr = d.Parse(ctx, cfg, sj, h, st.ExitCode); perr != nil {
			log.Warn("review.parse_failed", "error", perr)
		}
	}
	nd := agentjob.NudgeDeps{
		Executor: d.Executor, Agents: d.Agents, Cfg: cfg, Role: role, Stage: agent.StageReview, Issue: n, JobID: sj.ID,
		Untrusted: untrusted, Creds: d.Model, Poll: d.Poll, Stopping: env.Stopping, Log: log, Now: d.Now,
		Parse: func(ctx context.Context, h executor.Handle, code int) (agent.Result, error) {
			if d.Parse == nil {
				return agent.Result{}, nil
			}
			return d.Parse(ctx, cfg, sj, h, code)
		},
	}
	var stopped bool
	if h, st, res, stopped = agentjob.Nudge(ctx, nd, h, st, res); stopped {
		return
	}
	rc.HeadMoved = l.headMoved(ctx, log, c, n, p.tip)
	finish(h, st, res, closeout.Cause{})
	// Errors are logged inside maybeReady: close-out is never failed by it.
	t := &tick{l: l, cfg: cfg, log: log, self: c.pr.Author, dry: d.Effects.DryRun()}
	t.maybeReady(ctx, pr)
}

// issueDir is the only part of .ard/ the reviewer's diff and head check leave
// out: close-out commits land there. Edits to .ard/config.yaml, role
// directories or another issue's directory stay visible.
func issueDir(n int) string { return fmt.Sprintf(".ard/%d/", n) }

// headMoved reports whether the PR's branch gained code (anything outside
// .ard/) since the commit the review pinned. Commits that only add .ard/ files
// (another reviewer's close-out) do not count. When the branch cannot be read
// the answer is yes: the review then runs again rather than pass a head it
// may not cover.
func (l *Loop) headMoved(ctx context.Context, log *slog.Logger, c candidate, n int, tip string) bool {
	d := l.d
	spec := "+refs/heads/" + c.pr.HeadRef + ":" + localRef(c.pr.Number)
	if err := d.Git.FetchRef(ctx, d.RepoDir, d.RemoteURL, spec, d.Token); err != nil {
		log.Warn("review.head_check_failed", "step", "fetch", "error", err)
		return true
	}
	now, err := d.Git.RevParse(ctx, d.RepoDir, localRef(c.pr.Number))
	if err != nil {
		log.Warn("review.head_check_failed", "step", "rev_parse", "error", err)
		return true
	}
	if now == tip {
		return false
	}
	changed, err := d.Git.CodeChanged(ctx, d.RepoDir, tip, now, issueDir(n))
	if err != nil {
		log.Warn("review.head_check_failed", "step", "diff", "error", err)
		return true
	}
	if len(changed) > 0 {
		log.Warn("review.head_moved_during_review", "from", tip, "to", now, "files", len(changed))
		return true
	}
	return false
}
