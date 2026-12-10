---
role: eng-review
status: done
attempt: 1
verdict: approve
findings:
  - file: "internal/ui/view.go"
    severity: low
    message: |
      The new `c` help row is cut with an ellipsis at 80 columns ("... esc/c close" becomes "es…").
      Every help row is now on screen, but the new row loses its tail at the smallest size. Shortening the text would fix it.
---
All three findings from the previous round are fixed, and the change matches the plan and the issue. The only remaining note is cosmetic. Approved.

## Checks
- Lint: `gofmt -l` and `go vet` on `internal/ui`, `internal/snapshot` and `internal/servecmd` report nothing. I did not rerun `make lint`, because last round it failed only on an untouched testdata file.
- Tests: `go test ./internal/snapshot ./internal/ui ./internal/servecmd` passes.
- Diff coverage: not rerun. The new tests cover the scroll clamp (`TestConfigScrollClamped`), Docker-mode role host flags (`TestConfigViewDockerRoleHost`) and the secret-free config.

## Previous findings
- internal/ui/keys.go (unbounded `cfgTop`): resolved. The key handler now clamps with `cfgMaxTop()`, and `TestConfigScrollClamped` covers it.
- internal/ui/view.go (help rows pushed off screen): resolved. The two view rows were merged, so every row, including `r  ctrl+l`, is visible again.
- internal/snapshot/config.go (Docker-mode role host flag untested): resolved. `TestConfigViewDockerRoleHost` was added.
