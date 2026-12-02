# Plan for #538

## Implementation

### Steps
1. `internal/github/query/query.go`, line 15: add a doc comment directly above `const (` that starts with the name of the first constant, for example `// TypeAny, TypeIssue and TypePR are the values of Type: TypeAny adds no is: qualifier, TypeIssue adds is:issue and TypePR adds is:pr.` A comment on the block documents every name in it. No code changes. The build is unaffected.

### Network inputs
None.

### Test plan
- No new test: the change is a comment only.
- Run `make lint test`; both must pass.
- Check that `go doc ./internal/github/query` shows the comment, and that the docs scanner no longer reports TypeAny.

### Risk
Low. It is a comment only. It touches no protected path, public behaviour, migration or concurrency.

### Size
S. One file is touched: `internal/github/query/query.go`, about 2 lines.
