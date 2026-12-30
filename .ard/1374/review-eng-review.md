---
role: eng-review
status: done
attempt: 1
verdict: approve
findings:
  - file: "internal/roles/reviewers/eng-review/prompt.txt"
    line: 118
    severity: low
    message: |
      Step 1 now reads "...and .ard/N/issue.md and\n   when they exist": the removal of "the worker's report" left a broken sentence.
      Reword to "...and .ard/N/issue.md, when they exist."
---
The change matches the issue. The worker report and logs are scrubbed in every round, and the App's own worker and triage comments are filtered out. Later rounds get only the `## Review findings` notes, marked untrusted, and the framing question is added. The proposal doc is updated and the new code is tested. Approved, with one cosmetic prompt nit.

## Checks
- Lint: the repository has no lint target I ran. I used `gofmt -l internal` and `go vet` on the changed packages. gofmt flagged nothing on changed files; its one complaint was a pre-existing testdata fixture, `internal/roles/testdata/docs/skips/src/_x.go`, which the change does not touch. `go vet` printed no findings.
- Tests: `go build ./...` succeeded. `go test` passed for reviewer, closeout, executor/..., agentjob, jobpod and jobpre.
- Diff coverage: not measured with a profile. The new functions (`CommentsExcluding`, `IsStageComment`, `scrubDirs`, `checkScrubDir`, `findingNotes` and the loop wiring) each have direct tests, including the symlink, oversize and read-error paths.
- I checked that close-out ignores the deleted logs files (the `logs/` prefix is skipped) and that scrubbed worker reports are not counted as writes by the job.
