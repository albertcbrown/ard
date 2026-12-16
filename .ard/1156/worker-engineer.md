---
role: engineer
status: done
attempt: 1
---
Adds tests so `SecretShaped` is called by name and `guardReason.Error` is executed by the committer's tests. No production code changed.

## Changes
- internal/committer/codepath_test.go: table-driven `TestSecretShaped` (env variants, key prefixes, service-account, suffixes, credential path pairs, negatives).
- internal/committer/unit_test.go: `TestReadSrcGuardReason` covering symlink, directory, oversize, regular file and missing file, asserting the `guardReason` messages.

## Testing
`go vet` and `gofmt` clean; `go test ./internal/committer/` passes, including the new tests. I did not run `make lint test`.

## Open issues
None.
