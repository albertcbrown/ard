---
role: eng-review
status: done
attempt: 1
verdict: approve
findings:
  - file: "internal/ui/dashfocus.go"
    line: 221
    severity: info
    message: |
      When h, a and n are not wired, the view 1 footer shows only three keys plus `? all keys`, below the issue's "top 4-5 keys". It lists only keys that work, so no action is needed.
---
The change adds view 1 help and a footer that shows only working keys. It has key-consistency, width and golden tests, and it matches the issue's "done when" items. Approved.

## Checks
- Tests: `go test ./internal/ui/` passes.
- Lint: I did not rerun it. The previous round's `make lint` (`go vet`) showed only a parse error in an untouched testdata file.
- Diff coverage: not rerun. The footer, help and golden tests execute `dashFooter` and `dashHelp`.

## Previous findings
- internal/ui/dashfocus.go (footer shows fewer than 4 keys when h, a and n are unwired; info): still present, non-blocking. Its line moved to 221.
