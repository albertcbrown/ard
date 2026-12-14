---
role: eng-review
status: done
attempt: 1
verdict: approve
findings:
  - file: "internal/mirror/events.go"
    line: 103
    severity: medium
    blocking: false
    message: |
      A PR whose new head is already green on its first check read emits no checks-green event.
      The checks branch needs old.Checks.Head == cur.Checks.Head or old state "". After a push, the old head's state is non-empty and its head differs, so pending→green on the new head is caught but a first read that is already green (or red→green) is not. The head-change event fires at ApplyPRs, before the checks exist, so the dispatcher ignores it. The merger then waits for its own interval. Treat a Checks.Head change to "green" as a transition, and add a test.
  - file: "internal/servecmd/mirror.go"
    line: 67
    severity: medium
    blocking: false
    message: |
      newPRChecker (required-check TTL cache, App id cache, error paths) and wantPRDetail have no tests.
      They decide which PRs get checks and how checks are judged, so a mistake here silently starves the merger wake. Add table tests: worker branch, review label and other PRs for wantPRDetail, and for the checker a required-check read failure, a TTL expiry and a status/run error.
  - file: "internal/prwatch/loop.go"
    line: 735
    severity: low
    blocking: false
    message: |
      The closed-window branch (settled-row skip, GetPR failure) is only partly covered. TestTickClosedPRFromMirrorWindow covers the main path. Add a case for a row with ClosedNotified or MergeRecorded set, which must make no GetPR call.
---
The change implements the PR poller, the KindPR events, the checks-green merger wake, and prwatch reading from the mirror with no state=all listing. The docs are updated. It matches the issue's done-when list. Two non-blocking gaps remain: a missed wake when a new head is green on its first read, and no tests for the check judge.

## Checks
- Lint: `make lint` printed only a parse error in `internal/roles/testdata/docs/skips/src/_x.go`, an existing fixture the change did not touch. Nothing was reported on the changed files.
- Tests with coverage: `go test ./internal/mirror ./internal/prwatch ./internal/servecmd -cover` passed. Coverage was mirror 92.1%, prwatch 85.1%, servecmd 81.7%. `newPRChecker` and `wantPRDetail` have no tests (see findings).
