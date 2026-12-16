---
role: engineer
status: done
attempt: 1
---
Adds tests that call `Init` by name in internal/initcmd, covering the local path and two `--pr` paths that fail early, so no network or credentials are involved. No production code changed.

## Changes
- internal/initcmd/init_test.go (new): `TestInitLocalMode` (invalid `--repo`, no error, starter tree and lock written, permission warning printed), `TestInitPRResolveRepoFails` (error, nothing written, no ard-init branch on the remote), `TestInitPRNotGitRepo` (error naming the missing git root).

## Testing
- `go test ./internal/initcmd/`: ok.
- `gofmt -l internal/initcmd`: clean.
- `make lint` printed a parse error for internal/roles/testdata/docs/skips/src/_x.go, a testdata file this change does not touch. I did not look into it further and did not run `make test`.

## Open issues
- The lint note above comes from an existing fixture and was not investigated.
