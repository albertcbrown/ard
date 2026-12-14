---
role: engineer
status: done
attempt: 1
---
The issue detail page now opens the issue with `o` and the pull request with `O` through `openURL`, so a failed open toasts `could not open the browser: <url>`. It also handles `a` (approve), and approve, retry, `h` and `H` refuse with `#N is closed` on closed issues.

## Changes
- `internal/keymap/keymap.go`: new `open_pr` action (`O`) on the issue detail screen.
- `internal/ui/keys.go`: `issueClosed`, `refuseClosed` and a shared `approveKey`; `holdKey` and `retryKey` refuse closed issues, so the lists refuse too. The detail arm gets `approve`, `open_pr`, and `open_browser` through `openURL`. The failure toast names the URL.
- `internal/ui/detail.go`: the PR lookup moved into `detailPR`, used by the page and by `O`.
- `internal/ui/help.go`, `view.go`: help lists `O` and `a`; the footer shows `o/O browser`.
- `docs/proposal.md`: issue detail bullet updated.
- Tests: new `detail_keys_test.go`; `help_test.go` adjusted; detail and help goldens regenerated (footer and help rows).

## Testing
Ran `go test ./internal/...` (all pass) and `go vet` on ui and keymap. `make lint test` timed out here, and a testdata file under `internal/roles` is intentionally invalid Go. New tests cover `o`, `O` (PR, no PR, closed with a PR), the failing opener, and `a`, `t`, `h`, `H` in open, waiting, failed and closed states, plus controls off and the approve confirmation.

## Open issues
- A closed issue is one the snapshot knows as closed (closed cache, closed list entry or finish record) and that is not open or queued. A number with no data keeps the old behaviour.
- The footer for the detail page drops the `j/k blocked` hint to make room for `o/O browser`; `?` still lists `j`/`k`.
- The issue names `internal/ui/keymap.go`; the key map is `internal/keymap/keymap.go`, which I changed.
