---
role: engineer
status: done
attempt: 1
---
Rewrites eight negated boolean conditions in internal/closeout using De Morgan's law, clearing the staticcheck QF1001 findings with no change in behaviour.

## Changes
- internal/closeout/plan_test.go: three `!(len(a) == 0 && len(b) == 0)` checks became `(len(a) != 0 || len(b) != 0)`.
- internal/closeout/rolefile.go: the stage/role checks, the verify check and the hex-digit check were rewritten in the equivalent non-negated form.

## Testing
`go test ./internal/closeout/` passes. `golangci-lint run ./internal/closeout/...` no longer reports QF1001. gofmt reports no changes. No new tests: the rewrites are boolean equivalences covered by existing tests.

## Open issues
- Lint still reports three unrelated ST1018 findings (U+200B literals in comment_test.go and review_test.go), which this issue does not cover.
- `make lint` as a whole stops on a parse error in internal/roles/testdata/docs/skips/src/_x.go, a fixture this change does not touch.
