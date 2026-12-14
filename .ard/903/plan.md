# Plan for #903

## Implementation

### Steps
1. `internal/keymap/keymap.go` (`buildActionTable`, near the `ScreenIssueDetail` rows ~line 119): add `sc(ScreenIssueDetail, "open_pr", "open the pull request in the browser", "O")` (new action). `approve` (`a`), `retry`, `hold`, `needs_human` and `open_browser` are already global actions (lines 84-88), so the detail page resolves them via `m.act(keymap.ScreenIssueDetail, key)`; confirm `a` resolves there. Keep the keymap tests (duplicate keys, config overrides, `ard config keys` output and any golden of it) green; update goldens if the new row shows.
2. `internal/ui/keys.go`, new helpers: `func issueClosed(s snapshot.Snapshot, n int) bool` = no `findOpen(s, n)` and no entry for `n` in `s.Queue` (the same rule as `closed := oi == nil && queued == nil` in `detail.go:281`); and `func (m *Model) refuseClosed(n int) bool` that toasts `#N is closed` (via `setToast`) and returns true when closed. Use it only where the issue is explicitly known to the snapshot as not open: for a number with no data at all, keep today's behaviour.
3. `internal/ui/keys.go`, `holdKey` (~line 334) and `retryKey` (~352): call `refuseClosed` first (after the `m.hold == nil || n <= 0` guard), so every view and the detail page refuse instead of offering to hold. Do this before the `findOpen` label scan.
4. `internal/ui/keys.go`, detail arm of `handleKey` (~line 168):
   - `open_browser`: replace `_ = m.open(...)` (line 188) with `if m.open != nil { m.openURL(m.detailIssue, IssueURL(m.Repo, m.detailIssue)) }`.
   - `open_pr` (new): PR number from the same logic as `detail.go:344-362` (open issue `PR`, closed cache `PR`, newest job PR in `detailJobList`, `fin.MergedPR`); factor that into a helper `func (m Model) detailPR(n int) int` and have `detail.go` use it. With none: toast `#N has no pull request`; else `m.openURL(pr, PRURL(m.Repo, pr))`. Do nothing when `m.open == nil`.
   - `approve` (new): `if m.approve == nil { break }`; refuse closed; search `m.snap.Queue` for the issue and set `m.confirmApprove = &q` (same code as line 286-296, extract a shared `approveKey(n int)`); when no plan waits toast `#N has no plan waiting for approval`.
   - `openURL` (keys.go:41): include the URL in the failure toast: `could not open the browser: <url>` (`Clean` the URL and the error is dropped from the text if long; truncate to the toast width as `setToast` does).
5. `internal/ui/help.go` (`detailHelp`, ~line 480-500): list `O` (PR) and `a` (approve, needs a waiting plan), say closed issues refuse these actions, and remove the text "there is no a (approve) here". Footer: the issue-detail footer builder (search `esc back` in `internal/ui`) gets `o/O browser` while staying within 80 columns; check what #901/#902 already changed first and adapt.
6. `docs/proposal.md` (command-center bullet, issue-detail help and footer text, and "`a`, `n`, `R`, `w`, `1`-`5` and `tab` do nothing"): add `O`, `a`, the closed-issue refusal (`#N is closed`) and the `could not open the browser: <url>` toast; `a` is no longer inert on the detail page.

### Network inputs
None.

### Test plan
Command: `go test ./internal/ui ./internal/keymap`, then `make lint test`. New table-driven tests in `internal/ui/detail_keys_test.go` (new) using fake `open`, `hold` and `approve` callbacks, no network. States: open, waiting (in `Queue`), failed (`ard:executor:failed`), closed (closed cache entry), and outside the cache window.
- `o` open: opener gets the issue URL; toast `opened #N in the browser`.
- `o` with a failing opener: toast `could not open the browser: <url>`; no panic.
- `O` with PR: opener gets the PR URL; `O` with no PR: toast `has no pull request`, opener not called; `O` on a closed issue with a PR opens it.
- `a` waiting: `confirmApprove` set, `y` runs the callback, `n` cancels; `a` open and not waiting: toast, no prompt; `a` closed: `#N is closed`; `m.approve == nil`: inert.
- `t` failed: release prompt on `ard:executor:failed`; `t` on open non-failed: `has not failed` toast; `t` closed: `#N is closed`.
- `h`, `H` open: hold prompt; release prompt when the label is set; closed: `#N is closed`, no prompt, callback never called.
- Controls off (`m.hold == nil`): keys do nothing.
- View 2/3/6 `h`/`H`/`t` on a closed issue (via `holdKey`/`retryKey`) now refuse.
- Keymap: `O` resolves to `open_pr` on `ScreenIssueDetail` only; a config override of `open_pr` works.
- Help text test: `detailHelp` lists `O` and `a`; update affected goldens and footer width test (80 columns).

### Risk
Low to medium. UI and key map only; no migration or concurrency. The key map is a user-facing config surface, so the `open_pr` name must stay stable. Check `merge.protected_paths` in `.ard/config.yaml` for `docs/proposal.md`. Overlap with #904 (`internal/keymap/keymap.go`, `internal/ui/detail.go`) and #872 (`internal/keymap`, `internal/ui`) means rebase conflicts.

### Size
M (about 200-300 changed lines with tests). Files: `internal/keymap/keymap.go`, `internal/keymap/keymap_test.go`, `internal/ui/keys.go`, `internal/ui/detail.go`, `internal/ui/help.go`, `internal/ui/detail_keys_test.go` (new), goldens if they change, `docs/proposal.md`.
