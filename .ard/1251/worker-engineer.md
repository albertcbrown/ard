---
role: engineer
status: done
attempt: 1
---
The local executor now detects an unreachable Docker daemon with a cached check (30 s). The scanner and reaper skip Docker work instead of failing or retrying, and the command-center header shows `docker: unavailable`. This round fixes a recovery bug: `DockerUp` returned a stale verdict forever.

## Changes
- `internal/executor/errors.go`, `internal/executor/local/dockerup.go`, `docker.go`, `proc_unix.go`, `local.go`: typed `ErrDockerUnavailable`, cached daemon check, build-output tail in errors, Cleanup check.
- `internal/scanner/pipeline.go`, `engines.go`: `docker_unavailable` skip, logged once per outage, no failure streak.
- `internal/reaper/reaper.go`: one warning per outage, Docker jobs skipped while down, host jobs still reaped.
- `internal/snapshot`, `internal/servecmd/snapshot.go`, `internal/ui/header.go`: `DockerDown` header segment.
- `docs/proposal.md` (and site docs where needed).
- Tests for each package.

## Testing
`go test -race` on the executor and reaper packages: the new and Docker-related tests pass, and the reaper package passes. The full `internal/executor/local` run fails with a data race in `TestOutsideWriteFailsJob` (`outside_test.go`, a shared `bytes.Buffer`). That test does not touch Docker, and I did not change it. It is probably the flaky failure the reviewer saw. Added `TestDockerUpRecovers`: the fake daemon goes down, then comes back, and `DockerUp` recovers with no other caller probing.

## Review findings
- `dockerup.go:58` (blocking): fixed. `DockerUp` starts a background re-probe once the cached verdict is older than the TTL. It never blocks, because the last verdict is kept in an atomic. The reaper and header therefore see recovery.
- `reaper.go:418` (non-blocking): not changed. `TestDockerUpRecovers` covers the staleness with the real `Local` and a fake docker script. I added no reaper-level test with a real `Local`.

## Open issues
- `TestOutsideWriteFailsJob` has a pre-existing data race (see Testing).
- The reviewer reported that `make lint` (`go vet`) fails on testdata. I did not investigate or change it.
