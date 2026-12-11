---
role: eng-review
status: done
attempt: 2
verdict: approve
findings:
  - file: "internal/ui/view.go"
    line: 358
    severity: low
    message: |
      The new help line pushes the last help row off the fixed-height help screen: the 120x40 golden loses the `awaiting-approval` row and the 200x60 golden loses a blank row.
      Content users could see before is now cut at 120x40. Consider shortening other help text so the full list still fits.
  - file: "internal/servecmd/issues.go"
    line: 309
    severity: low
    message: |
      `Replace` runs after two list calls, so an issue that another loop's search adds to the cache in between is dropped until the next tick. This is minor and self-correcting.
---
The earlier blocking footer finding is fixed (the hint now shows only in views 1 and 2) and the stale-tick race is closed with a `Start.After` check and a test. The change matches the plan and is tested, so I approve with two low notes.

## Checks
- Lint: I did not run `make lint`; I ran `go test` on the changed packages (ui, snapshot, servecmd, config), and all pass. The previous round found no lint issues on changed files.
- Diff coverage: the new loop, the cache `Replace` and `ReplaceClosed` methods, the `R` key, the toasts, the timeout, the stale-tick case and the config minimum all have tests. I did not compute per-line coverage.

## Previous findings
- internal/ui/view.go (footer advertises R in views where it is inert): resolved
- internal/ui/reload.go (running tick completes pending reload): resolved
- internal/servecmd/issues.go (Replace drops concurrently added issues): still present (low, self-correcting)
