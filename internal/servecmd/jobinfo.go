package servecmd

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"regexp"
	"strings"
	"time"

	"github.com/albertcbrown/ard/internal/agent"
	"github.com/albertcbrown/ard/internal/agent/claude"
	"github.com/albertcbrown/ard/internal/agentjob"
	"github.com/albertcbrown/ard/internal/executor"
	"github.com/albertcbrown/ard/internal/state"
	"github.com/albertcbrown/ard/internal/ui"
)

// maxJobFile caps a file the job page reads; invariant 7 caps committed logs
// at the same size.
const maxJobFile = 1 << 20

// logWindow is how far a log's timestamp may be from the job's start.
const logWindow = 10 * time.Minute

// jobStore is the slice of state.Store the job page reads.
type jobStore interface {
	Job(ctx context.Context, id string) (state.Job, error)
	JobUsage(ctx context.Context, jobID string) (state.JobUsage, error)
	IssueJobs(ctx context.Context, issue int) ([]state.Job, error)
}

// jobGit is the read-only slice of gitx the job page uses, on the
// controller's own bare clone.
type jobGit interface {
	RevParse(ctx context.Context, dir, ref string) (string, error)
	ListTree(ctx context.Context, dir, rev, prefix string) ([]string, error)
	FileAt(ctx context.Context, dir, rev, path string, maxBytes int64) ([]byte, bool, error)
}

// jobRefs are the clone refs searched for committed files, in order. The seed
// ref is only set at startup, the merge and janitor refs are refreshed by the
// loops, so the first that holds a file wins.
var jobRefs = []string{mergeRefName, janitorRef, seedRef}

const mergeRefName = "refs/ard/merge/main"

// jobInfoSource implements ui.JobSource. It reads the state DB and committed
// blobs of the controller clone; it never reads a host log and never runs the
// redactor, so only the committed, redacted copy of a log can be shown.
type jobInfoSource struct {
	store jobStore
	git   jobGit
	clone string
}

func newJobInfoSource(store jobStore, git jobGit, clone string) *jobInfoSource {
	return &jobInfoSource{store: store, git: git, clone: clone}
}

var logTimeRE = regexp.MustCompile(`^[0-9]{8}T[0-9]{6}(?:\.[0-9]{3})?Z$`)

// committedPathRE is the only shape of path File reads.
var committedPathRE = regexp.MustCompile(`^\.ard/[0-9]+/(?:[a-z0-9][a-z0-9-]*\.md|logs/[a-z0-9][A-Za-z0-9.-]*\.(?:log|jsonl)|costs/[A-Za-z0-9]+\.json)$`)

func (s *jobInfoSource) Job(ctx context.Context, id string) (ui.JobFacts, []ui.JobFile, error) {
	j, err := s.store.Job(ctx, id)
	if err != nil {
		return ui.JobFacts{}, nil, fmt.Errorf("load job: %w", err)
	}
	u, err := s.store.JobUsage(ctx, id)
	if err != nil {
		return ui.JobFacts{}, nil, fmt.Errorf("load job usage: %w", err)
	}
	f := ui.JobFacts{ID: j.ID, Stage: j.Stage, Role: j.Role, Status: string(j.Status), Attempt: j.Attempt,
		Start: j.CreatedAt, End: j.EndedAt, CostUSD: j.CostUSD, FailReason: j.FailReason, Branch: j.Branch, PR: j.PR}
	if f.CostUSD == nil {
		f.CostUSD = u.CostUSD
	}
	if t := u.Tokens; t != nil {
		f.Tokens = &ui.JobTokens{Input: t.Input, Output: t.Output, CacheWrite: t.CacheWrite, CacheRead: t.CacheRead}
	}
	if !j.EndedAt.IsZero() && !j.CreatedAt.IsZero() {
		f.Duration = j.EndedAt.Sub(j.CreatedAt)
	}
	files, err := s.files(ctx, j)
	if err != nil {
		return f, nil, err
	}
	return f, files, nil
}

// IssueJobs lists every job of one issue, oldest first. Cost is the job
// record's own; it does not query usage per job.
func (s *jobInfoSource) IssueJobs(ctx context.Context, issue int) ([]ui.IssueJob, error) {
	jobs, err := s.store.IssueJobs(ctx, issue)
	if err != nil {
		return nil, fmt.Errorf("load issue jobs: %w", err)
	}
	out := make([]ui.IssueJob, 0, len(jobs))
	for _, j := range jobs {
		ij := ui.IssueJob{JobID: j.ID, Stage: j.Stage, Role: j.Role, Status: string(j.Status), Attempt: j.Attempt,
			Start: j.CreatedAt, End: j.EndedAt, CostUSD: j.CostUSD, PR: j.PR}
		if !j.EndedAt.IsZero() && !j.CreatedAt.IsZero() {
			ij.Duration = j.EndedAt.Sub(j.CreatedAt)
		}
		out = append(out, ij)
	}
	return out, nil
}

