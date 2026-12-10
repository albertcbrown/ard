# Plan for #622

## Implementation

### Steps
1. `internal/roles/scanners/error-codes/Dockerfile` (last two lines): delete the comment "The executor's /tmp is a noexec tmpfs; /var/tmp is writable..." and `ENV TMPDIR=/var/tmp`. Replace with a short comment: the scan only writes intermediate files under `mktemp -d`, needs a writable (not executable) directory, so it uses the executor's `--tmpfs /tmp` (`internal/executor/local/docker.go` runArgv). `scan` line 45 already falls back to `${TMPDIR:-/tmp}`, so no script change. Reason: with a read-only root, `/var/tmp` is not writable.
2. `internal/roles/errcodes_test.go`: add `TestErrorCodesDockerfileNoVarTmp` (new) reading `scanners/error-codes/Dockerfile` and failing if it has a line matching `(?m)^ENV TMPDIR=`. Cheap, no-Docker guard.
3. No change under `.ard/scanners/`: this repository has no error-codes copy there (only architecture, cve, docs, lint, lts, missing-tests). Do not touch other roles' Dockerfiles (their tests assert `ENV TMPDIR=/var/tmp`, e.g. `cve_test.go:820`, `trufflehog_test.go:287`).

### Network inputs
None.

### Test plan
- `TestErrCodesDockerMatchesHost` (`internal/roles/errcodes_integration_test.go`, existing; needs Docker): run `go test -tags integration -run TestErrCodesDockerMatchesHost ./internal/roles/`. Expected: pass, Docker output equals host output (it runs with `--read-only --tmpfs /tmp:rw,noexec --user 65534`). The Docker build fetches jq, so it needs the network.
- `TestErrorCodesDockerfileNoVarTmp` (new, `errcodes_test.go`): Dockerfile has no `ENV TMPDIR=`; expected pass after step 1, fail before.
- Existing `TestErrorCodesDockerfilePinned` must still pass (ARG lines untouched).
- Repository command: `make lint test`.
- Edge: `/tmp` is noexec; the scan runs `jq` and `sh` from `/usr/local/bin` and `/role`, not from the temp dir, so noexec does not matter. Failure case: if the integration test still fails, check whether `scan` executes anything from `$tmp`.

### Risk
Low. One-line image change in an embedded starter role; no protected paths, public interfaces, migrations or concurrency. Users who copied the starter role into `.ard/scanners/error-codes/` keep the old Dockerfile until they update it.

### Size
S. Files: `internal/roles/scanners/error-codes/Dockerfile`, `internal/roles/errcodes_test.go`.
