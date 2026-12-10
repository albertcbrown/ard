---
role: eng-review
status: done
attempt: 1
verdict: changes
findings:
  - file: "internal/ui/testdata/80x24-help.golden"
    line: 24
    severity: medium
    blocking: true
    message: |
      The new help line pushes the last help lines off the frame: the 80x24 golden loses "q  quit (asks)" and the 120x40 golden loses the "reviews-pending" glossary line.
      The golden diffs show the removals, and they were regenerated rather than noticed. The quit key is now undocumented at 80x24. Shorten or merge the help text so nothing is clipped (for example fold the detail-page keys into the existing "j/k" or "esc" lines), or make help scrollable.
  - file: "internal/ui/detail.go"
    line: 336
    severity: medium
    blocking: false
    message: |
      At 80x24 the narrow layout moves "What you should do" to the end of the stack, where it is cut to "…" (see detail-checks-pending-80x24.golden). The action is the most important panel of a blocked-issue page, and the issue did not ask to reorder it. Keep it above Description and Jobs, or give it priority in pack.
  - file: "internal/ui/detail.go"
    line: 435
    severity: low
    blocking: false
    message: |
      detailScrollBy clamps to n-1, but descLines renders at most n-h. Extra PgDn presses past the end change nothing on screen, and the same number of PgUp presses is then needed to move back up. Clamp to max(n-h, 0), using the same h as the render. descH is also computed twice, with the same formula reused for the job rows, so factor it out.
  - file: "internal/ui/detail.go"
    line: 264
    severity: low
    blocking: false
    message: |
      At 80 columns the header hint ("esc back ... (n of m)") is dropped entirely, including the position "(5 of 5)" that was shown before. The footer still carries the keys, but the position is lost.
---
The page covers the issue's asks (URL, labels with ard: first, cleaned and scrollable body, jobs newest first, Body in the cache), but the help golden regressions clip the quit line and a glossary line, so this needs changes.

## Checks
- Lint: `make lint` printed only a parse error in internal/roles/testdata/docs/skips/src/_x.go, which the change did not touch. I ran it with downloads in progress and saw nothing on the changed files.
- Tests with coverage: `go test -cover ./internal/ui ./internal/snapshot ./internal/servecmd` passes (ui 93.4%, snapshot 94.3%, servecmd 83.0%). The new code is exercised by the added tests: body cleaning, label order, job selection and clamping, scrolling, Timeline duration, and the cache Body copy and bound.
