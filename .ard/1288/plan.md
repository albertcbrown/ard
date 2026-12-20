# Plan for #1288

## Implementation

### Steps
1. Edit `internal/executor/workspace/entries_test.go` (existing, `//go:build unix`, package `workspace`). Add three table-driven tests that call the helpers in `internal/executor/workspace/entries.go` by name. Add no production code. Use the standard `testing` package and `t.Run`.
   - `TestIsULID`: `IsULID(s string) bool`. Reason: the scanner reports that no test calls it.
   - `TestJobSuffix`: `JobSuffix(rest string) bool`.
   - `TestOwnEntry`: `OwnEntry(name, id string) bool`.
2. Place the new tests next to `TestEntryJobID`. Issue #1289 covers the same package and may edit the same file, so keep the new tests in one contiguous block to make a rebase easy.
3. Run `go test ./internal/executor/workspace/`, then `make lint test`.

### Network inputs
None.

### Test plan
File: `internal/executor/workspace/entries_test.go`. Test command: `go test ./internal/executor/workspace/`, then `make lint test`.

`TestIsULID`:

| Input | Expected |
|---|---|
| `01M83ZSXRK7C28932RRA96PGNE` | true |
| lowercase form of the same ID (the Crockford alphabet includes lowercase) | true |
| `""` | false |
| 25 characters | false |
| 27 characters | false |
| 26 characters containing `U` (not in the alphabet) | false |
| 26 characters containing `-` | false |

`TestJobSuffix`:

| Input | Expected |
|---|---|
| `.home` | true |
| `t1` | true |
| `f12` | true |
| `t1.home` | true |
| `f2.home` | true |
| `""` | false |
| `t` | false |
| `t.home` | false |
| `x1` | false |
| `t1x` | false |
| `1` | false |
| `.homex` | false |
| `t1.home.home` | false |

`TestOwnEntry`:

| name | id | Expected |
|---|---|---|
| `id` | `id` | true |
| `id.home` | `id` | true |
| `idt1` | `id` | true |
| `idf2.home` | `id` | true |
| `idX` | `id` | false |
| `idx1` | `id` | false |
| a name that does not start with the id | `id` | false |
| anything | `""` | false |
| a short non-ULID id, for example `abc` / `abct3` | `abc` | true |

Use a real ULID for `id` in the first rows. Edge case: a name shorter than the id must return false, not panic.

### Risk
Low. The change is tests only, with no production, public-interface, migration, security or concurrency impact. No protected paths are touched. The main hazard is a merge conflict with #1289 in the same test file.

### Size
S (about 80 changed lines). File touched: `internal/executor/workspace/entries_test.go`.
