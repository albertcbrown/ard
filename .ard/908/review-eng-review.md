---
role: eng-review
status: done
attempt: 1
verdict: approve
findings:
  - file: "internal/ui/help.go"
    line: 324
    severity: low
    message: |
      The view 3 help still says "n, R and w work in other views only.", but this change makes `w` work on the Log tab.
      The line sits two lines under the new Log-tab `{wrap}` row, so the page contradicts itself, and the goldens
      (help-remap-local, 200x60-help, md-help-120x40 and others) carry the stale text. Change it to "n and R work in
      other views only." and regenerate the goldens.
  - file: "internal/ui/logview.go"
    line: 68
    severity: low
    message: |
      resetX is never called (0% coverage). Horizontal offset does reset today because the viewports are
      reassigned whole on a new job or file, so there is no bug. Remove the dead function or use it.
  - file: "internal/ui/jobpage.go"
    line: 595
    severity: info
    message: |
      The cache key now starts with `"job|", "|"`, an extra separator that does nothing. Harmless.
---
The wrap toggle, sideways scroll and the Wrap indicator match issue #908. The three views share `logPrefs`, and the new tests and goldens cover wrap on, off and mixed, wide-rune cuts and the cache key. The only problems are a stale help line and a dead helper, neither of which blocks.

## Checks
- Lint: `make lint` printed only dependency download lines and an error from `internal/roles/testdata/docs/skips/src/_x.go` (a deliberately broken fixture file the change did not touch). It reported nothing on the changed files.
- Tests: `go test ./internal/ui ./internal/keymap` passes.
- Diff coverage (`go test ./internal/ui -coverprofile`): `wrapAct`, `wrapPlain`, `sideLine`, `hoffFor`, `toggleWrap`, `scrollX` and `maxItemsW` are 100% covered. `cutPad` is 85.7% covered and `jobMaxW` 80%. `resetX` is not executed (it is dead code).
