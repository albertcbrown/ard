# Plan for #1351

## Implementation

### Steps
1. `go.mod`: run `go get github.com/bmatcuk/doublestar/v4@v4.10.9` to change the pinned version from v4.10.7 to v4.10.9. This is the only direct requirement that changes.
2. `go.sum`: run `go mod tidy`, which replaces the two v4.10.7 lines with the v4.10.9 `h1:` and `/go.mod h1:` hashes. Take the hashes from the Go toolchain and the module proxy checksum database, and write none by hand.
3. Run `git diff --stat` and confirm only `go.mod` and `go.sum` changed. If `go mod tidy` touches other requirements, revert those lines so the change stays a single-module bump.
4. Run `make lint test`. The glob matcher is used in `internal/config/protected.go` and `internal/config/types.go`, and tested in `internal/config/protected_test.go`.

### Network inputs
Go module `github.com/bmatcuk/doublestar/v4`, fetched by the go tool through the module proxy.
- URL: https://proxy.golang.org/github.com/bmatcuk/doublestar/v4/@v/v4.10.9.zip
- Pinned version: v4.10.9
- Verification: the Go checksum database (https://sum.golang.org/lookup/github.com/bmatcuk/doublestar/v4@v4.10.9), which the go tool checks automatically.
- Landing path: the module cache, with the hashes recorded in `go.sum`.
- Provider: worker (engineer has network: true).

### Test plan
- Existing table tests in `internal/config/protected_test.go` (`go test ./internal/config/...`) must pass unchanged. They cover protected-path glob matching, including `**` patterns.
- Full suite: `make lint test`.
- Failure case: if a glob test regresses on v4.10.9, stop and report it. Do not change the patterns or the tests.
- No new tests are needed, because this is a patch bump with no API change.

### Risk
Low. This is a patch release of a direct dependency and the code does not change. The doublestar matcher decides `merge.protected_paths` in `.ard/config.yaml`, which is security-relevant, so the config tests must pass. Open issue 1295 also edits `go.mod` and `go.sum`, so one branch may need a rebase.

### Size
S, about 4 changed lines. Files: `go.mod`, `go.sum`.
