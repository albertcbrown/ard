# Plan for #1374

## Implementation

### Steps

1. `internal/executor/executor.go` (`Job`): add `ScrubDirs []string`, next to `Scrub`: repo-relative directories `Prepare` removes whole after checkout. Each must be exactly `.ard/<Issue>/logs`. Reason: `Scrub` handles single files only (`scrub` in `internal/executor/workspace/populate.go` never removes a directory, and `checkScrubPath` in `internal/executor/validate.go` rejects `logs`).
2. `internal/executor/validate.go`: validate `ScrubDirs` with a new `checkScrubDir(issue, p)` (issue >= 1, `path.Clean(p) == p`, equals `.ard/<issue>/logs`, not also an input). Also allow `worker-<name>.md` through the existing `Scrub` rules (it is already a file directly under `.ard/<issue>/`; no change expected, confirm).
3. `internal/executor/workspace/populate.go`: add `ScrubDirs` to `PopulateSpec`; new `scrubDirs(wt, paths)` using `os.Root` (Lstat; refuse a symlinked parent; a symlink at the path is removed as a link; a missing path is fine; `RemoveAll` is not on `os.Root` in older Go, so check go.mod's Go version and use `r.RemoveAll` if present, else walk and `r.Remove`). Call it in `Populate` after `scrub`. Pass `j.ScrubDirs` from `internal/executor/workspace/prepare.go:87`. Record nothing in `Handle.Scrubbed` (close-out only checks the role file path there, `internal/closeout/prepare.go:421`).
4. Kubernetes path: `internal/jobpod/manifest.go` (`Manifest.Scrub` at line 41, written near line 95) gets `ScrubDirs`; `internal/jobpre/pre.go:189` passes it to `workspace.Populate`; the kube executor (`internal/executor/kube/kube.go`) copies `Job.ScrubDirs` into the manifest. Reason: both executors must hide the same files.
5. `internal/agentjob/snapshot.go`: new `CommentsExcluding(cs []github.Comment, drop func(github.Comment) bool) []byte`; make `Comments(cs)` call it with a nil filter so other callers are unchanged. Filtering happens before the size cap and the "[N earlier comments omitted]" count.
6. `internal/closeout/comment.go`: new exported `IsStageComment(body string, stages ...string) bool`: true when the body starts with `markerPrefix` and its next line is `**ard · <stage>:<role> · ...**` for one of the stages. Reuse the header format written at line 151 (`**ard · %s:%s · %s**`); a unit test must tie the parser to that writer.
7. `internal/reviewer/run.go` (`run`, around lines 85-110):
   - Build `comments.md` with `agentjob.CommentsExcluding`, dropping a comment only when `c.Author == c.pr.Author` (the App that opened the PR) and `closeout.IsStageComment(body, "worker", "triage")` holds. A human who types the marker keeps their comment visible.
   - Add to the job: `Scrub` gains `.ard/<n>/worker-<name>.md` for every worker role in `cfg.Roles` (`config.KindWorker`; check the exact constant name) and `ScrubDirs: []string{".ard/<n>/logs"}`. Keep the existing review role file entry. The worker report is therefore not mounted in any round.
   - Later rounds (when `previous-review.md` was added): read the worker report at the pinned head with `d.Git.FileAt(.., ".ard/<n>/worker-<role>.md", closeout.MaxRoleFileBytes)`, where the role comes from the head branch (`parseWorkerBranch` in `internal/reviewer/branch.go`). New helper `findingNotes(report string) string` returns only the `## Review findings` section (the engineer worker prompt, `internal/roles/workers/engineer/prompt.txt` ~line 236, requires it in review rounds), capped at 16 KiB with `strings.ToValidUTF8`. Write it as `.ard-input/<n>/worker-notes.md` with `agentjob.UntrustedHeader` and a line saying these are the author's claims to be verified in the code; add the path to `untrusted`. No such section means no file.
8. `internal/roles/reviewers/eng-review/prompt.txt` (starter only): update the input list (the worker report and `logs/` are not provided; first-round comments exclude ard's own worker and triage summaries; `worker-notes.md` appears in later rounds, untrusted, per-finding notes only); drop "the worker's report" and "logs/" from the `.ard/N/` list and from Step 1 and the "worker's report says what it changed" sentence (use `worker-notes.md`); add to step 4 the framing question: "What would someone relying on this change implement or test wrongly?" Keep the repo's own `.ard/reviewers/eng-review/prompt.txt` untouched (agents may not edit it). Check whether a test pins the prompt text (`grep -rn "eng-review" internal --include=*_test.go`) and update it.
9. `internal/reviewer/doc.go` (Inputs section): describe the new inputs. `docs/proposal.md`, "Reviewer loop" and "The starter reviewer (`reviewers/eng-review`, #36)": same update (worker report and logs not mounted, filtered comments, `worker-notes.md` on later rounds, the framing question). Check `docs/site/` for pages that list reviewer inputs (`grep -rn "previous-review" docs`).

### Network inputs

None.

### Test plan

Run `make lint test`.
- `internal/executor/validate_test.go`: `ScrubDirs` accepts `.ard/7/logs` with Issue 7; rejects another issue's logs, `.ard/7/logs/x`, `../`, an absolute path, Issue 0.
- `internal/executor/workspace/populate_test.go`: `scrubDirs` removes a populated `logs/` tree; a missing dir is fine; a symlinked `logs` is removed as a link and its target is untouched; a symlinked parent fails.
- `internal/jobpod` and `internal/jobpre` tests: `ScrubDirs` round-trips through the manifest and is applied.
- `internal/agentjob/snapshot_test.go`: `CommentsExcluding` drops matching comments before the cap; nil filter equals `Comments`.
- `internal/closeout/comment_test.go`: `IsStageComment` on a comment built by the real renderer for worker, triage and review stages; no marker; marker with an unknown header; marker not at the start.
- `internal/reviewer/run_test.go` (use `harness_test.go`): first round: the job's inputs have no worker report, `Scrub` lists the worker report and `ScrubDirs` the logs, `comments.md` lacks the App's worker and triage comments but keeps a human comment that forges the marker and the App's review comment, and there is no `worker-notes.md`. Later round: `worker-notes.md` holds only the `## Review findings` bullets, starts with the untrusted header, and is in the untrusted list; a report with no such section gives no file; an oversized section is capped.
- `findingNotes` table test: section at the end, section before `## Open issues`, a heading inside a code fence, empty input.
- Failure case: a `FileAt` error is logged and the review still runs without the notes.

### Risk

Medium. It changes the executor `Job` interface and the manifest shared by the local and Kubernetes executors, and a mistake could remove the wrong files from a worktree (hence the exact-path validation and symlink tests). It is security-relevant (untrusted-input handling) but narrows what the agent sees. No migrations or concurrency. `.github/` is not touched. `.ard/` is not touched, so merge.protected_paths is not an issue.

### Size

L (roughly 500-800 changed lines with tests). Files: `internal/executor/executor.go`, `internal/executor/validate.go`, `internal/executor/workspace/populate.go`, `internal/executor/workspace/prepare.go`, `internal/executor/kube/kube.go`, `internal/jobpod/manifest.go`, `internal/jobpre/pre.go`, `internal/agentjob/snapshot.go`, `internal/closeout/comment.go`, `internal/reviewer/run.go`, `internal/reviewer/doc.go`, `internal/roles/reviewers/eng-review/prompt.txt`, `docs/proposal.md`, plus the tests named above.
