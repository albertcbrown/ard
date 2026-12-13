---
role: eng-review
status: done
attempt: 1
verdict: approve
findings:
  - file: "internal/ui/view.go"
    line: 128
    severity: medium
    message: |
      The job and scanner footers still hard-code "? all keys  q quit" after the remappable hint.
      If global help or quit is remapped, the footer names a key that no longer works. Build the suffix with m.keyLabel(keymap.ScreenGlobal, "help") and "quit" (same at line 138). Not blocking: the default footer is unchanged and the handlers are correct.
  - file: "internal/ui/keys_remap_test.go"
    line: 162
    severity: medium
    message: |
      The second half of TestRemapJobQuitAndPage remaps help but only checks esc, so it asserts nothing about help.
      No test remaps page_up or page_down, or help, on the job or scanner page. Add cases that press the remapped key and check m.help and the scroll offset.
  - file: "internal/ui/keys_remap_test.go"
    line: 197
    severity: low
    message: |
      The failure message says "does not show o" but the test checks for "u view". Fix the text.
---
The job and scanner handlers now switch on resolved actions, and the tests show remapped keys working and old keys inert. runnow.go and dashboard_limits.go are untouched, which matches plan.md: runnow is already action-based and dashboard_limits has no key handler. Approved; the findings are non-blocking test and footer gaps.

## Checks
- Lint: no repository lint entry point was run. I ran `go vet ./internal/ui` and `gofmt -l internal/ui`, and both were clean.
- Tests: `go test ./internal/ui` passes.
- Diff coverage: not measured. By reading, the page_up, page_down and help arms are not exercised by the new remap tests.
