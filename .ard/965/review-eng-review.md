---
role: eng-review
status: done
attempt: 1
verdict: approve
findings:
  - file: "internal/ui/jobpage.go"
    line: 581
    severity: low
    blocking: false
    message: |
      jobMaxW still measures the merged parsed items in transcript mode, and jobKey does not no-op scroll_left/scroll_right there.
      plan.md step 5 says maxW returns 0 and sideways scrolling is a no-op in transcript mode. The Log tab does this (logtab.go:439), the job page does not.
      The transcript ignores hoff, so nothing visible breaks, but hoff changes still invalidate the render cache. Return 0 for modeTranscript, or skip the action as the Log tab does.
  - file: "internal/agent/display.go"
    line: 82
    severity: low
    blocking: false
    message: |
      PlainOrMalformed, HeadLines and ResultPreview have no direct unit test in package agent (0% there; they are only covered through the claude, kimi and ui tests).
      Add a small table test for CRLF, empty body, exactly n lines and n+1 lines.
  - file: "internal/agent/claude/display.go"
    line: 183
    severity: low
    blocking: false
    message: |
      doneText builds the duration twice and prints "Done in 0s" for a run under one second, because it truncates to whole seconds.
      Compute the duration once and handle the sub-second case, for example by omitting it.
---
The change matches plan.md: transcript is the default mode, the toggle cycles transcript, parsed and raw, plain and malformed lines keep their text, and the controller-output section appears after the final result. Tests pass and cover the core paths. Only minor non-blocking findings remain.

## Checks
- Lint: `make lint` stopped on `internal/roles/testdata/docs/skips/src/_x.go` ("expected ')', found 'EOF'"). That file is a testdata fixture the change does not touch, so I treated it as pre-existing. I did not run a separate gofmt check.
- Tests with coverage: `go test -coverprofile` on `./internal/ui/ ./internal/agent/... ./internal/servecmd/` all pass. `transcriptLines` is 96.2% covered, claude `Display` 84.6%, kimi `Display` 100%. The only uncovered new helpers within their own package are the three in internal/agent/display.go (see findings).
- The diff does not touch `.ard/*.md`, and I added no fetched files.
