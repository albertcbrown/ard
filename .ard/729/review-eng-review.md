---
role: eng-review
status: done
attempt: 1
verdict: approve
---
The change adds the read-only `c` config screen and a `host` header badge, and `host-untrusted` is no longer added to Needs you. It matches the issue and plan. Credentials appear by name only, and the tests cover that. I found no blocking problems.

## Checks
- `make lint` runs `go vet ./...`. It printed only a parse error in `internal/roles/testdata/docs/skips/src/_x.go`, which the change did not touch. Nothing was reported on the changed files.
- `go test ./internal/snapshot ./internal/ui ./internal/servecmd -cover` passed, with coverage of 93.9%, 92.9% and 82.0%. I did not examine line-level diff coverage.
- I read the key handling and the new tests. `c` and `esc` open and close the screen from views 1-5 and the issue detail. Scrolling is clamped. Golden frames for host and Docker mode at 80x24 and 160x45 exist, and so do tests for the header badge and for a planted token.

## Previous findings
- `internal/snapshot/config.go` (info: host mode inferred from the sticky flag when Info is absent): no longer applicable. It needed no action, and the real wiring always supplies Info.
