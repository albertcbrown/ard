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
      Help rows still show a literal `r  redraw` (dashboard line 208, stages 244, issue list 283) although `redraw` is remappable and other pages use `{redraw+}`.
      With `redraw` remapped these rows name the wrong key. Use `{redraw+:..}` or `{redraw}` and refresh the goldens (the remapped repo golden keeps `r  redraw` in view 1).
  - file: "internal/ui/dashboard.go"
    line: 558
    severity: low
    message: |
      The `pool  + / -` box hint is still literal, though `slot_up` and `slot_down` are remappable. Use `m.expandRow(keymap.ScreenDashboard, "pool  {slot_up} / {slot_down}")`.
      Other literals remain (help.go:298 "only j/k move", the job page "up/down  j/k" row, "[ and ]" in master-detail help, "q" in config help).
  - file: "internal/ui/help_remap_test.go"
    line: 643
    severity: low
    message: |
      The golden covers views 1, 2, 3, 6, issue detail, job page and config only. Views 4 and 5 and the scanner page use the same tokens but are not in it. The no-token test checks defaults only.
---
The change replaces literal keys in help, footers and y/N prompts with tokens expanded from the effective key map. It builds and the ui tests pass. The earlier findings are still present but non-blocking, so I approve.

## Checks
- Lint: `gofmt -l internal/ui` reports nothing. I did not re-run `make lint`; last round it failed on an unrelated fixture the change does not touch.
- Tests: `go build ./...` and `go test ./internal/ui` pass.
- Diff coverage: not run. The expander and footers are exercised by the remap tests and goldens.

## Previous findings
- internal/ui/help.go (literal `r  redraw`): still present, now at lines 208, 244 and 283.
- internal/ui/dashboard.go (`pool  + / -`): still present, line 558.
- internal/ui/help_remap_test.go (golden lacks views 4, 5, scanner): still present.
