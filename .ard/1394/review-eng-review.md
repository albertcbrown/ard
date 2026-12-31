---
role: eng-review
status: done
attempt: 1
verdict: approve
findings:
  - file: "internal/operator/writer.go"
    line: 93
    severity: medium
    blocking: false
    message: |
      Append's write-failure path and rotate's error paths have no test (Append 66.7%, rotate 70%, opError.Error/Unwrap 0%).
      The truncate-and-reseek recovery after a half-written line is the part that keeps the file valid JSONL.
      Add a test that makes the write fail (for example a closed or read-only file handle) and checks the next append starts on a clean line, and one where the rename in rotate fails.
  - file: "internal/operator/feed.go"
    line: 108
    severity: low
    blocking: false
    message: |
      Run, fail (the redacted error log and the once-per-op dedupe) and the open error path are never executed by the operator package tests.
      servecmd's TestStartOperatorFeed covers Run only indirectly. A small test with a Store whose MaxEventID fails would check that feed_error is logged once and that the feed recovers on a later tick.
  - file: "internal/operator/feed.go"
    line: 226
    severity: info
    blocking: false
    message: |
      pollRing starts at ringSeq 0, so the first tick writes the warn and error records already in the ring from before the feed started.
      That is harmless and matches "best effort", but the docs say the first start replays nothing, which is true only for stored events.
---
The change follows plan.md: the cursor, redaction, tier table and `operator.wake` validation are in place, every test the plan names exists, and the checks pass. Nothing blocks. Some failure paths in the writer and feed have no test, and those gaps are non-blocking.

## Checks
- `go build ./...` ran. Its only complaint was a parse error in `internal/roles/testdata/docs/skips/src/_x.go`, a fixture the change does not touch.
- `go vet` on the changed packages reported nothing. `gofmt -l internal` listed no changed files.
- I did not run `make lint`; I used `go vet` and `gofmt` as the fallback. Tests with coverage passed for `internal/operator`, `ui`, `servecmd`, `config`, `snapshot` and `state`.
- Diff coverage: `operator` is 75.5%. The gaps are `Run`, `fail`, the `Append` and `rotate` error paths and `opError.Error`/`Unwrap` (see findings). The `ui` feed code is 94%+. `servecmd/operator.go` is 54-81% per function, and `newOperatorCleaner` is the lowest.
- Checks do not cover `internal/docscheck`.
