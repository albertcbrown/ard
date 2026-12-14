---
role: eng-review
status: done
attempt: 1
verdict: approve
findings:
  - file: "internal/ui/transcript.go"
    line: 128
    severity: low
    message: |
      The "controller output" header appears only after a `done` line, and the kimi adapter never emits one.
      So kimi logs show plain step output without the header (and without the dim `rule`). The text is kept, so
      the `unparsed line` flood is fixed. If the header is wanted for kimi, start the section at the first
      plain line after the last non-plain event instead.
  - file: "internal/agent/claude/display.go"
    line: 234
    severity: low
    message: |
      doneText computes the duration twice (the first assignment is overwritten when d >= 1m), and a run under
      one second prints "Done in 0s". Build the string once and fall back to "Done" below 1s.
---
The change implements the transcript view, the plain/malformed line handling, the three-mode toggle and the docs as the issue asks. Tests and goldens cover the new paths, and I found no blocking problems.

## Checks
- Lint: `make lint` printed only `internal/roles/testdata/docs/skips/src/_x.go:3:8: expected ')'`. That is a testdata file the change did not touch, and I treated it as pre-existing. Nothing was reported on the changed files.
- Tests with coverage: `go test -coverprofile ./internal/agent/... ./internal/ui/` passes (ui 94.4%, claude 93.2%, kimi 89.4%). transcript.go `transcriptLines` is at 96.2%. The shared helpers in internal/agent/display.go show 0% from their own package but are exercised by the adapter tests.
