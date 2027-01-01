package closeout

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"io/fs"
	"log/slog"
	"os"
	"path/filepath"
	"slices"
	"sort"
	"strings"
	"time"

	"github.com/albertcbrown/ard/internal/agent"
	"github.com/albertcbrown/ard/internal/agent/claude"
	"github.com/albertcbrown/ard/internal/agent/kimi"
	"github.com/albertcbrown/ard/internal/agent/transcript"
	"github.com/albertcbrown/ard/internal/labels"
	"github.com/albertcbrown/ard/internal/redact"
	"github.com/albertcbrown/ard/internal/timefmt"
)

const (
	maxFiles     = 100
	maxFileBytes = 1 << 20
)

// Prepare reads a finished job's worktree and host log and decides what
// close-out will do. It changes nothing outside Deps.StagingDir: the cleaned
// bytes of every file to commit are staged there, and the returned Record
// (phase prepared) holds the plan. From here on Resume uses only the staged
// bytes and the plan, never the worktree.
//
// The role file counts only if this job wrote it. The executor scrubs the
// job's role file from the worktree before the agent runs (executor.Job.Scrub),
// so a file that exists now was written by the agent, even when its bytes match
// the base commit. A role file the job removed and did not write again fails
// the job as "role file not written by this job" and is never parsed.
//
// Only files under .ard/<issue#>/ that changed since the worktree's base
// commit are collected, so a newer issue.md that landed on main during the
// job is never overwritten. Of those, only what the job's allowlist permits
// (WritableFor) is committed; any other change fails the job as needs-human
// and commits only the log. Every file and the log pass through the redactor;
// a hit or an error withholds the file (fail closed). A failed job commits
// only its log.
func Prepare(ctx context.Context, j Job, d Deps) (Record, error) {
	if err := j.validate(); err != nil {
		return Record{}, err
	}
	if d.NewRedactor == nil || d.Changed == nil || d.BaseFile == nil || d.StagingDir == "" {
		return Record{}, errors.New("closeout: Deps needs NewRedactor, Changed, BaseFile and StagingDir")
	}
	red, err := d.NewRedactor(j)
	if err != nil {
		return Record{}, fmt.Errorf("closeout job %s: redactor: %w", j.ID, err)
	}
	stage := filepath.Join(d.StagingDir, j.ID)
	if err := os.RemoveAll(stage); err != nil {
		return Record{}, fmt.Errorf("closeout job %s: clear staging: %w", j.ID, err)
	}
	if err := os.MkdirAll(stage, 0o700); err != nil {
		return Record{}, fmt.Errorf("closeout job %s: staging: %w", j.ID, err)
	}
	n := j.Issue
	if n < 0 { // dry-run issues are synthetic and negative
		n = -n
	}
	dir := fmt.Sprintf(".ard/%d/", n)
	rolePath := agent.RoleFilePath(n, j.Stage, j.Role)

	// 1. Decide whether the agent's result is usable.
	var (
		rf       RoleFile
		failed   string
		denied   string // write-allowlist violation, "" when none
		cands    []candidate
		roleSeen bool
	)
	switch {
	case j.Cause.Kind != "":
		failed = string(j.Cause.Kind)
		if j.Cause.Detail != "" {
			failed += ": " + j.Cause.Detail
		}
	case j.Stage == StageWorker && j.Worker != nil && j.Worker.Reopened:
		// No agent ran: the result is the earlier job's, passed in Summary.
		rf = RoleFile{Role: j.Role, Status: StatusDone, Summary: j.Worker.Summary}
	case j.ExitCode != 0:
		failed = fmt.Sprintf("agent exited %d", j.ExitCode)
	default:
		cands, failed, err = collect(ctx, j, d, dir, rolePath)
		if err != nil {
			return Record{}, err
		}
		if failed == "" {
			var deleted bool
			for _, c := range cands {
				if c.path == rolePath {
					roleSeen, deleted = !c.delete, c.delete
				}
			}
			if !roleSeen {
				// Unchanged against base but present: the executor scrubbed
				// it, so the agent wrote it again, byte for byte.
				var extra *candidate
				extra, failed, err = rewritten(j, rolePath, deleted)
				if err != nil {
					return Record{}, err
				}
				if extra != nil {
					cands = append(cands, *extra)
					roleSeen = true
				}
			}
		}
		if failed == "" {
			rf, failed, err = readResult(j, rolePath, d.log())
			if err != nil {
				return Record{}, err
			}
		}
		if failed == "" {
			denied, err = checkWrites(ctx, j, d, n, cands)
			if err != nil {
				return Record{}, err
			}
		}
	}

	// 2. Redact and stage.
	var (
		files       []FileRef
		hit         string // first non-log file that was flagged, with rule ids
		summary     string
		findings    []Finding // of the redacted role file
		networkLost bool      // the redacted network list no longer parses
		inputsLost  bool      // the redacted inputs list no longer parses
		inputs      []Input
		assess      Assessment // size, risk and areas of the redacted role file
		network     []NetworkNeed
		unreadable  bool // the redacted role file no longer parses
		downgraded  bool
	)
	if failed == "" && denied == "" && j.Stage == StageReview && rf.DowngradeVerdict() {
		downgraded = true
		d.log().Warn("closeout.review_verdict_downgraded", "job", j.ID, "role", j.Role, "from", VerdictApprove, "to", VerdictChanges)
	}
	aidNote := ""
	if failed == "" && denied == "" && j.Stage == StageReview {
		_, rf.Verdict, aidNote = aidAdjust(j.Review, rf.Verdict, nil)
	}
	if failed == "" && denied == "" {
		for _, c := range cands {
			if c.delete {
				files = append(files, FileRef{Path: c.path, Delete: true})
				continue
			}
			if c.noCommit && c.path != rolePath {
				continue
			}
			res, terr := red.Text(ctx, c.data)
			if terr != nil || res.Flagged {
				hit = fmt.Sprintf("secret scan %s %s", verdictWord(terr), c.path)
				if res.Flagged {
					hit += " (rules: " + ruleList(res.Findings) + ")"
				}
				break
			}
			if c.path == rolePath {
				if crf, perr := Parse(res.Clean); perr == nil {
					summary, findings, network = crf.Summary, crf.Findings, crf.Network
					inputs = crf.Inputs
					assess = Assessment{Size: crf.Size, Risk: crf.Risk, Areas: crf.Areas, Globs: crf.Files}
				} else if j.Stage == StageReview {
					unreadable = true
				} else if rf.Status == StatusNeedsNetwork {
					networkLost = true
				} else if len(rf.Inputs) > 0 {
					inputsLost = true
				}
			}
			if c.noCommit {
				continue
			}
			ref, werr := stageFile(stage, c.path, res.Clean)
			if werr != nil {
				return Record{}, fmt.Errorf("closeout job %s: %w", j.ID, werr)
			}
			files = append(files, ref)
		}
		if hit != "" {
			files = nil
		}
	}

	// 3. The log.
	logWithheld, logReason := false, ""
	var logRef, jsonlRef *FileRef
	var tail string
	if j.LogPath != "" {
		logRef, jsonlRef, tail, logReason, err = prepareLog(ctx, red, j, n, stage)
		if err != nil {
			return Record{}, err
		}
		logWithheld = logRef == nil
	}
	if logRef != nil {
		files = append(files, *jsonlRef, *logRef)
	}
	// The earlier agent steps' logs of a worker job.
	var extraPaths []string
	taken := map[string]bool{}
	if logRef != nil {
		taken[logRef.Path] = true
	}
	for _, extra := range j.ExtraLogs {
		ej := j
		ej.LogPath = extra
		ref, jref, _, why, perr := prepareLog(ctx, red, ej, n, stage)
		if perr != nil {
			return Record{}, perr
		}
		if ref == nil {
			logWithheld = true
			if logReason != "" {
				logReason += "; "
			}
			logReason += "extra log: " + why
			continue
		}
		if taken[ref.Path] {
			continue
		}
		taken[ref.Path] = true
		files = append(files, *jref, *ref)
		extraPaths = append(extraPaths, ref.Path)
	}

	// 4. The plan.
	var plan Plan
	switch {
	case failed != "" && j.Cause.Kind == CauseUsageLimit:
		plan = limitedPlan(j, cleanReason(ctx, red, failed))
	case failed != "" && j.Cause.Retry:
		plan = retryPlan(j, cleanReason(ctx, red, failed))
	case failed != "":
		plan = failedPlan(j, cleanReason(ctx, red, failed), logWithheld)
	case denied != "":
		plan = needsHumanPlan(j, rf.Status, cleanReason(ctx, red, denied))
	case hit != "":
		plan = needsHumanPlan(j, rf.Status, hit)
	case unreadable:
		plan = needsHumanPlan(j, rf.Status, "findings unreadable after redaction")
	case networkLost:
		plan = needsHumanPlan(j, rf.Status, "network list unreadable after redaction")
	case inputsLost:
		plan = needsHumanPlan(j, rf.Status, "inputs list unreadable after redaction")
	default:
		if d.Network != nil && j.Stage == StageTriage && j.Role == "engineer" && rf.Status == StatusDone {
			open, done, err := NetworkRoundOpen(ctx, d.Network, n)
			if err != nil {
				return Record{}, err
			}
			if open {
				j.Network = &NetworkState{Round: true, Done: done}
			}
		}
		if d.Network != nil && j.Stage == StageTriage && j.Role == "lead" && rf.Status == StatusDone {
			rerun, err := LeadRerun(ctx, d.Network, n)
			if err != nil {
				return Record{}, err
			}
			if len(rerun) > 0 {
				j.Network = &NetworkState{Rerun: rerun}
			}
		}
		if d.Network != nil && j.Stage == StageWorker && rf.Status == StatusNeedsNetwork {
			prior, err := NetworkRounds(ctx, d.Network, n)
			if err != nil {
				return Record{}, err
			}
			j.Network = &NetworkState{Prior: prior}
		}
		rf.Inputs = inputs
		rf.Size, rf.Risk, rf.Areas, rf.Files = assess.Size, assess.Risk, assess.Areas, assess.Globs
		plan = Build(j, rf, d.Roles)
		if plan.Outcome == OutcomeNeedsNetwork {
			plan.Network = network
		}
		if j.Stage == StageReview && (plan.Outcome == OutcomeDone || plan.Outcome == OutcomeChanges || plan.Outcome == OutcomeStale) {
			findings, _, _ = aidAdjust(j.Review, rf.Verdict, findings)
			plan.Review = reviewPlan(j, rf.Verdict, downgraded, findings)
			plan.Review.AidNote = aidNote
		}
		if logWithheld {
			plan = needsHumanPlan(j, rf.Status, "")
		} else if j.Stage == StageTriage && rf.Status == StatusBlocked && plan.Outcome == OutcomeNeedsHuman {
			blockers, note := waitDecision(ctx, j, rf, d, n)
			plan.WaitNote = note
			if len(blockers) > 0 {
				plan.Outcome = OutcomeWaiting
				plan.Blockers = blockers
				plan.Terminal = []Label{{j.Issue, labels.Waiting}}
			}
		}
		plan.Summary = summary
		if j.Stage == StageWorker && j.Worker != nil && j.Worker.Reopened {
			if res, terr := red.Text(ctx, []byte(j.Worker.Summary)); terr == nil && !res.Flagged {
				plan.Summary = string(res.Clean)
			} else {
				plan.Summary = ""
			}
		}
		if roleSeen {
			plan.RolePath = rolePath
		}
	}
	if logWithheld {
		plan.LogWithheld = true
		if plan.Reason != "" {
			plan.Reason += "; "
		}
		plan.Reason += "log withheld: " + logReason
	}
	if logRef != nil {
		plan.LogPath = logRef.Path
	}
	if plan.Outcome == OutcomeFailed || plan.Outcome == OutcomeRetry || plan.Outcome == OutcomeLimited {
		// The evidence stays for 24 h; the comment says until when and shows
		// the log tail (already redacted, re-scanned and capped).
		plan.KeepUntil = d.now().Add(failedKeep)
		if j.LogPath != "" {
			plan.Tail, plan.TailWithheld = tail, tail == ""
		}
	}
	// 5. The controller's own usage record, for every outcome. It bypasses
	// checkWrites: no role may write this path.
	uref, err := stageUsage(stage, j, n, plan, d.now())
	if err != nil {
		return Record{}, err
	}
	files = append(files, uref)
	sort.SliceStable(files, func(a, b int) bool { return files[a].Path < files[b].Path })
	plan.Files = files
	plan.ExtraLogPaths = extraPaths
	return Record{Version: recordVersion, Phase: PhasePrepared, Job: j, Plan: plan}, nil
}

