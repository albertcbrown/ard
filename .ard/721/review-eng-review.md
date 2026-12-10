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
      Controller and reviewer logs use the key "issue", so this works today, but masterdetail.go:394 also matches `issue_number=`. Consider accepting both for consistency.
---
The change follows plan.md: focus order comes from one shared helper, enter targets and the esc stack work, the `expand` field is gone, and tests and goldens cover the new behaviour. Approved.

## Checks
- Lint: `make lint` printed only an error from `internal/roles/testdata/docs/skips/src/_x.go`, a test fixture the change does not touch. I found no lint problem on changed files.
- Tests: `go test ./internal/ui -cover` passes, with 93.3% statement coverage for the package.
- Diff coverage: I did not compute a per-line profile. The new tests cover order, wrap, skipping, enter targets and esc restore.
