---
role: eng-review
status: done
attempt: 1
verdict: approve
findings:
  - file: "internal/ui/keys.go"
    line: 351
    severity: low
    message: |
      The quit and unpause prompts used to accept `enter`, and now only the `confirm` action (default `y`) accepts. This follows #795 ("enter on a prompt always means cancel"), so it is not a bug, but it is a visible behaviour change for the quit prompt. Consider a line in the PR notes. Only the quit prompt is tested for the remapped `confirm` key; the approve, hold and run-now prompts share the same `confirmed` flag but have no remap test.
---
The global, dashboard and calm handlers now resolve keys through the keymap. Remapped keys trigger the action and old keys no longer do, input mode still bypasses the map, and `nil` keys fall back to the defaults. This matches the plan and the issue, so I approve with one low note.

## Checks
- Lint: not run; no lint entry point was checked. Tests are in place for the changed packages.
- Tests: `go test ./internal/ui ./internal/servecmd` passes, including the existing goldens, which stay unchanged with no `keyboard:` block.
- Diff coverage: not measured. The new tests cover quit, view switching, pause, dashboard move, calm open, confirm, search suspension and footers.
- `header.go` has no key literals, so it needed no change.
