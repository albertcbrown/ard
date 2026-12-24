---
role: engineer
status: done
attempt: 1
---
The command center now notices starter drift and offers a `U` action that proposes the `ard init --pr` update through the shared `initcmd` core and the effect layer.

## Changes
- internal/initcmd: shared `prepare`, `Plan` and `Propose`; `run` keeps its output.
- internal/keymap, snapshot, ui: `starter_update` key, `StarterView`, dashboard notice, confirm dialog, help and footers.
- internal/servecmd: drift watch state, update function, status comment once per drift set.
- docs/proposal.md, docs/site/keys.md: the new path and key.

## Testing
Ran `go test ./internal/servecmd ./internal/docscheck`. Added `TestClaimCommentOncePerSHA`, which calls `claimComment` directly for the same SHA twice.

## Review findings
- docs/proposal.md:567: fixed: removed the duplicated `--dry-run` sentence pair.
- internal/servecmd/starterupdate_test.go:107: fixed: direct `claimComment` dedup test added.
- internal/initcmd/upgrade.go:92 (permission pre-check): not changed: non-blocking; left for a follow-up.
- internal/initcmd/upgrade.go:157 (CreatePR failure test): not changed: non-blocking.
- internal/servecmd/starterdrift.go:904 (clear `proposed` on closed PR): not changed: non-blocking.

## Open issues
- The three non-blocking findings above remain open.
