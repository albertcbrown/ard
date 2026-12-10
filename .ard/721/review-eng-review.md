---
role: eng-review
status: done
attempt: 1
verdict: approve
findings:
  - file: "internal/ui/dashfocus.go"
    line: 130
    severity: low
    message: |
      eventIssue parses only `issue=N`, while plan.md step 4 names `issue=N` / `issue_number=N`.
      Controller and reviewer logs use the key "issue", so this works today, but masterdetail.go also matches `issue_number=`. Consider accepting both for consistency.
---
The change still follows plan.md: focus order comes from one shared helper, enter targets and the esc stack work, and tests and goldens cover the new behaviour. Nothing blocking, so approved. The only open item is a low finding from the previous round.

## Checks
- Lint: `make lint` printed only an error from `internal/roles/testdata/docs/skips/src/_x.go`, a test fixture the change does not touch. I found no lint problem on changed files.
- Tests: `go test ./internal/ui -cover` passes, with 93.3% statement coverage for the package.
- Diff coverage: I did not compute a per-line profile. The new tests cover order, wrap, skipping, enter targets and esc restore.

## Previous findings
- internal/ui/dashfocus.go (eventIssue accepts only `issue=`): still present, low and non-blocking.
