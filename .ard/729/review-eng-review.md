---
role: eng-review
status: done
attempt: 1
verdict: approve
findings:
  - file: "internal/snapshot/config.go"
    line: 124
    severity: info
    message: |
      Host mode is inferred from the sticky host-warning flag when Info is absent. This is only a fallback, and the real wiring always supplies Info, so it is harmless.
---
The change removes `host-untrusted` from NeedsYou and exposes it as `snap.Config`. It adds the `c` config screen and a non-blinking `host` header badge, and it keeps the credential fields to names only. It follows the issue, builds, and its tests pass.

## Checks
- `go build ./...` succeeded.
- `make lint` reported nothing on the changed files. `go vet` printed only a parse error in `internal/roles/testdata/docs/skips/src/_x.go`, a file the change did not touch.
- `go test ./internal/snapshot ./internal/ui ./internal/servecmd -cover` passed. Coverage was 93.9% for snapshot, 93.4% for ui and 82.5% for servecmd. I did not examine line-level diff coverage.