func verdictWord(err error) string {
	if err != nil {
		return "could not run on"
	}
	return "flagged"
}

func ruleList(fs []redact.Finding) string {
	seen := map[string]bool{}
	var ids []string
	for _, f := range fs {
		if !seen[f.Rule] {
			seen[f.Rule] = true
			ids = append(ids, f.Rule)
		}
	}
	sort.Strings(ids)
	return strings.Join(ids, ", ")
}

// missingReason is the failure reason for a role file the agent never wrote.
// It keeps the "role file missing" prefix that tests and the reaper match.
func missingReason(rolePath string) string {
	return "role file missing: the agent finished without writing its report to " + rolePath +
		"; remove " + labels.ExecutorFailed + " to retry"
}

// readResult reads and validates the role file. A bad result is a failure
// reason, not an error; only an unexpected I/O problem is an error.
func readResult(j Job, rolePath string, log *slog.Logger) (RoleFile, string, error) {
	b, err := readRoleFile(filepath.Join(j.Worktree, filepath.FromSlash(rolePath)))
	switch {
	case errors.Is(err, ErrMissing):
		return RoleFile{}, missingReason(rolePath), nil
	case errors.Is(err, ErrMalformed):
		return RoleFile{}, "malformed role file: " + strings.TrimPrefix(err.Error(), ErrMalformed.Error()+": "), nil
	case err != nil:
		return RoleFile{}, "", fmt.Errorf("closeout job %s: %w", j.ID, err)
	}
	rf, err := Parse(b)
	if err == nil {
		err = rf.check(j)
	}
	if err != nil {
		return RoleFile{}, "malformed role file: " + strings.TrimPrefix(err.Error(), ErrMalformed.Error()+": "), nil
	}
	if rf.Attempt != j.Attempt {
		// A mismatch is worth a log line but never fails the job.
		log.Warn("closeout.attempt_mismatch", "job", j.ID, "file", rf.Attempt, "job_attempt", j.Attempt)
	}
	return rf, "", nil
}

