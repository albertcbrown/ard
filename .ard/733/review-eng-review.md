---
role: eng-review
status: done
attempt: 1
verdict: approve
findings:
  - file: "internal/servecmd/scannerinfo.go"
    line: 100
    severity: medium
    blocking: false
    message: |
      Jobs older than the oldest listed run can show up as bogus job-only rows.
      Runs and jobs are each capped at 100 newest. When many runs have no job (dropped, built-in), the 100 runs reach further back than the 100 jobs, so the reverse also happens: jobs that fall past the run cap have a run row that was not fetched, are not in `linked`, and appear as extra rows with the job status as outcome. Fix by dropping job-only rows that start before the oldest fetched run when `len(runs) == scannerRunLimit`.
  - file: "internal/servecmd/scannerinfo.go"
    line: 168
    severity: low
    blocking: false
    message: |
      The running-log branch discards `ok` (`_ = ok`) and shows an empty log if the tail does not exist yet. That is fine, but a comment-only explanation hides the case where the tail was removed because the job just ended while the status is still "running". The next refresh switches to the redacted view, so no raw content stays on screen. Optional: show a "waiting for tail" note.
  - file: "internal/scanner/logredact.go"
    line: 81
    severity: low
    blocking: false
    message: |
      A failed `.redacted` marker write is only logged. That fails closed (the UI shows "withheld"), which is correct, but there is no test for this path.
---
The change follows plan.md and the owner's comments. The tail is controller-written, local-only (0600) and removed when the job ends. Finished logs are shown only with a `.redacted` marker and no `.unredacted` marker. No blocking findings; one medium edge case on the runs/jobs merge.

## Checks
- Lint: `make lint` (go vet + gofmt). The only output is a parse error in `internal/roles/testdata/docs/skips/src/_x.go`, a fixture the change does not touch. gofmt reported nothing.
- Tests: `go test ./internal/scanner ./internal/servecmd ./internal/ui ./internal/state/...` all pass.
- Coverage: scanner 91.4%, ui 92.5%. I did not run a per-line diff coverage analysis. The new tail, marker, `Runs` and RunLog paths have tests in the diff.
- Not checked: no fetched files in the change; `docs/proposal.md` was edited to record the exception, as the owner asked.
