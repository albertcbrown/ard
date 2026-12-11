---
role: eng-review
status: done
attempt: 1
verdict: changes
findings:
  - file: "internal/ui/view.go"
    line: 207
    severity: medium
    blocking: true
    message: |
      The view 3 footer advertises `R reload`, but `R` only works in views 1 and 2 (internal/ui/keys.go:148).
      In view 3 the key is ignored, so the hint is false. The default footer at line 144 is also used by views 4 and 5, where `R` is likewise inert.
      Show the hint only in views 1 and 2 (and in help, which already says "views 1 and 2"), or allow `R` in every view. The issue asked for views 1 and 2 only.
  - file: "internal/ui/reload.go"
    line: 825
    severity: medium
    message: |
      A tick of the issues loop that was already running when `R` was pressed, and ends after the press, completes the pending reload.
      It listed GitHub before the press, so the toast reports stale counts and `already refreshing` stops covering the extra tick the controller runs.
      The window is small (the issues tick is short). Fixing it needs the tick's start time: require `t.Start.After(p.At)` if TickView has a start field.
  - file: "internal/servecmd/issues.go"
    line: 323
    severity: low
    message: |
      `Replace` runs after two list calls, so an issue that the other loops' searches add to the cache in between is dropped until the next tick.
      This is minor and self-correcting. Also `ReplaceClosed`'s result has no reader yet (#744), which is fine for this slice.
---
The issues loop, the `intervals.issues` config, the cache replace methods and the `R` key match the plan and are tested. One blocking finding: the view 3 footer advertises `R`, which does nothing there (views 4 and 5 show it in the default footer too).

## Checks
- Lint: `make lint` runs `go vet ./...` and `gofmt -l .`. I ran `go vet ./internal/...` and `gofmt -l internal`. The only output is a parse error in `internal/roles/testdata/docs/skips/src/_x.go`, a testdata file the change did not touch.
- Tests with coverage: `go test -cover` on servecmd (82.6%), snapshot (94.1%), ui (92.6%) and config (90.5%) all pass. I did not compute per-line diff coverage. The new loop, cache methods, reload key, done/failure toasts, timeout and config minimum all have tests.