type candidate struct {
	path   string
	data   []byte
	delete bool
	// noCommit: scanned for the summary but not committed (the role file is
	// already at base byte for byte).
	noCommit bool
}

// rewritten handles a role file with no change against base. deleted says
// the changed set holds its deletion. A file that is absent fails the job; one
// that exists is trusted (see Prepare) and returned for scanning only.
func rewritten(j Job, rolePath string, deleted bool) (*candidate, string, error) {
	full := filepath.Join(j.Worktree, filepath.FromSlash(rolePath))
	_, err := os.Lstat(full)
	switch {
	case errors.Is(err, fs.ErrNotExist) && deleted:
		return nil, "role file not written by this job", nil
	case errors.Is(err, fs.ErrNotExist):
		return nil, missingReason(rolePath), nil
	case err != nil:
		return nil, "", fmt.Errorf("closeout job %s: stat role file: %w", j.ID, err)
	}
	if !slices.Contains(j.Scrubbed, rolePath) {
		return nil, "role file not scrubbed by executor", nil
	}
	// readResult reports a symlink or other non-regular file as malformed;
	// here only a regular file can be scanned.
	b, err := readRoleFile(full)
	if err != nil {
		return nil, "", nil // readResult states the reason
	}
	return &candidate{path: rolePath, data: b, noCommit: true}, "", nil
}

