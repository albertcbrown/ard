---
role: engineer
status: done
attempt: 1
---
Adds the shared command-center frame, a five-view switcher (1-5, tab/shift+tab, default 3), the `r`/`ctrl+l` redraw keys, full-screen help, a `Running used/max` heading, version display and a `fit` step that makes every frame exactly h rows of at most w cells.

## Changes
- `internal/ui`: model fields (`view`, `version`, `sized`), key handling, `fit`, frame, Running heading and help rendering, plus goldens and tests.
- `internal/cli`, `internal/servecmd`: `ServeOpts.Version` is passed through `runWithUI` to `ui.New`.
- `docs/proposal.md`: command-center paragraph updated.

## Testing
The reviewer ran `go test ./internal/ui ./internal/cli ./internal/servecmd`, which passed. This round I only moved a doc comment, and `go build ./internal/ui` and gofmt are clean. I did not rerun the full test suite.

## Review findings
- `internal/ui/model.go:86`: fixed. The `New` doc comment is back above `New`, and `viewNames` has its own comment.

## Open issues
None.
