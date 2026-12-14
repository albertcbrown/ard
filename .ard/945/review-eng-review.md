---
role: eng-review
status: done
attempt: 1
verdict: approve
findings:
  - file: "internal/docscheck/keymap.go"
    line: 15
    severity: low
    message: |
      The checker only reads rows with 4 cells whose first two cells start with a backtick in cells[1] and cells[2]. The errors table in keys.md has 2 columns, so it is ignored, as intended. A malformed row, such as one with an unescaped `|` in the description, is skipped silently and then reported as "missing row". That message is accurate but could confuse; no action needed.
  - file: "docs/site/keys.md"
    line: 85
    severity: info
    message: |
      `ard config keys` is documented. The issue says to wait for #872, and cli_test.go still has a stub case for the default handler. However, internal/configcmd/keys.go implements the command and app.go wires it, so documenting it is correct. The worker's report explains this.
---
The change adds keys.md, the nav entry and cross-links, and a test that fails when the page and the keymap registry disagree. It matches the issue, and the claims I spot-checked against internal/keymap/keymap.go (error formats) and internal/configcmd/keys.go are accurate. Approved.

## Checks
- Lint: no repository lint entry point was run; `go vet ./internal/docscheck/` is clean.
- Tests: `go test ./internal/docscheck/` passes, including TestRealKeysPageMatchesRegistry and the fixture cases (match, missing, wrong key, extra, wrong scope).
- Diff coverage: not measured. Both new functions, CheckKeymap and splitRow, are exercised by the tests.
- mkdocs build: skipped.
