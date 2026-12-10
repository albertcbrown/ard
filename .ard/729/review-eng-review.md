---
role: eng-review
status: done
attempt: 1
verdict: changes
findings:
  - file: "internal/ui/keys.go"
    line: 46
    severity: medium
    blocking: true
    message: |
      The config scroll offset `cfgTop` grows without a bound on every `j`, and nothing clamps it in the model.
      The comment says "renderConfig clamps", but renderConfig only clamps its local copy. After 100 presses of `j` at the bottom, `k` needs 100 presses before the view moves. Render also cannot change the model, because it takes it by value.
      Clamp in the key handler. For example, store the row count and the visible height, or clamp in Update when the size or snapshot is known. The TestConfigScrolls test only passes because it presses `k` 40 times after 30 `j` presses. Add a case that presses `j` far past the end and then `k` once.
  - file: "internal/ui/view.go"
    line: 290
    severity: medium
    message: |
      The new `c` help row pushes the last help rows off the non-scrolling help screen.
      At 80x24 the `r  ctrl+l` row is now cut, and at 120x40 the final glossary line (reviews-stale) is cut. You can see this in the changed `*-help.golden` files, where lines were removed. The help screen therefore documents fewer keys than before at the smallest size.
      Make the help rows fit (shorten the new row or drop a blank line), or make help scrollable.
  - file: "internal/snapshot/config.go"
    line: 416
    severity: low
    message: |
      The role `Host` flag is computed as `cfg.Executor != "k8s" && r.Dockerfile == "" && (c.ExecutorMode == ModeHost || !r.ReadsUntrusted())`.
      The `ReadsUntrusted` exception for Docker mode is not covered by a test. TestConfigViewFromResolved only runs in host mode. Add a Docker-mode case.
  - file: ".ard-input/729/diff.patch"
    severity: info
    message: |
      The plan and issue are met otherwise. NeedsYou no longer holds host-untrusted, snapshot.Config carries HostUntrusted and the reach text, the header badge shows only in host mode, `c` toggles the screen in every view and the detail view, and a planted-token test exists. docs/proposal.md is updated, and the `ui` package does not import config or executor.
---
The feature matches the issue and its tests pass. Two real UI problems need fixing: the config scroll offset is never clamped, and the extra help row pushes help content off the screen at small sizes.

## Checks
- Lint: `make lint` (go vet plus gofmt) fails on `internal/roles/testdata/docs/skips/src/_x.go`, a testdata file this change does not touch, so I treated it as pre-existing. It reports nothing on the changed files.
- Tests: `go test -cover ./internal/snapshot ./internal/ui ./internal/servecmd` passes (93.6%, 93.2% and 82.8% coverage).
- Diff coverage: the new config.go, configinfo.go and ui/config.go functions are mostly covered. `buildRevision`, `splitImage` (partly), `onOff` and `cfgDur` have small uncovered branches.
