---
role: eng-review
status: done
attempt: 1
verdict: approve
findings:
  - file: "internal/servecmd/serve.go"
    line: 478
    severity: low
    blocking: false
    message: |
      The wiring from config to the pane (`cfg.UI.OperatorOn()`, `cfg.OperatorPersona` into `operatorOpts`, then `WithOperator` or `WithOperatorOff`) has no test.
      The tests only pass `operatorOpts{}`, so `runWithUI` never takes the `On` branch. A small test that runs `runWithUI` with `On: true` and `On: false` and checks the model would cover it.
  - file: "internal/ui/operator.go"
    line: 1018
    severity: info
    blocking: false
    message: |
      The ask was a first-run hint when `.ard/agents/main` is missing. The persona is read only from the loaded config tree, so a roles_repo-only persona is not seen. `SharedSourcePaths` leaves the agents path out on purpose, and the comment in source.go says so. No action needed.
---
The change matches the issue and plan. The dock, `z`, `:` and `esc`, the `ui.operator` switch, help and footer hints, the docs and the goldens at 80x24, 120x40, 160x40 and the 80x16 collapse are all present. The tests I ran pass. Approved; the only gap is one small untested wiring path.

## Checks
- Lint: `make lint` printed `go vet ./...` and then began downloading tool dependencies. I did not see it finish. Separately, `go build ./...` and `go vet` on `internal/ui`, `internal/config` and `internal/servecmd` were clean. `gofmt -l internal` flagged only `internal/roles/testdata/docs/skips/src/_x.go`, a deliberately malformed fixture the change does not touch.
- Tests: `go test` passes for ui, config, committer, keymap, servecmd, configsrc, initcmd, starterdrift, configcmd and gitx. The last five cover the other users of `config.SourcePaths()`, which now includes `.ard/agents`.
- Diff coverage: no coverage profile was run. By reading, the new operator.go paths (focus, zoom, paste, resize collapse, off, remap, ascii, footer hint, help) each have a test in operator_test.go. The one exception is the serve.go wiring noted above.