// collect lists the changed files under dir and reads them.
func collect(ctx context.Context, j Job, d Deps, dir, rolePath string) ([]candidate, string, error) {
	ch, err := d.Changed(ctx, j.Worktree, j.BaseSHA, dir)
	if err != nil {
		return nil, "", fmt.Errorf("closeout job %s: list changed files: %w", j.ID, err)
	}
	var out []candidate
	logs := dir + "logs/"
	// In a conflict round the worktree holds main's changes since the base. A
	// path equal to its content at the merged main tip is not a worker write.
	tip := ""
	if j.Worker != nil && isHexSHA(j.Worker.MainTip) {
		tip = j.Worker.MainTip
	}
	skipped := 0
	defer func() {
		if skipped > 0 {
			d.log().Info("closeout.main_paths_skipped", "job", j.ID, "count", skipped)
		}
	}()
	for _, c := range ch {
		if !strings.HasPrefix(c.Path, dir) || strings.HasPrefix(c.Path, logs) || strings.Contains(c.Path, "..") {
			continue
		}
		if c.Deleted {
			// The executor removed this file before the agent ran (Job.Scrub),
			// so its absence is not a write by the job.
			if c.Path != rolePath && slices.Contains(j.Scrubbed, c.Path) {
				continue
			}
			if tip != "" && c.Path != rolePath {
				_, ok, err := d.BaseFile(ctx, j.Worktree, tip, c.Path, maxFileBytes)
				if err != nil {
					return nil, "", fmt.Errorf("closeout job %s: read %s at main tip: %w", j.ID, c.Path, err)
				}
				if !ok {
					skipped++
					continue
				}
			}
			out = append(out, candidate{path: c.Path, delete: true})
			continue
		}
		full := filepath.Join(j.Worktree, filepath.FromSlash(c.Path))
		fi, err := os.Lstat(full)
		switch {
		case err != nil:
			return nil, "", fmt.Errorf("closeout job %s: stat %s: %w", j.ID, c.Path, err)
		case !fi.Mode().IsRegular():
			return nil, "changed file " + c.Path + " is not a regular file", nil
		case fi.Size() > maxFileBytes:
			return nil, "changed file " + c.Path + " is larger than 1 MiB", nil
		}
		b, err := os.ReadFile(full)
		if err != nil {
			return nil, "", fmt.Errorf("closeout job %s: read %s: %w", j.ID, c.Path, err)
		}
		if b == nil {
			b = []byte{}
		}
		if tip != "" && c.Path != rolePath {
			m, ok, err := d.BaseFile(ctx, j.Worktree, tip, c.Path, maxFileBytes)
			if err != nil {
				return nil, "", fmt.Errorf("closeout job %s: read %s at main tip: %w", j.ID, c.Path, err)
			}
			if ok && bytes.Equal(m, b) {
				skipped++
				continue
			}
		}
		out = append(out, candidate{path: c.Path, data: b})
	}
	if len(out) > maxFiles {
		return nil, fmt.Sprintf("%d changed files, max %d", len(out), maxFiles), nil
	}
	return out, "", nil
}

