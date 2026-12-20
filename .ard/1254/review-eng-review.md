---
role: eng-review
status: done
attempt: 1
verdict: approve
findings:
  - file: "internal/scanner/pipeline.go"
    line: 327
    severity: low
    message: |
      `scanner.scan_failed` always logs `log=`, even as an empty string when the job has no log. Add the attribute only when `se.LogPath` is non-empty, as failing.go does.
---
The change follows the issue. The tail fails closed (it needs the redacted marker and no unredacted marker). The GitHub notice carries only the exit code and a sanitised log base name. The tests cover the engine, the redactor, the streak notice, the scanner info source and the UI page. Approved.

## Checks
- Lint: `make lint` printed only dependency downloads and one error, `internal/roles/testdata/docs/skips/src/_x.go:3:8: expected ')', found 'EOF'`. That file is test data the change did not touch. I could not confirm whether it is a lint failure, because the output was cut to its last lines.
- Tests: `go test ./internal/scanner ./internal/servecmd ./internal/ui -cover` passed, with coverage of 91.7%, 80.8% and 94.3%.
- Diff coverage: I did not run a line-level report. The new tests exercise the new paths (RedactedTail, the streak notice, lastFail and the page lines).
