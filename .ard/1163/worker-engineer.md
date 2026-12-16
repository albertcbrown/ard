---
role: engineer
status: done
attempt: 1
---
Adds tests that call `Git.DirtyPaths`, `Git.CleanAll` and `Git.AddForce` by name, which the missing-tests scanner reported as untested. No production code changed.

## Changes
- `internal/gitx/worktree_state_test.go` (new): `TestDirtyPaths` (clean tree, modified, staged, nested untracked, pathspec filter, staged rename, non-repo error), `TestCleanAll` (untracked, ignored and nested-repo removal, tracked files kept, non-repo error), `TestAddForce` (ignored file staged, literal `a*b` pathspec does not stage `axb`, non-repo error). Small helpers `writeFile`, `commitStaged`, `exists`.

## Testing
`go test ./internal/gitx/ -count=1` passes; `gofmt` and `go vet` clean on the package. I did not run `make lint test` for the whole repo.

## Open issues
None.
