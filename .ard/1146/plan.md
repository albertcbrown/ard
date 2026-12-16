# Plan for #1146

## Implementation

### Steps
1. In `internal/committer/code_test.go` line 56 (the "cf dropped" case in the table test), replace the raw U+200B inside the `title:` string (between `a` and `b`) with the six-character Go escape backslash, `u`, `2`, `0`, `0`, `b`, and the raw U+202E inside the `body:` string (between `c` and `d`) with backslash, `u`, `2`, `0`, `2`, `e`. Resulting literals: title `"a\u200bb"`, body `"c\u202ed\x07e"`. Both characters are invisible, so escape each; the runtime bytes stay identical and the finding clears. Change nothing else, including the expected string on line 57.
2. Confirm no other invisible format characters remain in `internal/committer/*.go` (a search for U+200B-200F, U+202A-202E, U+2060-2064 and U+FEFF found only line 56).

### Network inputs
None.

### Test plan
- Existing case "cf dropped" (`internal/committer/code_test.go`): title `a​b`, body `c‮d\x07e`; expected message unchanged, so the test still passes. This shows the input is byte-identical.
- Run `go test ./internal/committer/` and then `make lint test`; staticcheck must no longer report ST1018 for this file.
- Edge case: run `git diff` and check that only line 56 changed.

### Risk
Low. This is a test-only literal rewrite with identical runtime values. It touches no protected paths, public interfaces, migrations or concurrency.

### Size
S (about 1 changed line). Files touched: `internal/committer/code_test.go`.