// prepareLog commits a job's log as two files. The raw stream is redacted,
// scanned and capped by the redactor and staged as <base>.jsonl. The readable
// <base>.log is rendered only from those clean bytes and scanned again; it
// fails closed. If either step fails, both files are withheld: the refs are nil
// and the third result says why. The comment tail comes from the rendered log,
// or is "" when withheld.
func prepareLog(ctx context.Context, red Redactor, j Job, issue int, stage string) (logRef, jsonlRef *FileRef, tail, reason string, err error) {
	cp, jp, perr := redact.CommitPaths(issue, j.LogPath)
	if perr != nil {
		return nil, nil, "", "log name is not committable", nil
	}
	dst := filepath.Join(stage, ".redacted.log")
	res, rerr := red.Log(ctx, j.LogPath, dst)
	_ = os.Remove(dst) // the capped Clean bytes are what get committed
	switch {
	case rerr != nil:
		return nil, nil, "", "redaction could not complete", nil
	case res.Flagged:
		return nil, nil, "", "secret scan flagged it (rules: " + ruleList(res.Findings) + ")", nil
	}
	// The readable log comes from the clean bytes, never from the host log.
	loc := timefmt.Current().Loc
	if loc == nil {
		loc = time.UTC
	}
	rendered := renderLog(res.Clean, j, loc)
	tr, terr := red.Text(ctx, []byte(rendered))
	switch {
	case terr != nil:
		return nil, nil, "", "redaction of the readable log could not complete", nil
	case tr.Flagged:
		return nil, nil, "", "secret scan flagged the readable log (rules: " + ruleList(tr.Findings) + ")", nil
	}
	jref, err := stageFile(stage, jp, res.Clean)
	if err != nil {
		return nil, nil, "", "", fmt.Errorf("closeout job %s: %w", j.ID, err)
	}
	lref, err := stageFile(stage, cp, tr.Clean)
	if err != nil {
		return nil, nil, "", "", fmt.Errorf("closeout job %s: %w", j.ID, err)
	}
	_, blocks := buildBlocks(res.Clean, loc)
	return &lref, &jref, cleanTail(ctx, red, blocks), "", nil
}

// renderLog renders the clean stream-json bytes as a transcript under a header.
// A line that does not parse is kept as it is.
func renderLog(clean []byte, j Job, loc *time.Location) string {
	name, blocks := buildBlocks(clean, loc)
	var sb strings.Builder
	fmt.Fprintf(&sb, "ard agent log\nissue:   #%d\nstage:   %s/%s (attempt %d)\nagent:   %s\n", j.Issue, j.Stage, j.Role, j.Attempt, name)
	if len(j.Usage.Models) > 0 {
		fmt.Fprintf(&sb, "model:   %s\n", strings.Join(j.Usage.Models, ", "))
	}
	fmt.Fprintf(&sb, "job:     %s\n", j.ID)
	if !j.StartedAt.IsZero() {
		fmt.Fprintf(&sb, "started: %s\n", j.StartedAt.In(loc).Format("2006-01-02 15:04:05 -07:00 MST"))
	}
	sb.WriteString("\n")
	sb.WriteString(transcript.Render(blocks))
	return sb.String()
}

