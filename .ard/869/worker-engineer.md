---
role: engineer
status: done
attempt: 1
---
Moves the issue list and issue detail key handlers from literal key arms onto actions resolved through the key map registry, so a remapped key triggers the action and the old key no longer does. Input mode and the y/N prompts keep their fixed keys (`enter` cancels).

## Changes
- `internal/ui/keys.go`: issue detail arms dispatch on `m.act(keymap.ScreenIssueDetail, key)`.
- `internal/ui/issuelist.go`: `issueListKey` dispatches on `m.act(keymap.ScreenIssueList, key)`; search and filter-bar input stay fixed.
- `internal/ui/keys_remap_test.go`: remap tests for list sort/search/move/filters/hold toast, detail keys, plus the tests added this round.

## Testing
Ran `go test ./internal/ui ./internal/keymap`: pass, goldens unchanged. Lint was not rerun this round.

## Review findings
- keys_remap_test.go:443 (open test could not fail): fixed. Replaced it with TestRemapIssueDetailOpenAndPrompt: remapped `open` opens the job page and `enter` does not; remapped `confirm` confirms a hold prompt opened from detail and `enter` cancels it.
- keys_remap_test.go:344 (missing tests): fixed. Added TestIssueListEnterCancelsPrompt and TestRemapIssueListOpenAndEnter (remapped `open` opens the detail from the list, `enter` no longer does).
- issuelist.go:311 (footer hardcodes default keys): not changed. Low severity and outside this stage's handler scope; the footer should follow in a separate change.

## Open issues
- The issue list footer still shows default key names when keys are remapped.
