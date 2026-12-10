---
role: engineer
status: done
attempt: 1
---
Removes the `ENV TMPDIR=/var/tmp` override from the error-codes starter scanner's Dockerfile, so the scan uses the executor's writable `/tmp` tmpfs. `/var/tmp` is read-only under the executor's read-only root, which made every Docker run exit 1.

## Changes
- `internal/roles/scanners/error-codes/Dockerfile`: dropped `ENV TMPDIR=/var/tmp`; replaced the comment with the reason. The `scan` script already falls back to `/tmp`.
- `internal/roles/errcodes_test.go`: added `TestErrorCodesDockerfileNoVarTmp`, a no-Docker guard against an `ENV TMPDIR=` line.

## Testing
- `go test -run 'ErrorCodes|ErrCodes' ./internal/roles/`: pass.
- `go test -v -tags integration -run TestErrCodesDockerMatchesHost ./internal/roles/`: pass (ran, not skipped).
- Did not run the full `make lint test`; a whole-package `go test` run timed out at my 2-minute limit.

## Open issues
- Other roles' Dockerfiles keep `TMPDIR=/var/tmp` (out of scope; their tests assert it).
- Users who copied the starter role into `.ard/scanners/error-codes/` must update their copy by hand.
