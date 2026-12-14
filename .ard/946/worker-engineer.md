---
role: engineer
status: done
attempt: 1
---
Adds an operator-facing page, "Labels and issue states", covering the label catalogue, Blocked by dependencies, the status words and row marks, and how a human moves an issue on. Every claim was checked against the label package, the snapshot status mapping, the UI and the proposal.

## Changes
- docs/site/labels.md (new): label catalogue including `ard:waiting` and `ard:p0`-`ard:p3`; Blocked by; status words in code precedence; row marks; approve, retry, needs-human and hold.
- mkdocs.yml: nav entry.
- command-center.md, keys.md, operations.md, troubleshooting.md, roles/workers.md: one link each to the new page.

## Testing
`go test ./internal/docscheck` passes. `mkdocs` is not installed here, so `mkdocs build --strict` was not run; links were checked by hand. I did not run the full `make test`, since only docs changed.

## Open issues
- Audit differences: status words are listed in the code's precedence order (running, failed, needs-you, held, waiting, pending), not the command-center list order. In the UI `h` toggles `ard:needs-human` and `H` toggles `ard:hold`.
- Row marks exist on the stage board and Calm view (not the issue list); the page says so.
