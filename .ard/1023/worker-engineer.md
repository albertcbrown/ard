---
role: engineer
status: done
attempt: 1
---
Makes the discarded write errors from the console summary in labelsync explicit, which clears the errcheck findings.

## Changes
- internal/labels/labelsync/cmd.go: the three `fmt.Fprintf(w, ...)` calls in `Print` are now `_, _ = fmt.Fprintf(w, ...)`. Output is unchanged.

## Testing
Ran `go test ./internal/labels/...`; all pass. gofmt reports nothing. I did not run golangci-lint or `make lint`.

## Open issues
None.
