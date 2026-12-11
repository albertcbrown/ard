---
role: eng-review
status: done
attempt: 1
verdict: approve
findings:
  - file: "internal/ui/view.go"
    line: 232
    severity: info
    message: |
      The footer for a card with an issue reads `enter detail  w why`. The issue only asked that `enter detail` stay true, so `w why` is a small addition. It is useful and harmless.
---
The change matches the issue. `enter` opens the detail from every issue card, `esc` reselects the card by issue number, and cards with no issue do nothing. The inline why moved to `w`. Approved.

## Checks
- Lint: not re-run this round. The previous round's `make lint` showed nothing on the changed files.
- Tests: `go test ./internal/ui` passes.
- Diff coverage: not measured. Reading the code, the new branches in `selectCardIssue`, `stageKey` and the footer have tests.

## Previous findings
- internal/ui/view.go: still present. It is an info note and is not blocking.
