---
role: eng-review
status: done
attempt: 1
verdict: changes
findings:
  - file: "internal/executor/local/proc_unix.go"
    line: 81
    severity: high
    blocking: true
    message: |
      The local executor's `Restart` has no test, and no test shows the reviewer, triage or worker loops call `Nudge`.
      `Restart` is the core of the feature. It deletes the job's track, rewrites the handle and has a rollback path on a failed Start. plan.md's test plan names loop tests ("the loop calls the nudge once before close-out"). Only `Nudge` is tested, with a fake executor, and the worker report admits both gaps. Add a local-executor test: restart an exited job, check that the logs are appended, the new deadline is the time left, a timed-out job gets `ErrNoRestart`, and a failed Start restores the track. Add one loop test per stage with a fake executor.
  - file: "internal/worker/run.go"
    line: 455
    severity: medium
    message: |
      The worker nudges after every successful agent step, not only the final one. plan.md says the final agent step only.
      An earlier step (for example before the test or fix loop) can exit 0 without the role file. It would then be told to write its report immediately, which costs turns and budget and may produce a premature report. Restrict the nudge to the final step, or confirm that the worker always writes its file in every agent step. Add a test for whichever you choose.
  - file: "internal/agentjob/nudge.go"
    line: 142
    severity: medium
    message: |
      If parsing the nudge's output fails, `res2` is the zero Result. `mergeResults` then takes its outcome fields (OK=false and so on) even when the role file was written.
      Close-out may then treat a successful nudge as a failed run. Treat a parse error like a failed nudge: keep the original `res` when the file now exists. Add a test for it.
  - file: "internal/agent/claude/adapter.go"
    line: 90
    severity: medium
    message: |
      Agent jobs now keep their session transcript on disk (`KeepSession` is always true in `AgentCommand`). The worker report says it did not check that close-out allow paths and redaction cover those files, and plan.md's Risk section asks for exactly that check.
      Verify that the session files are outside the worktree, or excluded from commits and the evidence bundle, and that they are removed with the job. Add a test or a documented guarantee.
  - file: "internal/closeout/prepare.go"
    line: 8
    severity: low
    message: |
      The `labels` import is placed inside the standard-library import group. gofmt accepts it, but the repository's other files keep third-party imports in a separate group. Move it.
---
The nudge logic follows plan.md and its unit tests pass, but the feature's core pieces are untested: the local `Restart` and the three loop call sites. The worker also nudges after every agent step, against the plan. That means changes are needed.

## Checks
- Lint: `make lint` (go vet, then the narrowed gofmt check) prints nothing. I did not review the Makefile change as a lint target beyond that: it excludes `testdata` from gofmt, which fits the issue.
- Tests: `go test ./internal/agentjob ./internal/closeout ./internal/agent/... ./internal/executor/...` all pass.
- Diff coverage: no coverage profile was run. By reading, `Restart` (`proc_unix.go:81`) and the `Nudge` call sites in the reviewer, triage and worker loops have no test executing them.
- Fetched files: none.
