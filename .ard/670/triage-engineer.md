---
role: engineer
status: done
attempt: 1
---
Plans view 1, the dashboard grid, as a new pure renderer in `internal/ui` with wide, two-column and narrow layouts, status marks that never rely on colour alone, an ASCII fallback, j/k and enter handling, and six goldens. Size L (mostly golden files), risk low to medium.

## Open issues
- `viewNames` in `internal/ui/model.go` lists Stages first and Dashboard fifth, but this issue calls the dashboard view 1; the plan renames the list to match the epic's numbering and a maintainer should confirm.
- `enter` here only expands the in-view detail panel; the full-detail view belongs to another slice.
- Keys `W`, `/` and `l` are shown as hints only, since the acceptance criteria require only j/k and enter.
