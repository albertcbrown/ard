---
role: eng-review
status: done
attempt: 1
verdict: approve
findings:
  - file: "internal/initcmd/upgrade.go"
    line: 462
    severity: medium
    blocking: false
    message: |
      `prepareUpgrade` still skips the shared permission check that `ard init --pr` runs (previous finding, unchanged). A missing token scope shows up late, as a push or PR error.
      Run the same check, or say in the docs that the UI path does not.
  - file: "internal/initcmd/upgrade.go"
    line: 527
    severity: low
    blocking: false
    message: |
      The "branch pushed but CreatePR failed" error path has no test (previous finding, still present). Pin the error text with a fake CreatePR that fails.
  - file: "internal/servecmd/starterdrift.go"
    line: 904
    severity: low
    blocking: false
    message: |
      `proposed` clears only when drift reaches 0 (previous finding, still present). If the PR is closed unmerged, the notice keeps reading "update proposed" until restart, and it hides the update key hint. Consider clearing it when the PR is no longer open.
  - file: "internal/ui/help.go"
    line: 209
    severity: low
    blocking: false
    message: |
      The new help row pushes the last line, "(w and R work in view 2 only)", off the 80x24 dashboard help (see dashboard-help-80x24.golden). The golden file now silently hides a help line at that size. Shorten the new row, or accept the loss on purpose.
---
This is a re-review. The duplicated `docs/proposal.md` paragraph is gone, and the once-per-drift-set comment now has a direct test (`TestClaimCommentOncePerSHA`). The change matches plan.md and issue #1265; the remaining findings are non-blocking, so I approve.

## Checks
- Lint: not run separately.
- Tests: `go test ./internal/initcmd ./internal/servecmd ./internal/ui ./internal/keymap` passed.
- Diff coverage: not measured. I read the new tests against the plan: preview, propose, edited files untouched, existing branch, dry-run, remap and the dialog flow are all covered.

## Previous findings
- docs/proposal.md (duplicated paragraph): resolved
- internal/servecmd/starterupdate_test.go (once-per-drift-set comment test): resolved
- internal/initcmd/upgrade.go (permission pre-check): still present
- internal/initcmd/upgrade.go (CreatePR failure test): still present
- internal/servecmd/starterdrift.go (proposed not cleared when the PR closes): still present
