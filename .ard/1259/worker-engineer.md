---
role: engineer
status: done
attempt: 1
---
Adds a remappable dashboard action `full_log` (default `l`) that opens the controller log (serve.log) in the shared log viewer. The Recent events hint now follows the effective key and is hidden without a log path or key.

## Changes
- internal/keymap: new `full_log` dashboard action.
- internal/ui/ctllog.go (new): tail reader (last 1 MiB), page, tick refresh, hint builder; model, keys, view, dashboard and help wiring.
- docs: keys.md, command-center.md, proposal.md.
- internal/ui/ctllog_test.go (new) and keymap/keyliterals tests.

## Testing
Ran `go test ./internal/ui ./internal/keymap ./internal/docscheck`; all pass, gofmt clean.

## Review findings
- ctllog_test.go (unbound hint): fixed: the key map cannot unbind an action (empty list is rejected), so the empty-label branch was split into `hintFor` and tested directly, plus the no-path title at three widths.
- ctllog.go (tick refresh): fixed: new test changes the injected `readLog`, sends a tick and checks the new line shows.
- ctllog_test.go (wrap, scroll): fixed: new test covers `w`, page up/down, `G`, the mark toast, help and quit.
- ctllog.go (`ctlScrollBy`): fixed: removed the dead code.
- dashboard-help golden: not changed: the extra help row is expected.

## Open issues
None.
