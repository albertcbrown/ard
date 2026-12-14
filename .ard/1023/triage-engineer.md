---
role: engineer
status: done
attempt: 1
---
Makes the three unchecked `fmt.Fprintf` writes in `Print` in `internal/labels/labelsync/cmd.go` discard their results explicitly with `_, _ =`, the convention used elsewhere in the repository. Size S, risk low.

## Open issues
- The repository's `make lint` runs only `go vet` and `gofmt`, so errcheck is not enforced locally. The fix is confirmed by `make lint test` plus a manual look for remaining unchecked calls.
