---
role: eng-review
status: done
attempt: 1
verdict: approve
---
The change adds the read-only `c` config screen and a `host` header badge, and moves the host warning out of Needs you. It follows the issue, builds, and its tests pass. Credentials appear by name only, and a test checks this. No blocking problems found.

## Checks
- `go build ./...` succeeded.
- `make lint` runs `go vet ./...`. It printed only a parse error in `internal/roles/testdata/docs/skips/src/_x.go`, which the change did not touch. Nothing was reported on the changed files.
- `go test ./internal/snapshot ./internal/ui ./internal/servecmd -cover` passed, with coverage of 93.9%, 93.4% and 81.8%. I did not examine line-level diff coverage.

## Previous findings
- `internal/snapshot/config.go` (info: host mode inferred from the sticky flag when Info is absent): no longer applicable. It needed no action, and the real wiring always supplies Info.
