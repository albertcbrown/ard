---
role: eng-review
status: done
attempt: 1
verdict: approve
findings:
  - file: "internal/merger/loop.go"
    line: 7
    severity: low
    message: |
      The mirror import still sits among the standard-library imports instead of the module group.
      The same placement is in internal/reviewer/loop.go:8, internal/reviewfix/loop.go:7 and several test files (the mirrortest import). gofmt accepts it. Move these into the github.com/albertcbrown/ard group.
---
The change moves candidate selection to the mirror in the loops the plan lists. Claims keep their live re-reads, and the new tests cover the mirror path. The only open item is the low import-placement finding from the previous round, which does not block. Approved.

## Checks
- Lint: not re-run. The previous round found only a pre-existing `go vet` error in a testdata fixture, which this change does not touch.
- Tests: `go build ./...` succeeds. `go test` passes for mirror, triage, worker, reviewer, reviewfix and merger.
- Diff coverage: no profile was run. I judged coverage by reading the tests. They exercise the Candidates filter and sort, the unloaded mirror, a search-free loop with no SearchIssues call, and the stale-claim abort.

## Previous findings
- internal/merger/loop.go (mirror import in the std group): still present. It is low and non-blocking.
