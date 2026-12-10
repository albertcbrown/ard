---
role: engineer
status: done
attempt: 1
---
Adds a confirmed `H` key that toggles `ard:hold` on the issue only, by generalising #712's injected label function to take the label. View 2 moves to arrow-only stage movement with `h` for needs-human. Size M, risk low.

## Open issues
- The issue detail page from #718 has not landed, so this plan covers the list views and the drill-in only.
- The running-job toast is decided in `internal/ui` from the snapshot, since servecmd has no snapshot access; the worker should confirm the worker stage constant.
