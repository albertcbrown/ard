---
role: eng-review
status: done
attempt: 1
verdict: approve
findings:
  - file: "internal/ui/help.go"
    line: 199
    severity: info
    message: |
      On view 4, h, H, t, a and o act on the issue selected in views 2 and 3, not the highlighted Not-workable row. The help says so and nothing was rebound, as plan.md asked. A maintainer should decide whether to make selectedIssue() follow the highlighted item.
---
The change matches plan.md and the issue. It adds view 4 help, a footer, a two-way key-consistency test, footer-width and help goldens, and the docs update. `go test ./internal/ui` passes. Approved.

## Checks
- Lint: `make lint` fails in `go vet ./...` on `internal/roles/testdata/docs/skips/src/_x.go`. That fixture is deliberately invalid Go, the change does not touch it, and the worker's report names the same failure. Targeted `go vet ./internal/ui` and `gofmt -l internal/ui` report nothing.
- Tests: `go test ./internal/ui` passes.
- Diff coverage: not run. The added code is `timelineHelp`, `timelineFooter` and the `view == 4` branch in `footer()`. The new tests (group titles, key consistency, footer widths, help goldens) execute all three by inspection.
- Docs: `docs/proposal.md` is updated for view 4's help and footer. The Observability bullet already repeats a long passage; that was there before this change.
