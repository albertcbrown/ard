---
role: engineer
status: done
attempt: 1
---
Adds a `t` key in the command center that retries a failed issue. After a y/N prompt, the controller removes `ard:executor:failed` through the effect layer (dry-run honoured), so the next worker tick picks the issue up.

## Changes
- `internal/servecmd/hold.go`: `holdFn` gets a release-only `ard:executor:failed` case (`retryFailed`). It removes the label via the effect layer, returns a `dry-run:` line in dry-run, errors on hold, and otherwise wakes triage and workers.
- `internal/ui/keys.go`, `stages.go`: new `retryKey`, bound to `t` on the detail page, view 2 cards and the main list keys (views 1, 3, 5). On an issue that has not failed it only shows a toast.
- `internal/ui/view.go`, `model.go`: retry prompt text, `t retry` in footers and help, and a `retry #N failed: ...` toast.
- `docs/proposal.md`: the key and "Retries are explicit" mention `t`.
- Help goldens regenerated.

## Testing
`make lint test` passes. Added `TestHoldFnRetry` and `TestHoldFnRetryDryRun` (fake GitHub client), and `TestRetryKey`, `TestRetryKeyView2AndDetail`, `TestRetryKeyNotFailed` and `TestRetryToasts` (prompt rendering, confirm and cancel, toasts). No network.

## Open issues
- The prompt leaves out the last failure reason: the snapshot carries none and the UI must not call GitHub.
- View 5 shares the main-switch binding but has no dedicated test.
- #743 has not landed; whichever PR lands second must merge the help and footer changes in `view.go`, `stages.go` and `keys.go`.
