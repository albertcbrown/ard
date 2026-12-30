---
role: engineer
status: done
attempt: 1
---
Makes the starter update dialog say plainly how to apply the update (apply line at top and bottom, only esc/n/q cancel), binds `U` on the config screen with its help and hint, and adds a test that every screen binding appears in that screen's help.

## Changes
- keymap, keys, view, starter, config, help: `starter_update` on the config screen; the dialog opens over config; wording says "apply"; a stray key toasts "press y to apply or esc to cancel"; after `y` the result says to merge the PR.
- config screen: shows the drift summary, and now draws status and toast in its bottom border.
- Dialog footer: shows the stray-key toast while it is live.
- starter.go: the "Merge it to apply" sentence is added only when a PR was opened.
- internal/ui/helpcomplete_test.go: matches `{action}` tokens in the unexpanded help rows (not bare keys in prose), now covers the scanner page; `{paging}` counts for page_up/page_down.
- help.go: fixed two gaps the stricter test found (master-detail `follow`, job page move keys).
- Docs and goldens: command-center.md, keys.md, dialog and config goldens; job help goldens updated for the move-key row.

## Testing
`go test ./internal/... ` passes (ui, keymap, servecmd). Added render-level tests for the dialog toast and the config toast/status, and a test that no-PR results get no merge suffix. Help goldens regenerated with -update (job help move row only).

## Review findings
- internal/ui/view.go (config toasts): fixed, config bottom border shows status and toast.
- internal/ui/starter.go:164 (dialog toast): fixed, `starterFooter` shows the live toast; tested through Render.
- internal/ui/helpcomplete_test.go:231 (bare key match): fixed, matches tokens only.
- internal/ui/helpcomplete_test.go:204 (scanner page): fixed, scanner added. The log scope has no help page of its own; its actions are checked via the screens that embed them.
- internal/ui/starter.go:188 (suffix without PR): fixed, only added for lines starting "opened PR".
- internal/ui/config.go:136 (edited file names): not changed, the snapshot carries counts only.

## Open issues
None.
