---
role: engineer
status: done
attempt: 1
---
Adds a command-center view that explains why ard is idle and why each issue or PR is blocked, as plan.md describes. Claiming loops report their last tick (candidates, claims, skip reasons) through an optional interface, and the snapshot derives the idle reason, blocking reasons and the "needs you" list from that and from existing state, with no new GitHub calls.

## Changes
- internal/controller: optional `OutcomeReporter`, `OutcomeRecorder` and `Controller.Outcomes()`.
- internal/{worker,triage,reviewer,merger}: each loop records candidates, claims and skips and implements `Outcome()`.
- internal/snapshot: bounded open-issues cache, blocking-reason derivation, idle-reason derivation, and the new Snapshot fields. `NeedsYou` is now sorted by code and issue and deduplicated by code and issue.
- internal/servecmd, internal/ui: wiring, titles drawn through `Clean`, glossary in the help text.

## Testing
Ran `go test` on internal/worker, triage, reviewer, merger and snapshot (pass) and gofmt and go vet on the changed packages. I did not rerun `make lint` or the full `-race` suite in this round.

## Review findings
- internal/{worker,merger,reviewer,triage}/outcome_test.go: fixed. Each file now runs a Tick against the harness fakes and asserts Candidates, Claims and Skips: a claim for triage and reviewer; a claim plus one awaiting-approval skip for worker; a merge and a `checks_pending` skip for merger. There is also a before-first-tick check for each.
- internal/snapshot/open.go: fixed. `sortNeeds` orders NeedsYou by code and issue and drops repeats, with a unit test in open_test.go.

## Open issues
- Skip scenarios for triage (held, not admitted) and reviewer are not covered; only claims are.
- The earlier lint timeout and the parse error in internal/roles/testdata are not from this change.
