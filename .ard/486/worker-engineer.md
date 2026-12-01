---
role: engineer
status: done
attempt: 1
---
Adds unit tests that call `IsGitHubEnvName` and `CheckInputPath` by name in the executor package, which the missing-tests scanner reported as untested. No production code changes.

## Changes
- `internal/executor/envpolicy_test.go`: `TestIsGitHubEnvName`, table-driven (GH_/GITHUB_ prefixes, case-insensitive, GITHUB substring, GHOST, PATH, empty).
- `internal/executor/validate_test.go`: `TestCheckInputPath`, table-driven (valid relative paths, empty, absolute, `..` escapes, `a..b`, `.git` paths, `.github/x` allowed).

## Testing
Ran `go test ./internal/executor/ -run 'TestIsGitHubEnvName|TestCheckInputPath' -v` (pass), gofmt and `go vet` on the package (clean). I did not run the full `make lint test`.

## Open issues
None.
