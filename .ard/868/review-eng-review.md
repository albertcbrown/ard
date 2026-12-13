---
role: eng-review
status: done
attempt: 1
verdict: changes
findings:
  - file: "internal/ui/keys_remap_test.go"
    line: 165
    severity: high
    blocking: true
    message: |
      Several test plan cases from plan.md were not written or are too weak to fail.
      TestRemapAgentsWhyWakeReloadSearch (line 165) is named for wake and reload but only checks why and search; remapped wake and reload, and the loss of old n and R, are never exercised. No test remaps approve, retry or open_browser (plan: TestRemapAgentsMoveStageWhyApproveRetryBrowser). TestRemapTimeline never presses the remapped open key (space) to show it toggles why, and never remaps move_down. TestRemapLog does not remap page_down. Also missing: the open list case (enter and l), a nil keymap equals defaults, and an unbound key being a no-op. Add these cases.
  - file: "internal/ui/logtab.go"
    line: 365
    severity: low
    message: |
      The `len(key) == 1` rule treats any multi-character key bound to move_up or move_down (for example a user remap to ctrl+p) as a log scroll, while single-letter keys move the list. This matches the plan for the defaults, but the comment should say that remapped named keys scroll the log too.
---
The key dispatch refactor matches plan.md and the code is correct, and defaults are preserved. Changes are needed because several test plan cases (wake, reload, approve, retry, open_browser, timeline open and move, page_down) were not written.

## Checks
- `go build ./...` and `go vet ./internal/ui/` are clean; `go test ./internal/ui/` passes.
- Lint: I did not run `make lint` separately; go vet only.
- Diff coverage: not measured; by reading, the wake and reload arms in keys.go and the approve, retry and open_browser arms in stages.go have no remap test.
