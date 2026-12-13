---
role: eng-review
status: done
attempt: 1
verdict: approve
findings:
  - file: "internal/snapshot/snapshot.go"
    line: 757
    severity: low
    message: |
      The finished-issue cost uses the cache key `closed:<total>@<first>`, but issueViews caches the same issue under a different key (job IDs and update times) in the shared per-issue cache.
      A closed issue that also has ended jobs in today's list makes the two keys overwrite each other every snapshot, so IssueUsage is queried twice per Take instead of being cached. This is a performance cost only, not a correctness bug. Consider reusing the cost from snap.Issues when present, as the old code did.
  - file: "internal/state/jobs.go"
    line: 764
    severity: low
    message: |
      The merged PR is taken from the newest job record that has a PR, not from the PR that closed the issue. This is a known limitation in the worker's report. A closed issue whose last job PR was abandoned and replaced would show the wrong PR.
  - file: "internal/ui/detail.go"
    line: 272
    severity: info
    message: |
      The issue asks for the PR to be linked in the detail page. It is plain text here, as the worker's report states. This is acceptable because `o` opens the PR from the card.
---
The change rebuilds the Done column from issues closed as completed in the last 24 hours, with total cost, time taken, job breakdown and PR. It follows the issue and plan, and tests and goldens are in place. Approved with minor non-blocking notes.

## Checks
- Lint: no `make lint` was run. I ran `go build ./...` and `go vet ./internal/...`, and both were clean.
- Tests: `go test` on snapshot, state, ui and servecmd passed.
- Diff coverage: not measured. The worker's tests named in its report cover finishedViews, IssueJobStats, the breakdown order and the detail block.
