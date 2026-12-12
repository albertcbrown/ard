---
role: engineer
status: done
attempt: 1
---
Makes the best-effort temp-dir cleanup in `mergeShared` discard the `os.RemoveAll` error explicitly, which clears the errcheck finding.

## Changes
- internal/configsrc/configsrc.go: `defer os.RemoveAll(ex)` became `defer func() { _ = os.RemoveAll(ex) }()`.

## Testing
Ran `go test ./internal/configsrc/...`: pass. gofmt clean. No new tests, behaviour is unchanged. `make lint` was not run here.

## Open issues
None.
