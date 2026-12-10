---
role: engineer
status: done
attempt: 1
---
Reworks the issue detail page: description panel with scrolling, ard labels first, a newest-first job table with start, duration and cost and a selectable row, and the issue link. This round resolves the merge with main.

## Changes
- internal/snapshot, internal/servecmd: issue Body carried from cache to OpenIssue; TimelineEntry gets StartedAt and Duration.
- internal/ui: detail page layout, scroll and job selection keys, golden files and tests.

## Testing
Ran go test for internal/ui, internal/servecmd and internal/snapshot after the merge; all pass. I did not rerun the full make lint test.

## Conflicts
- internal/ui/view.go: the detail footer. Main added `h needs-human` and `H hold`, and the branch added `↑/↓ job` and `pgup/pgdn text`. I kept both sets of keys in the hold footer.

## Open issues
None.
