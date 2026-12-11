---
role: eng-review
status: done
attempt: 1
verdict: changes
findings:
  - file: "docs/proposal.md-e"
    severity: high
    blocking: true
    message: |
      A 650-line stray backup file `docs/proposal.md-e` (the leftover of a macOS `sed -i` call) is committed. Nobody asked for it.
      It duplicates the whole proposal and will drift from the real file. Delete it from the PR.
---
The card layout in `internal/ui/stages.go` follows the plan: four bands, per-column field widths, cost on waiting and blocked cards, and tests for `cardRows`, alignment, selection and bands. The change still needs one fix: it commits a stray `docs/proposal.md-e` backup file of 650 lines.

## Checks
- Lint: `make lint` stopped on a parse error in `internal/roles/testdata/docs/skips/src/_x.go`. That file is deliberately broken test data and the change does not touch it. No lint findings reached the changed files.
- Diff coverage: `go test ./internal/ui -cover` passes at 92.6%. `cardRows`, `cardCells`, `colWidths`, `cardLines` and `colLines` are at 100%. The only uncovered lines are in the `queued` branch of `cardRef`, an existing helper that this change touched.
