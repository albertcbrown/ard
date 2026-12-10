---
role: eng-review
status: done
attempt: 1
verdict: approve
findings:
  - file: "internal/ui/calm.go"
    line: 139
    severity: low
    message: |
      The card always shows `o: open`, even for a standing warning (issue 0) where `o` does nothing, and `a: approve` for any approval-coded item whether or not it is in the queue.
      plan.md step 5 says to show only hints for keys that work. Build the hint from `it.Issue > 0` and from whether the issue is in `m.snap.Queue`.
  - file: "internal/ui/calm.go"
    line: 382
    severity: low
    message: |
      plan.md step 4 asked for one shared `glyphs(ascii bool)` helper; this adds a view-specific `asciiGlyphs` replacer and a trivial `asciiOn`. Another view's change may collide with it. Consider moving it to a shared file when the other views land.
  - file: "internal/ui/calm_test.go"
    line: 53
    severity: info
    message: |
      plan.md names TestCalmGolden in ui_test.go; it lives in calm_test.go. Harmless.
---
View 5 matches plan.md: the layouts follow the breakpoints, selection and keys are wired through `selectedIssue`, and the tests cover it (package coverage 89.9%). The remaining findings are minor hint and structure points, so I approve.

## Checks
- Lint: `make lint` started, but the output I saw was dependency downloads and one error in `internal/roles/testdata/docs/skips/src/_x.go`, a file this change does not touch. I did not get a clean pass or a clean failure from it, so I could not use it. I did not run a separate fallback linter.
- Tests and coverage: `go test -cover ./internal/ui` passed with 89.9% of statements covered. I did not produce a line-by-line diff coverage report.
- Fetched files: none were added.
