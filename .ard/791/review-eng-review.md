---
role: eng-review
status: done
attempt: 1
verdict: approve
findings:
  - file: "internal/snapshot/open.go"
    line: 159
    severity: low
    message: |
      The issue asks for the PR title as the title fallback, but PRHold has no PR title. A hold whose issue is not cached shows `held by merger` (or the empty cached title). Nothing blocks on this; the docs describe the actual behaviour. Consider a follow-up if the PR title is available to the merger loop.
  - file: "internal/ui/stages_test.go"
    line: 780
    severity: low
    message: |
      TestStagesMergeCardKeys covers `o` (opens the PR) but not `enter` opening the issue detail on a Merge card. `enter` uses the unchanged issue path, so the risk is small. A one-line assertion would pin the "Done when" item.
---
The change follows the plan. PR holds now carry the linked issue and title, and Merge · CI cards use the standard row with a PR cell. `o` opens the PR and the other keys act on the issue. Tests and goldens are updated and pass.

## Checks
- Lint: `make lint` failed on `internal/roles/testdata/docs/skips/src/_x.go` (a parse error in a testdata file the change does not touch). It reported nothing on the changed files.
- Tests: `go test ./internal/ui ./internal/snapshot -cover` passes, with 94.3% and 93.4% coverage. The new snapshot test, the width-band test and the key test run the added code.
- Docs: `docs/proposal.md` was updated for view 2.
- The change also shows `PR#n` on running and pending cards that have both an issue and a PR. The issue marks this optional, and the docs and goldens cover it.
