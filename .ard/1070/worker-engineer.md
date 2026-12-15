---
role: engineer
status: done
attempt: 1
---
Removes a dead assignment to `title` in the issue detail header builder, which the ineffassign linter reported. Behaviour is unchanged.

## Changes
- internal/ui/detail.go: deleted `title = "#" + fmt.Sprint(n)` in the empty-title branch; the header still renders `ard › repo › #N`.

## Testing
The previous run of `make lint test` exited 2. `go vet` and `internal/ui` tests passed. Failures were in internal/merger, internal/roles and internal/worker, and none touch this change. They show a missing temp directory (`.../tmp: no such file or directory`) and a Go toolchain build-cache failure, so they come from the sandbox environment. In this round the `internal/ui` test could not rerun, because the sandbox temp dir was missing.

## Open issues
- The unrelated test failures in merger, roles and worker look environmental (temp dir missing); I did not change them.
