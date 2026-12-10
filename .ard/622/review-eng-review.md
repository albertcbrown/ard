---
role: eng-review
status: done
attempt: 1
verdict: approve
findings:
  - file: "internal/roles/errcodes_test.go"
    line: 410
    severity: low
    message: |
      The guard test only matches a line starting with `ENV TMPDIR=`, so `ENV TMPDIR /x` or a multi-variable ENV line would pass it.
      Consider a looser pattern such as `(?m)^ENV\s.*\bTMPDIR\b`. It is a minor gap, since the real regression test is the Docker integration test.
---
The change drops `ENV TMPDIR=/var/tmp` from the error-codes Dockerfile, as plan.md and the issue ask. The `scan` script already falls back to `/tmp` (`${TMPDIR:-/tmp}`), so the scanner will use the executor's writable tmpfs. Approved.

## Checks
- Lint: `make lint` stopped on a parse error in `internal/roles/testdata/docs/skips/src/_x.go`, a test fixture this change did not touch. Nothing was reported for the changed files.
- Tests: `go test ./internal/roles/ -run 'ErrorCodesDockerfile|ErrCodes'` passes.
- Docker integration test (`TestErrCodesDockerMatchesHost`): not run, because it needs Docker and a jq download. The fix is therefore not confirmed end to end under the read-only root.
- Diff coverage: the only added code is the new guard test, and it ran.