// buildBlocks parses the clean stream-json bytes into transcript blocks and
// names the agent that wrote them.
func buildBlocks(clean []byte, loc *time.Location) (string, []transcript.Block) {
	var raw []string
	for _, l := range strings.Split(strings.ReplaceAll(string(clean), "\r\n", "\n"), "\n") {
		if strings.TrimSpace(l) != "" {
			raw = append(raw, l)
		}
	}
	name := "claude"
	var d agent.Displayer = claude.New(claude.Options{})
	if len(raw) > 0 && strings.HasPrefix(strings.TrimSpace(raw[0]), `{"role"`) {
		name, d = "kimi", kimi.New(kimi.Options{})
	}
	entries := make([]transcript.Entry, 0, len(raw))
	for i, l := range raw {
		entries = append(entries, transcript.Entry{Seq: uint64(i + 1), Raw: l, Lines: d.Display([]byte(l))})
	}
	if loc == nil {
		loc = time.UTC
	}
	return name, transcript.Build(entries, transcript.Options{Loc: loc})
}

const (
	tailLines    = 30
	tailMaxBytes = 8 << 10
)

// cleanTail builds the comment tail from the last whole blocks and scans the
// excerpt again. It fails closed: an error or a hit gives no tail.
func cleanTail(ctx context.Context, red Redactor, blocks []transcript.Block) string {
	t := tailText(blocks)
	if t == "" {
		return ""
	}
	res, err := red.Text(ctx, []byte(t))
	if err != nil || res.Flagged {
		return ""
	}
	return string(res.Clean)
}

// tailText renders the last whole blocks, about tailLines lines in all. A
// result or detail stays with the tool call above it. Only a single group
// longer than the limit is cut, to its last lines. The text is at most
// tailMaxBytes; whole groups are dropped first.
func tailText(blocks []transcript.Block) string {
	var groups [][]transcript.Block
	for _, b := range blocks {
		n := len(groups)
		if n > 0 && (b.Nested || b.Kind == transcript.KindDetail) {
			groups[n-1] = append(groups[n-1], b)
			continue
		}
		groups = append(groups, []transcript.Block{b})
	}
	var parts []string
	lines := 0
	for i := len(groups) - 1; i >= 0; i-- {
		t := transcript.Render(groups[i])
		n := strings.Count(t, "\n")
		if len(parts) == 0 && n > tailLines {
			ls := strings.Split(strings.TrimRight(t, "\n"), "\n")
			t = "…\n" + strings.Join(ls[len(ls)-tailLines:], "\n") + "\n"
			parts = append(parts, t)
			break
		}
		if lines+n > tailLines {
			break
		}
		lines += n
		parts = append(parts, t)
	}
	for i, j := 0, len(parts)-1; i < j; i, j = i+1, j-1 {
		parts[i], parts[j] = parts[j], parts[i]
	}
	for len(parts) > 1 && len(strings.Join(parts, "")) > tailMaxBytes {
		parts = parts[1:]
	}
	t := strings.ToValidUTF8(strings.Join(parts, ""), "?")
	if len(t) > tailMaxBytes {
		t = strings.ToValidUTF8(t[len(t)-tailMaxBytes:], "")
	}
	return strings.Trim(t, "\n")
}

// stageFile writes cleaned bytes under stage at the repo-relative path.
func stageFile(stage, rel string, data []byte) (FileRef, error) {
	p := filepath.Join(stage, "files", filepath.FromSlash(rel))
	if err := os.MkdirAll(filepath.Dir(p), 0o700); err != nil {
		return FileRef{}, fmt.Errorf("stage %s: %w", rel, err)
	}
	if err := os.WriteFile(p, data, 0o600); err != nil {
		return FileRef{}, fmt.Errorf("stage %s: %w", rel, err)
	}
	return FileRef{Path: rel, Staged: p}, nil
}

// cleanReason redacts a reason that may quote the agent's text.
func cleanReason(ctx context.Context, red Redactor, s string) string {
	res, err := red.Text(ctx, []byte(s))
	if err != nil || res.Flagged {
		return "result withheld by the secret scan"
	}
	return string(res.Clean)
}

// isHexSHA reports whether s is a 40-character lowercase hex object id.
func isHexSHA(s string) bool {
	if len(s) != 40 {
		return false
	}
	for _, r := range s {
		if (r < '0' || r > '9') && (r < 'a' || r > 'f') {
			return false
		}
	}
	return true
}
