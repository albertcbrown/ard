---
role: engineer
status: done
attempt: 1
---
Adds tests for the three functions the missing-tests scanner reported in internal/closeout: NewCommitter, NetworkRound and ReviewChanged. Test-only change; no production code touched.

## Changes
- internal/closeout/commit_test.go (new): TestNewCommitter checks that a nil main committer and a nil branch committer both return ErrInvalid with the expected message.
- internal/closeout/network_test.go: TestNetworkRound, a table test over every branch of NetworkRound (off, branch, PR, pushed, second round, no triage engineer, bounce, worker not pushed).
- internal/closeout/review_test.go: TestReviewChanged with a record helper and a failing store type. It covers changes, no records, other role or PR skipped, not closed, outcome done, nil review plan, newest record decides, bad JSON, wrong version and a store error.

## Testing
- `go test ./internal/closeout/` passes.
- `make lint` stops at the gofmt step on internal/roles/testdata/docs/skips/src/_x.go, a file this change does not touch. `go vet` ran first. I did not run the full `make test`.

## Open issues
- `make lint` fails on the testdata file above, which is outside this change. I did not check whether it also fails on the default branch.
- I did not run the coverage command from the plan, so I have not confirmed the scanner's statement counts.
