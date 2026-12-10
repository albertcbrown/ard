---
role: engineer
status: done
attempt: 1
---
Plans the shared frame, the pad-and-truncate fit step, the view switcher, the redraw key, full-screen help, the Running used/max heading and the version plumbing for the `ard serve` UI, with golden, shrink, key and heading tests plus a docs update. Size L, risk low to medium.

## Open issues
- `resolveVersion` already feeds the CLI app version, so the version reaches `ui.New` through a new `Version` field on `ServeOpts` and `runWithUI`. `cmd/ard/main.go` itself needs no change.
- The five view names come from the parent issue's requirements, which the worker should read. Help lists only keys that exist today plus the new view and redraw keys.
- The exact snapshot field that marks "no pool yet" needs checking in `internal/snapshot` when implementing the `-/-` case.
