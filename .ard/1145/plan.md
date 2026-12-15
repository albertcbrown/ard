# Plan for #1145

## Implementation

### Steps
1. `internal/closeout/comment_test.go` line 155: in the `"mention"` table case, change the third string from `"hi @<raw U+200B>user"` to `"hi @\u200buser"`. The raw character is invisible, so the escape keeps the value the same and clears ST1018.
2. `internal/closeout/review_test.go` line 471: change `Whole file @<raw U+200B>bob\n\n` to `Whole file @\u200bbob\n\n`. Keep the rest of the literal as it is.
3. Run `grep -n $'\u200b' internal/closeout/*.go` (or `rg '\x{200B}'`). Raw U+200B should no longer appear in these two files. Production code is not touched.

### Network inputs
None.

### Test plan
- Existing `TestMention`-style case "mention" in `comment_test.go` (input `hi @user`, expected `hi @\u200buser`) and the review rendering test around `review_test.go:471` must pass unchanged, because the string values are identical.
- Command: `go test ./internal/closeout/...`, then `make lint test`.
- Edge case: confirm with `git diff` that only the invisible character was replaced and the lines are otherwise identical.

### Risk
Low. Two test-only literals change, and the string values are byte-identical. No protected paths, public interfaces or concurrency are involved.

### Size
S (about 2 changed lines). Files: `internal/closeout/comment_test.go`, `internal/closeout/review_test.go`.
