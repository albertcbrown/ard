---
role: engineer
status: done
attempt: 1
---
The local executor now checks whether the Docker daemon is reachable and returns a typed `ErrDockerUnavailable`. Scanners skip once per outage without a failure, the reaper warns once per outage, build failures show their output tail, and the header shows `docker: unavailable`.

## Changes
- `internal/executor/errors.go`: `ErrDockerUnavailable` and `DockerUnavailableError` (Reason = CLI's last line, redacted, capped); `errors.Is` works through wrapping.
- `internal/executor/local/dockerup.go` (new): `checkDocker` (`docker version`, 10 s timeout, verdict cached 30 s using the executor's clock), `DockerUp()`, build-output tail with redaction via `redact.Builtin()`.
- `internal/executor/local/docker.go`, `proc_unix.go`, `local.go`: check before image build/pull (so before every run); a build failure caused by a dead daemon returns the typed error, otherwise the last 5 redacted lines go in the error; `Cleanup` returns the typed error instead of running `docker rm` against a dead daemon (the "No such container" tolerance is kept).
- `internal/scanner/pipeline.go`, `engines.go`, `loop.go`: a `docker_unavailable` case beside the existing skip, logged once per outage via a shared `DockerOutages` (the pipeline is copied per tick), outcome skipped, no streak, no status post.
- `internal/reaper/reaper.go`, `retention.go`: one `reaper.docker_unavailable` warning per outage; Docker-handle jobs are skipped while an optional `DockerUp()` probe says down; `reaper.docker_recovered` on return; host jobs still reaped.
- `internal/snapshot`, `internal/servecmd/snapshot.go`, `internal/ui/header.go`: `Snapshot.DockerDown`, wired from the executor (nothing under k8s); red `docker: unavailable` at widths of 100 and up, never displacing the `!disk` meter.
- `docs/proposal.md`, `docs/site/command-center.md`: new paragraph, failure-streak wording and header segment.

## Testing
`go vet ./...` and `go test ./...` pass. New tests use fake docker scripts (no real Docker): `dockerup_test.go` (daemon down/up, cache hit, expiry, build skipped when down, bad-Dockerfile tail with a planted token redacted, daemon dying mid-build, Cleanup down and "No such container"), `scanner/pipeline_docker_test.go` (three ticks, one log, fail count unchanged, re-log after recovery, plain error still counts), `reaper/docker_test.go`, and `TestHeaderDockerUnavailable`.

## Open issues
- `make lint` prints a gofmt parse error for `internal/roles/testdata/docs/skips/src/_x.go`; this deliberately broken fixture is not part of the change.
- `go test -race` on `internal/executor/local` reports a race in the existing `TestOutsideWriteFailsJob` (a shared log buffer); it is unrelated to this change.
- A scanner run that calls `Pipeline.Run` directly without `DockerOutages` set logs the skip on every run; `Loop` sets it.
- `DockerUp()` is true until the first check, so the header only shows the outage after a job or reaper step has probed the daemon.
- #1226 and #1236 touch overlapping files; the second to land will need a rebase.
