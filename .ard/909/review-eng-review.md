---
role: eng-review
status: done
attempt: 1
verdict: approve
findings:
  - file: "internal/ui/fullscreen_test.go"
    line: 12
    severity: info
    message: |
      The `esc` order "typing → active filter → full screen" only covers full screen so far, as the issue says the filter arrives in part 4. The code comments mark where the filter check goes ("the filter goes before this"). Part 4 must keep that order.
---
The change adds `f` full screen on view 3, the job page and the scanner page, and builds the layout from one `mdLayoutFor` shared by rendering and `logWidthRows`. `esc` leaves full screen first and the indicator shows FullScreen. It matches the issue, and the goldens and tests cover 80, 120 and 160 columns, the job and scanner pages, esc order and a tiny terminal. Approved.

## Checks
- Lint: `make lint` runs `go vet ./...`. It stops on `internal/roles/testdata/docs/skips/src/_x.go:3:8: expected ')', found 'EOF'`. That file is test data the change does not touch. `go vet` on `internal/ui` and `internal/keymap` and `gofmt -l` are clean.
- Tests and coverage: `go test ./internal/ui ./internal/keymap -cover` passes, at 94.4% and 90.3%. I did not map the added lines individually, but the new tests run the new layout, esc and indicator paths.