// refs returns the refs of the clone that resolve.
func (s *jobInfoSource) refs(ctx context.Context) []string {
	var out []string
	for _, r := range jobRefs {
		if _, err := s.git.RevParse(ctx, s.clone, r); err == nil {
			out = append(out, r)
		}
	}
	return out
}

// has reports whether path is committed at any ref.
func (s *jobInfoSource) has(ctx context.Context, refs []string, p string) (bool, error) {
	for _, r := range refs {
		names, err := s.git.ListTree(ctx, s.clone, r, p)
		if err != nil {
			return false, err
		}
		if len(names) == 1 && names[0] == p {
			return true, nil
		}
	}
	return false, nil
}

func (s *jobInfoSource) files(ctx context.Context, j state.Job) ([]ui.JobFile, error) {
	if j.Issue <= 0 {
		return nil, nil
	}
	refs := s.refs(ctx)
	closeout := fmt.Sprintf(".ard/%d/%s-%s.md", j.Issue, j.Stage, j.Role)
	costs := fmt.Sprintf(".ard/%d/costs/%s.json", j.Issue, j.ID)
	out := []ui.JobFile{{Label: "close-out", Path: closeout}, {Label: "log"}, {Label: "prompt"}, {Label: "costs", Path: costs}}
	var err error
	if out[0].Present, err = s.has(ctx, refs, closeout); err != nil {
		return nil, fmt.Errorf("list close-out: %w", err)
	}
	if out[3].Present, err = s.has(ctx, refs, costs); err != nil {
		return nil, fmt.Errorf("list costs record: %w", err)
	}
	logPath, err := s.findLog(ctx, refs, j)
	if err != nil {
		return nil, fmt.Errorf("list logs: %w", err)
	}
	out[1].Path, out[1].Present = logPath, logPath != ""
	if logPath == "" {
		out[1].Note = ui.NoRedactedCopy
	}
	if pp := promptPath(j); pp != "" {
		prefs, _ := s.promptRefs(ctx, j, refs)
		if out[2].Present, err = s.has(ctx, prefs, pp); err != nil {
			return nil, fmt.Errorf("list role prompt: %w", err)
		}
	}
	for i := range out {
		if !out[i].Present && out[i].Note == "" {
			out[i].Note = "not committed yet"
		}
	}
	return out, nil
}

// findLog picks the committed log of the job: the one named
// <stage>-<role>-<timestamp>.log whose timestamp is nearest the job's start
// within logWindow. A tie gives none.
func (s *jobInfoSource) findLog(ctx context.Context, refs []string, j state.Job) (string, error) {
	prefix := fmt.Sprintf(".ard/%d/logs/", j.Issue)
	head := j.Stage + "-" + j.Role + "-"
	best, bestD, tie := "", time.Duration(0), false
	seen := map[string]bool{}
	for _, r := range refs {
		names, err := s.git.ListTree(ctx, s.clone, r, prefix)
		if err != nil {
			return "", err
		}
		for _, p := range names {
			base, ok := strings.CutPrefix(p, prefix)
			if !ok || seen[p] || !strings.HasPrefix(base, head) || !strings.HasSuffix(base, ".log") {
				continue
			}
			seen[p] = true
			ts := strings.TrimSuffix(strings.TrimPrefix(base, head), ".log")
			if !logTimeRE.MatchString(ts) || !committedPathRE.MatchString(p) {
				continue
			}
			t, err := parseLogTime(ts)
			if err != nil || j.CreatedAt.IsZero() {
				continue
			}
			d := t.Sub(j.CreatedAt)
			if d < 0 {
				d = -d
			}
			if d > logWindow {
				continue
			}
			switch {
			case best == "" || d < bestD:
				best, bestD, tie = p, d, false
			case d == bestD:
				tie = true
			}
		}
	}
	if tie {
		return "", nil
	}
	return best, nil
}

func parseLogTime(ts string) (time.Time, error) {
	if strings.Contains(ts, ".") {
		return time.Parse("20060102T150405.000Z", ts)
	}
	return time.Parse("20060102T150405Z", ts)
}

// rawSibling reads the committed raw stream (.jsonl) that sits beside the
// committed log at logPath. ok is false when there is none.
func (s *jobInfoSource) rawSibling(ctx context.Context, logPath string) (string, bool, error) {
	jp := strings.TrimSuffix(logPath, ".log") + ".jsonl"
	if jp == logPath || !committedPathRE.MatchString(jp) {
		return "", false, nil
	}
	for _, r := range s.refs(ctx) {
		b, ok, err := s.git.FileAt(ctx, s.clone, r, jp, maxJobFile)
		if err != nil {
			return "", false, fmt.Errorf("read %s: %w", jp, err)
		}
		if ok {
			return string(b), true, nil
		}
	}
	return "", false, nil
}

