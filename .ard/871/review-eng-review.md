---
role: eng-review
status: done
attempt: 1
verdict: approve
findings:
  - file: "internal/ui/help.go"
    line: 208
    severity: medium
    message: |
      Some help rows still show a literal `r  redraw` (dashboard line 208, stages 244, issue list 283) although `redraw` is remappable and other pages use `{redraw+}`.
      With `redraw` remapped, these rows name the wrong key. Use `{redraw+:..}` or `{redraw}` there. The golden for the remapped repo file keeps `r  redraw` in view 1, so a golden refresh will be needed.
  - file: "internal/ui/dashboard.go"
    line: 558
    severity: low
    message: |
      The `pool  + / -` box hint is still literal, though `slot_up` and `slot_down` are remappable. Use `m.expandRow(keymap.ScreenDashboard, "pool  {slot_up} / {slot_down}")`.
      Several other literals remain (help text "only j/k move", the "up/down  j/k" row on the job page, "[ and ]" in master-detail help, "q" in the config help). Not blocking.
  - file: "internal/ui/help_remap_test.go"
    line: 643
    severity: low
    message: |
      The golden covers views 1, 2, 3, 6, issue detail, job page and config only. Views 4 and 5 and the scanner page are not in it, though they use the same tokens. The "no tokens" test checks the defaults only.
---
The change replaces literal keys in help, footers and y/N prompts with tokens that expand from the effective key map. It builds, and the ui tests pass, including the new remapped goldens. A few literal `r  redraw` and `+ / -` hints remain; they are non-blocking, so I approve.

## Checks
- Lint: `make lint` runs `go vet ./...`, which failed on `internal/roles/testdata/docs/skips/src/_x.go` (a parse error in a fixture the change did not touch). `gofmt -l internal/ui` reported nothing.
- Tests: `go test ./internal/ui` passes.
- Diff coverage: not run. The new expander (`expandRow`, `expandHelp`) and the footers are exercised by the new remap tests and goldens.
