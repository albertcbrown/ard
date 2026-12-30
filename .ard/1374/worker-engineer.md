---
role: engineer
status: done
attempt: 1
---
Reviewers now judge the diff, not the author's account of it. The worker report and `.ard/<n>/logs/` are removed from the reviewer's worktree in every round, ard's own worker and triage summary comments are dropped from `comments.md`, and later rounds get only the author's per-finding notes.

## Changes
- Executor: new `Job.ScrubDirs` (exactly `.ard/<Issue>/logs`), validated by `checkScrubDir`, applied by `scrubDirs` in workspace `Populate` (symlink at path removed as a link, symlinked parent refused). Passed through the Kubernetes manifest and `jobpre`.
- `agentjob.CommentsExcluding` (filter runs before the size cap); `Comments` calls it with nil.
- `closeout.IsStageComment`: reads the marker plus the `**ard · stage:role · ...**` header.
- Reviewer: drops only the App's own worker and triage comments, scrubs `worker-<name>.md` for every worker role and the logs dir. Later rounds write `worker-notes.md` (untrusted header, `## Review findings` section only, 16 KiB cap) via the new `findingNotes`.
- Close-out `collect`: a file the executor scrubbed (in `Scrubbed`) is no longer read as a job deletion. Without this, every review failed as needs-human because the scrubbed worker report showed as a deleted file (found by the servecmd end-to-end tests).
- Starter `eng-review` prompt: new inputs, no worker report or logs, framing question in step 4. The repo's own `.ard/reviewers/eng-review/prompt.txt` is untouched.
- `internal/reviewer/doc.go`, `docs/proposal.md`: inputs described.

## Testing
`make lint` clean. `go test ./internal/...` passes. Added tests for `ScrubDirs` validation, `scrubDirs`, manifest and `jobpre`, `CommentsExcluding`, `IsStageComment` (built from the real renderer), `findingNotes`, first-round and later-round reviewer inputs, a `FileAt` error, and the close-out scrub case. The prompt-size test failed at first (over 16 KiB), so the prompt was trimmed.

## Open issues
- The Kubernetes executor never sets `Handle.Scrubbed`, so the new close-out skip does nothing there. The existing role-file check has the same gap. I did not change it.
- The measurement item (changes-rate and reverts, 2 weeks before and after) is not code and was not done.
- The reviewer's `.ard/reviewers/eng-review/prompt.txt` copy in this repo must be updated by a human.
