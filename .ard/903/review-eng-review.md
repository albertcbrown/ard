---
role: eng-review
status: done
attempt: 1
verdict: approve
findings:
  - file: "internal/ui/view.go"
    line: 162
    severity: low
    message: |
      The detail footer no longer shows the `j/k blocked` hint; `o/O browser` replaced it.
      The j/k blocked-issue navigation still works and is still in the help, so only the footer discoverability is lost. Consider keeping both if width allows.
  - file: "internal/ui/testdata/detail-help-80x24.golden"
    severity: low
    message: |
      The new help rows push the last lines (`ctrl+c`, `? esc`) off the 80x24 golden, and the 120x40 golden loses two blocking-reason lines. Help is taller than the screen at these sizes. Check that the help view scrolls, or shorten the new rows.
---
The change implements the issue: `o`/`O` go through `openURL` with the URL in the failure toast, `a` is wired on the detail page, closed issues refuse with `#N is closed`, and the keymap, help, proposal and tests are updated. The remaining findings are low and non-blocking.

## Checks
- `go test ./internal/ui ./internal/keymap`: pass.
- `make lint` ran `go vet ./...`. It reported only a parse error in `internal/roles/testdata/docs/skips/src/_x.go`, a file the change does not touch.
- Diff coverage: not measured. The new key paths (`o`, `O` with and without a PR, open failure, `a`/`t`/`h`/`H` in open, waiting, failed and closed states, inert without controls, list `H` on a closed issue) each have a test.
