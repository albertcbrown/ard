---
role: engineer
status: done
attempt: 1
---
Makes every unchecked error return listed for internal/executor/local explicit, so the errcheck findings in that issue go away without changing runtime behaviour.

## Changes
- docker.go: hash writes, the build/pull log append and the best-effort `docker kill` now discard results with `_ =` and a comment.
- local.go: the read-only deferred `Close` in the log-tail path is wrapped to discard the error.
- Tests (agentimage, configdir, hostwarn, local, misc, plus the same Cleanup pattern in sidecar and docker_integration tests): teardown calls use `_ =`; setup calls (`WriteFile`, `MkdirAll`, `Mkdir`, `Symlink`, `Chtimes`) go through a new `mustOK(t, err)` helper in misc_test.go that fails the test; `misc_test.go` also checks the `os.Open` error.

## Testing
`go vet` (also with the integration tag), `gofmt -l` and `go test ./...` in internal/executor/local pass. `golangci-lint run ./internal/executor/local/...` no longer reports any finding from the issue.

## Open issues
- golangci-lint still reports errcheck findings in files the issue does not list: proc_unix.go, sidecar_test.go (MkdirAll, WalkDir, Unmarshal), misc_test.go `os.Chmod`, and an `unused` finding for gitRunner in git.go. They were left out of scope; a follow-up scan will file them.
