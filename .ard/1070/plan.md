# Plan for #1070

## Implementation

### Steps
1. In `internal/ui/detail.go` (around line 303, inside the function that builds the issue detail header), delete the dead assignment `title = "#" + fmt.Sprint(n)` in the `if title == ""` branch. `title` is not read after line 306 (only `head[0]` is built from it in the else branch), so behaviour is unchanged. Keep the `head[0] = ...` line. Leave the `if title == "" {` / `} else {` structure as is.

### Network inputs
None.

### Test plan
- Run `go build ./...`, `go test ./internal/ui/...` and `make lint` (go vet + gofmt). Existing detail-view tests must pass unchanged: the fallback header without a title still renders `ard › repo › #N`.
- If golangci-lint is available, confirm ineffassign no longer reports internal/ui/detail.go.
- No new tests: the output is identical.

### Risk
Low. One dead line removed; no protected paths, interfaces, migrations or concurrency. #1068 touches related.go in the same package, not detail.go.

### Size
S (one line removed). Files: internal/ui/detail.go.