// File returns the committed content of path, which must be one of the paths
// Job lists for the job. ok is false when it is not committed.
func (s *jobInfoSource) File(ctx context.Context, jobID, p string) (string, bool, error) {
	if !committedPathRE.MatchString(p) {
		return "", false, fmt.Errorf("file %q: not a committed job output path", p)
	}
	j, err := s.store.Job(ctx, jobID)
	if err != nil {
		return "", false, fmt.Errorf("load job: %w", err)
	}
	refs := s.refs(ctx)
	listed, err := s.files(ctx, j)
	if err != nil {
		return "", false, err
	}
	allowed := false
	for _, f := range listed {
		if f.Path == p && f.Present {
			allowed = true
		}
	}
	if !allowed {
		for _, f := range listed {
			if f.Path == p {
				return "", false, nil
			}
		}
		return "", false, fmt.Errorf("file %q: not an output file of job %s", p, jobID)
	}
	var errs []error
	for _, r := range refs {
		b, ok, err := s.git.FileAt(ctx, s.clone, r, p, maxJobFile)
		if err != nil {
			errs = append(errs, err)
			continue
		}
		if ok {
			return string(b), true, nil
		}
	}
	if len(errs) > 0 {
		return "", false, fmt.Errorf("read %s: %w", p, errors.Join(errs...))
	}
	return "", false, nil
}

// promptDirs maps a job stage to its role directory under .ard/.
var promptDirs = map[string]string{"triage": "triage", "worker": "workers", "review": "reviewers"}

var roleNameRE = regexp.MustCompile(`^[a-z0-9][a-z0-9-]*$`)

// promptPath is the committed path of the job's role prompt, or "" when the
// job has none (a scanner job, or an unknown stage or role).
func promptPath(j state.Job) string {
	d, ok := promptDirs[j.Stage]
	if !ok || j.Issue <= 0 || !roleNameRE.MatchString(j.Role) {
		return ""
	}
	return fmt.Sprintf(".ard/%s/%s/prompt.txt", d, j.Role)
}

// promptRefs lists the refs to read the role prompt from: the job's config
// snapshot (the base commit recorded in its handle) when the clone has it,
// then the clone's own refs. snapshot is false when only the latter apply.
func (s *jobInfoSource) promptRefs(ctx context.Context, j state.Job, refs []string) (out []string, snapshot bool) {
	var h executor.Handle
	if len(j.Handle) > 0 && json.Unmarshal(j.Handle, &h) == nil && h.BaseSHA != "" && !strings.HasPrefix(h.BaseSHA, "-") {
		if _, err := s.git.RevParse(ctx, s.clone, h.BaseSHA); err == nil {
			return []string{h.BaseSHA}, true
		}
	}
	return refs, false
}

// Prompt returns the role prompt of the job at its config snapshot, the user
// message the adapter sent (as far as it can be rebuilt) and the input file
// names. It reads committed blobs of the clone only, never the host role dir.
func (s *jobInfoSource) Prompt(ctx context.Context, jobID string) (ui.JobPrompt, error) {
	j, err := s.store.Job(ctx, jobID)
	if err != nil {
		return ui.JobPrompt{}, fmt.Errorf("load job: %w", err)
	}
	var p ui.JobPrompt
	pp := promptPath(j)
	if pp == "" {
		p.Note = "no role prompt for this job"
		return p, nil
	}
	refs, snap := s.promptRefs(ctx, j, s.refs(ctx))
	var errs []error
	for _, r := range refs {
		b, ok, err := s.git.FileAt(ctx, s.clone, r, pp, maxJobFile)
		if err != nil {
			errs = append(errs, err)
			continue
		}
		if ok {
			p.RolePrompt, p.RolePromptOK = string(b), true
			break
		}
	}
	switch {
	case p.RolePromptOK && !snap:
		p.Note = "config snapshot not found; showing the current committed copy"
	case !p.RolePromptOK && len(errs) > 0:
		return p, fmt.Errorf("read %s: %w", pp, errors.Join(errs...))
	case !p.RolePromptOK:
		p.Note = "role prompt not found in the clone: " + pp
	}
	dir := agentjob.InputDir(j.Issue)
	p.Inputs = []string{dir + "/issue.md", dir + "/comments.md"}
	p.UserMessage = claude.UserMessage(agent.Spec{Stage: j.Stage, Role: j.Role, Issue: j.Issue,
		PromptFile: j.Role + "/prompt.txt", Untrusted: p.Inputs})
	// Network, worker roles and the full input list are not stored on the job.
	p.UserMessageOK = false
	if p.Note != "" {
		p.Note += "; "
	}
	p.Note += "user message partly rebuilt"
	return p, nil
}
