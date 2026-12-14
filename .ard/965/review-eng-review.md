---
role: eng-review
status: done
attempt: 2
verdict: approve
findings:
  - file: "internal/ui/jobpage.go"
    line: 579
    severity: low
    blocking: false
    message: |
      jobMaxW still measures merged parsed items in transcript mode, and jobKey does not no-op scroll_left/scroll_right there.
      Return 0 for modeTranscript, as the Log tab does. Nothing visible breaks; hoff changes only invalidate the render cache.
  - file: "internal/agent/display.go"
    line: 83
    severity: low
    blocking: false
    message: |
      PlainOrMalformed, HeadLines and ResultPreview still have no direct unit test in package agent. Add a small table test (CRLF, empty body, exactly n lines, n+1 lines).
  - file: "internal/agent/claude/display.go"
    line: 184
    severity: low
    blocking: false
    message: |
      doneText still builds the duration twice and prints "Done in 0s" for a run under one second. Compute it once and omit it when under a second.
---
The change still matches plan.md and the issue; the head only merges main over the previously reviewed commit. The three low findings from round 1 remain unfixed, and none blocks. Approved.

## Checks
- Lint: not re-run; the round-1 `make lint` failure was on an untouched testdata fixture.
- Tests: `go test ./internal/ui/ ./internal/agent/...` all pass.
- The diff does not touch `.ard/*.md`, and no fetched files were added.

## Previous findings
- internal/ui/jobpage.go: still present
- internal/agent/display.go: still present
- internal/agent/claude/display.go: still present
