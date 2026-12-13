# Plan for #903

## Implementation

### Steps
1. `internal/keymap/keymap.go` (`buildActionTable`): add `sc(ScreenIssueDetail, "open_pr", "open the pull request in the browser", "O")` (new action). `approve` (`a`), `retry`, `hold`, `needs_human` and `open_browser` are already global actions, so the detail screen resolves them through `m.act(keymap.ScreenIssueDetail, key)`. Check the keymap's own duplicate-key and config-override tests still pass with the new row.
2. `internal/ui/keys.go`, new helper `func (m *Model) issueClosed(n int) bool`: true when `m.snap.ClosedIssue(n)` is found, or when `findOpen(m.snap, n) == nil` and the issue is not in the open set (use the snapshot's open lookup and `OutsideWindow`). New helper `func (m *Model) refuseClosed(n int) bool`: toasts `#N is closed` and returns true when closed.
3. `internal/ui/keys.go`, detail arm of `handleKey` (~line 145): replace the direct `m.open(...)` call in `open_browser` with `if m.open != nil { m.openURL(n, IssueURL(m.Repo, n)) }`, so failures toast `could not open the browser: <url>` (extend `openURL`'s error toast so it includes the URL; keep `Clean`). Add `open_pr`: toast `#N has no pull request` when there is none, else `m.openURL(pr, PRURL(m.Repo, pr))`. PR number is `OpenIssue.PR`; for closed issues use the newest job PR in the snapshot's finished list or `ClosedIssue` if part A has added a PR field (do not wait on #901; toast "no pull request" otherwise).
4. `internal/ui/keys.go`, detail arm: call `refuseClosed` first for `needs_human`, `hold`, `retry` and the new `approve` arm. `approve`: reuse the view-2 logic (search `m.snap.Queue` for the issue, set `m.confirmApprove`); when no plan waits toast `#N has no plan waiting for approval`; when `m.approve == nil` do nothing. `retry` on an issue without `ard:executor:failed` already toasts (`retryKey`); keep it. Also make `holdKey`/`retryKey` themselves refuse a closed issue so view 2/3/6 paths do not offer a hold either.
5. `internal/ui/help.go` `detailHelp`: list `O` (PR), `a` (approve, needs a waiting plan), say closed issues refuse actions, and drop the "no a (approve) here" and "Every other key ... a" text. Update the detail footer in `internal/ui/detail.go` or the footer builder if it names the keys (`o/O browser`), staying within 80 columns. Expect rebase friction with #871, #901, #902.
6. `docs/proposal.md`: in the issue-detail text of the command center bullet (the help/footer list: "`o`, `esc`, `h`, `H`, `t`") add `O`, `a`, the closed refusal and the openURL failure toast; remove "`a` ... do nothing" for the detail page.

### Network inputs
None.

### Test plan
Run `make lint test` (targeted: `go test ./internal/ui ./internal/keymap`). New table-driven tests in `internal/ui/detail_test.go` (or a new `detail_keys_test.go`), no network, fake `open`, `hold` and `approve` callbacks:
- `o` open issue: opener gets the issue URL; toast `opened #N in the browser`.
- `o` with failing opener: toast `could not open the browser: ...` containing the URL.
- `O` with PR: opener gets the PR URL; `O` without PR: toast, opener not called.
- `a` waiting (issue in `Queue`): prompt set; `y` runs callback; `n` cancels. `a` open but not waiting: toast, no prompt. `a` failed state: toast.
- `t` failed: release prompt for `ard:executor:failed`; `t` on open non-failed: toast `has not failed`.
- `h`, `H` on open issue: hold prompt, and release prompt when the label is set.
- Each of `a`, `t`, `h`, `H`, in a closed issue (closed cache entry): toast `#N is closed`, no prompt, callback never called.
- Controls off (`m.hold == nil`): keys do nothing, no panic.
- Keymap: `O` resolves to `open_pr` on `ScreenIssueDetail` only; existing keymap tests green.
- Help golden or text test: `detailHelp` lists `O` and `a`. Update any existing golden that shows the detail help or footer (`go test -update` if the repo has one; check `detail_test.go`).

### Risk
Low to medium. UI-only change, no migration, no protected paths expected (check `merge.protected_paths` in `.ard/config.yaml`; `docs/proposal.md` may be listed). Keymap is a public config surface (user overrides), so the new `open_pr` name must be stable. Likely merge conflicts with #901, #902 and #871 in `internal/ui`.

### Size
M. Files: `internal/keymap/keymap.go`, `internal/ui/keys.go`, `internal/ui/help.go`, `internal/ui/detail.go` (footer only, if needed), `internal/ui/detail_test.go`, `internal/keymap/keymap_test.go`, `docs/proposal.md`, and goldens if help changes.
