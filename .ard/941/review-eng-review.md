---
role: eng-review
status: done
attempt: 1
verdict: approve
findings:
  - file: "internal/ui/help.go"
    line: 406
    severity: low
    message: |
      The new first help line reads "Scanner page: one scanner's runs and issues. Runs and issues of one scanner." which repeats itself.
      Replace the second sentence with something useful, for example "n runs the scanner."
---
The change matches the issue: n on the scanner page asks first, calls the run-now function once for the page's scanner, and shows the queued toast while a run is in progress. It does nothing in the log view or when runNow is nil. The prompt, toasts, help and goldens are all updated, and the tests pass.

## Checks
- `go test ./internal/ui ./internal/keymap` passes.
- `make lint` runs `go vet ./...`. It reports one parse error in `internal/roles/testdata/docs/skips/src/_x.go`, which the change did not touch. Nothing was reported on the changed files.
- Diff coverage: I did not run a coverage profile. The new tests `TestScannerRunNow`, `TestScannerRunNowCancelAndGuards`, `TestScannerRunNowToasts` and `TestScannerRunNowGoldens` exercise the new key, the confirm path, the busy toast and the guards.
