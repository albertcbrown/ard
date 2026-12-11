# Plan for #752

## Implementation

### Steps
1. `internal/servecmd/hold.go` `holdFn`: add a `case labels.ExecutorFailed:` that is release-only. `release=false` returns an error. On release call `fx.RemoveLabel(ctx, n, labels.ExecutorFailed)` (the effect layer: invariant 1, dry-run logs only), wrap the error with context, and return `retried #N; the next worker tick picks it up`, or `dry-run: would retry #N` when `fx.DryRun()`. When not dry-run call `wake("ui-retry", <loops>)`, the same debounced wake as the release path. Pick the loops from the issue's request label, or wake `"triage"` and `"workers"` as a fallback; check the wake names used in `internal/servecmd`. Reuses the existing injected `WithHold` function, so `servecmd/ui.go` needs no change.
2. `internal/ui/keys.go`: new `retryKey(n int)`. It does nothing when `m.hold == nil || n <= 0`. If `findOpen(m.snap, n)` has no `labels.ExecutorFailed`, `m.setToast("#N has not failed; nothing to retry")`. Otherwise set `m.confirmHold = &holdPrompt{Issue: n, Label: labels.ExecutorFailed, Release: true}`. Bind `t` in three places: the detail `switch` (`m.detailIssue`), `stageKey` in `stages.go` (`m.cardIssue()`, return true), and the main switch (`m.selectedIssue()`, covers the Dashboard Issues box via `dashKey`/`sel()` and view 5). Check `t` is unused in `dashKey` (dashfocus.go), `jobKey`, `scannerKey`, and in the #743/#744/#745 plans (f/F, /, R: no clash found; `t` is free today). The existing `confirmHold` handler already runs the `y` / any-other-key-cancels flow.
3. `internal/ui/view.go` `holdPromptLine`: add the `labels.ExecutorFailed` case: `Retry #N? ard clears executor-failed and the next worker tick picks it up. [y/N]`. The failure reason is left out: `snapshot.Snapshot` and `IssueView` carry no failure cause, and the UI must not call GitHub. A later change may add it via the `WithJobs` source (`jobpage.go`).
4. `internal/ui/model.go` `holdDoneMsg` handler: the failure toast verb for `labels.ExecutorFailed` is `retry`; the success toast shows the controller line unchanged. Also update the help text and footers in `view.go` (lines ~169-226, where `m.hold != nil` lists `h`/`H`) with `t retry`. If #743 has landed, put it in its view-2 `helpFor` section and key-map instead. Keep footers within 80 cells.
5. `docs/proposal.md`: in the command-center key description and in "Retries are explicit", add that `t` on a failed issue asks to confirm, and the controller removes `ard:executor:failed` through the effect layer, honouring dry-run.
6. Update goldens in `internal/ui/testdata` for changed help/footers (see how the existing goldens are regenerated in the test files).

### Network inputs
None.

### Test plan
Command: `make lint test`.
- `internal/servecmd/hold_test.go` `TestHoldFnRetry`: fake GitHub client, `holdFn(..., labels.ExecutorFailed, true)` removes `ard:executor:failed` and nothing else; dry-run removes nothing and returns a `dry-run:` line; `release=false` returns an error; a RemoveLabel error is returned and wrapped.
- `internal/ui/hold_test.go` `TestRetryKey`: `t` in view 2, view 1 (Issues box), view 5 and the detail page opens the prompt with a stub `hold` and a failed issue; `y` calls the stub with `(n, labels.ExecutorFailed, true)`; `n`/esc/other keys do not.
- `TestRetryKeyNotFailed`: an issue without the label gets a toast and no prompt; `m.hold == nil` and issue 0 do nothing.
- Prompt golden/render test for the prompt text in the list views and the detail page.
- Toast tests: success and error through `holdDoneMsg`.
- Help and footer goldens list `t`. No network anywhere.

### Risk
Low. UI plus one new case in an existing controller function. The label change goes through the effect layer; no protected paths, migrations or concurrency beyond the existing hold command. Conflicts with #743/#744/#745 in `view.go`, `stages.go` and `keys.go` are likely and the second PR to land must resolve them.

### Size
M. Files: `internal/servecmd/hold.go`, `internal/servecmd/hold_test.go`, `internal/ui/keys.go`, `stages.go`, `view.go`, `model.go`, `hold_test.go`, `internal/ui/testdata/*` goldens, `docs/proposal.md`.
