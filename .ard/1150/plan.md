# Plan for #1150

## Implementation

### Steps
1. `internal/executor/local/git.go`: delete lines 21-22, the comment and `type gitRunner = workspace.Git`, plus one adjacent blank line. The alias has no users anywhere in the repository (grep confirms). Keep the `workspace` import, because `ExecGit` still returns `workspace.Git`.
2. Run `gofmt -l internal/executor/local`, `go build ./...` and `make lint`. The `unused` finding for `gitRunner` should be gone.

### Network inputs
None.

### Test plan
- No new tests: this removes dead code and changes no behaviour.
- Run `go test ./internal/executor/...` and then `make test`. Both must pass.
- Failure case: if the build reports an unused `workspace` import, `ExecGit` was changed. It should not be.

### Risk
Low. Only an unreferenced, unexported alias is removed. No protected paths, public interfaces, migrations, security-sensitive code or concurrency are involved. Issues #1144 and #1131 touch `internal/executor/kube`, not this file.

### Size
S (about 3 changed lines). Files touched: `internal/executor/local/git.go`.
