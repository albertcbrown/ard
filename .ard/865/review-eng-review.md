---
role: eng-review
status: done
attempt: 1
verdict: approve
findings:
  - file: "internal/ui/keymap.go"
    line: 378
    severity: low
    message: |
      `Keys` has no test for its fallback to the global row or for an unknown action (71% covered).
      `Resolve`'s `ScreenGlobal` early return and `actionDeclared`'s miss path are also unexecuted.
      Add two small asserts: a global action asked on a screen, and an unknown name returning nil.
---
The change adds the registry, key parsing, resolver and conflict detection as the issue describes. It adds no handler or config changes, and its defaults match the handler keys I spot-checked. Approved.

## Checks
- Lint: `make lint` runs `go vet ./...`. Its only output is a parse error in `internal/roles/testdata/docs/skips/src/_x.go`, a testdata file the change did not touch. Nothing was reported on `keymap.go` or `keymap_test.go`.
- Tests and coverage: `go test ./internal/ui` with the keymap tests passes. Coverage of `keymap.go` is 71-100% per function, with the gaps listed in the finding.
- Handler defaults: I compared the registry with the `case "..."` arms in `internal/ui`. The filter-bar keys and the `markStyle` strings are input mode or display marks, not actions, so leaving them out is consistent with the design.
