# Plan for #490

## Implementation

### Steps
1. `internal/config/types.go` (~line 20): add a comment directly above `const (` containing `KindScanner`, `KindTriage`, `KindWorker`, `KindReviewer`, starting with the first name, e.g. `// KindScanner, KindTriage, KindWorker and KindReviewer are the role kinds; each names a directory under .ard/ (see kindDir).` Reason: the scanner wants a doc comment on the block.
2. `internal/config/types.go` (~line 86): add a comment above the const block with `RoutePending`, `RouteNone`, `RouteNeedsHuman`, starting with `RoutePending`, e.g. `// RoutePending, RouteNone and RouteNeedsHuman are the values a scanner's route can take: send issues to the pending queue, to no one, or straight to a human.` Check the wording against how Route is used in the package before finalising.
3. Run `gofmt -l internal/config` and `make lint test`.

### Network inputs
None.

### Test plan
Comment-only change; no new tests. Run `make lint test`; existing tests in internal/config must still pass. Confirm the docs scanner no longer reports both findings.

### Risk
Low: comments only, no behaviour change; the file is not in merge.protected_paths.

### Size
S: `internal/config/types.go`, about 4 changed lines.
