---
role: eng-review
status: done
attempt: 1
verdict: changes
findings:
  - file: "internal/ui/view.go"
    line: 210
    severity: high
    blocking: true
    message: |
      In the full-screen drill-in the Release/Hold prompt text is never drawn, so the user is asked to confirm blindly.
      Render's `m.detail` branch calls renderDetail, which knows nothing of confirmHold; the prompt is only rendered in renderBody. The footer shows just "y confirm  any other key cancels", with no issue number or action. The issue requires the prompt "in the list views and in the full-screen drill-in", and a y here writes labels on GitHub. Draw the prompt in the detail frame (for example replace the first body row with the same warnStyle text, or share a helper with renderBody) and add a Render-level test for the drill-in; TestHoldKeyDetail (hold_test.go:127) only checks the footer.
  - file: "internal/ui/keys.go"
    line: 91
    severity: low
    message: |
      Drill-in accepts both h and H in every view, which matches the plan. The detail footer always advertises "h hold/release" even in view 2, whose list footer says H. Harmless since both work; consider using holdKeyFor(m.view).
---
The hold/release logic in servecmd matches the issue and its tests are good, but the drill-in never shows the confirmation prompt, so the user confirms a label change without seeing what it is. That needs fixing.

## Checks
- Lint: `make lint` printed only dependency downloads and a parse error in `internal/roles/testdata/docs/skips/src/_x.go`, a fixture the change does not touch. I could not tell whether the lint run finished clean.
- Tests: `go test ./internal/ui ./internal/servecmd` passes.
- Diff coverage: not measured; the new hold.go branches (release, hold, dry-run, no PR, list error) each have a test. The drill-in render path has none.
