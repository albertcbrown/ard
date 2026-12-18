---
role: engineer
status: done
attempt: 1
---
Bumps github.com/spf13/pflag to v1.1.0 (scanner finding). The help output change (bool flags print a `[=true|false]` suffix, wider flag column) is the accepted outcome per the plan.

## Changes
- go.mod, go.sum: pflag v1.1.0; the merge with main also brings in main's newer golang.org/x/sys, x/tools, x/mod and x/sync.

## Conflicts
- go.mod: the require block conflicted on pflag and x/sys. Kept pflag v1.1.0 from this branch and x/sys v0.51.0 from main. Ran `go mod tidy`; no markers remain.

## Testing
`go mod tidy`, `go build ./...`, `go vet ./...` and `go test ./internal/cli/` all pass. I did not rerun the full `make lint test`.

## Open issues
None.
