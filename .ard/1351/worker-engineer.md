---
role: engineer
status: done
attempt: 1
---
Bumps the direct dependency doublestar/v4 from v4.10.7 to v4.10.9 (patch release, no API change); this round resolves the merge conflict with main in go.mod.

## Changes
- go.mod, go.sum: doublestar/v4 at v4.10.9, with hashes written by the go tool.

## Conflicts
- go.mod: the conflict was in the require block. I kept doublestar v4.10.9 from this branch and lipgloss v2.1.2 from main. Then I ran `go mod tidy`, which also moved the indirect ultraviolet pseudo-version forward and updated go.sum to match.

## Testing
Ran `go build ./...` and `go test ./internal/config/...`; both pass. I did not run the full `make lint test`: the first attempt timed out while downloading modules.

## Open issues
- ultraviolet (indirect) was bumped by `go mod tidy` as a side effect of the merge with main's lipgloss upgrade.
