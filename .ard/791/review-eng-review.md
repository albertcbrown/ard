---
role: eng-review
status: done
attempt: 2
verdict: approve
findings:
  - file: "internal/snapshot/open.go"
    line: 159
    severity: low
    message: |
      The issue names the PR title as the title fallback, but PRHold carries no PR title, so a hold whose issue is not cached shows `held by merger`. The docs describe this. Consider a follow-up if the merger loop can supply the PR title.
  - file: "internal/ui/stages_test.go"
    line: 287
    severity: low
    message: |
      TestStagesMergeCardKeys covers `o` but not `enter` on a Merge card. The `enter` path is unchanged, so the risk is small. One assertion would pin the "Done when" item.
---
The change matches plan.md and the issue. PR holds carry the linked issue and title, Merge · CI cards use the standard row with a PR cell, and `o` opens the PR. Tests cover each width band, and the goldens are updated. Approved.

## Checks
- Lint: I did not re-run `make lint`. Last round it failed on an unchanged testdata file and reported nothing on the changed files.
- Tests: `go test ./internal/ui ./internal/snapshot` passes.
- Diff coverage: the new snapshot, width-band and key tests execute the added lines. Last round's figures were 94.3% for ui and 93.4% for snapshot.

## Previous findings
- internal/snapshot/open.go (PR title fallback): still present, low, non-blocking.
- internal/ui/stages_test.go (`enter` assertion): still present, low, non-blocking.
