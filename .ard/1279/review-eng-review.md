---
role: eng-review
status: done
attempt: 1
verdict: changes
findings:
  - file: "internal/mirror/poller_test.go"
    line: 216
    severity: high
    blocking: true
    message: |
      The end-to-end test with the GitHub fake is missing, although plan.md's test plan and the issue's "Done when" both require it.
      The issue asks for a test that removes an edge without bumping `updated_at` and shows the gate moving past `waiting`. The worker's report admits it was skipped. Add it in `internal/servecmd` (or in `internal/mirror`, if the architecture test allows the fake) using `fake.RemoveBlockedBy`, a Poll after 5m, and the gate's verdict.
  - file: "internal/mirror/poller.go"
    line: 85
    severity: medium
    blocking: false
    message: |
      Plan step 2 said to check that `internal/servecmd/dispatch.go` wakes the loops when a waiting issue's blocker set changes. The worker did not check, so an unblock found by the timer may only be acted on at the next triage tick. Verify it, and add a test or note if a wake is missing.
---
Changes are requested. The 5-minute refresh in the mirror poller is correct and matches the plan, but the required GitHub-fake end-to-end test, a case in both the plan and the issue, was not written.

## Checks
- Lint: no repo lint run in full; `go vet ./internal/mirror` is clean.
- Tests: `go test -race -cover ./internal/mirror` passes at 94.7%. The added lines in `refreshWaiting` and `Poll` are all executed.
- docs/proposal.md: the mirror sentence was updated. No other copy of "at each resync" exists in docs/.
