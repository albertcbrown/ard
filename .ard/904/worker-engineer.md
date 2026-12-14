---
role: engineer
status: done
attempt: 1
---
Adds a Related panel to the issue detail page (blocked by, blocking, parent, sub-issues, PR) and a back stack, so enter on a related issue opens it and esc walks back. The related data is read lazily when a page opens and cached for two minutes, never per tick.

## Changes
- github: `Reader` gains `Blocking`, `ParentIssue` (nil on 404) and `SubIssues`; `IssueRef` gains `Title`. HTTP shares one paginated raw-request helper with `BlockedBy`. The fake gets `SetBlocking`/`SetParent`/`SetSubIssues` and call counters.
- snapshot: `ReplaceClosed` and `Remove` now keep blockers, so closed issues keep them (also exposed on `ClosedIssue`). New `Related`/`RelatedCache` (TTL 2 min, cap 50, open-first sort).
- servecmd: `relatedSource` reads the four lists through the reader, merges Blocking with edges derived from known blockers, keeps partial results with `Err`, and is wired through `uiSources` and `ui.WithRelated`.
- ui: Related panel, `backStack` replacing the one-level `back`, `openRelated`, focus keys, enter handling (issue pushes; PR and cross-repo open the browser), footer and help text. The panel is hidden when no source is wired and the snapshot has no blockers, to leave existing pages unchanged.
- keymap: new `panel_left`/`panel_right` actions for the issue page.
- docs/proposal.md: Related panel, back stack and lazy reads.
- Goldens: detail footers regenerated; new related goldens at 80 and 120 columns.

## Testing
`make lint` and `go test ./...` pass. Added tests: HTTP (blocking, sub-issues, parent 200/404/403), fake counters, closed blockers kept, cache TTL/cap/order, source TTL and failed-Blocking fallback, UI rows, states, focus, enter, back stack (A→B→C, A→B→A, restore, `j` replaces, empty stack), loader once per issue.

## Open issues
- Footer shows `left/right` (the keymap's key names), not arrows.
- The "snapshot tick makes no related calls" test is structural: the tick never touches `relatedSource`.
- Blocked-by fallback rows (no source or failed read) have no titles.
