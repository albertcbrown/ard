---
role: engineer
status: done
attempt: 1
---
Refreshes the plan against current main: the detail page's `o` goes through `openURL`, a new `O` opens the PR, and `a` is added. Approve, retry and both hold toggles refuse on closed issues, including from the other views. Size M, risk low to medium.

## Open issues
- The issue names `internal/ui/keymap.go`; the key map is `internal/keymap/keymap.go`, and the plan uses that.
- #904 and #872 touch the same key map and detail files, so expect rebase conflicts.
- Closed means not open and not in the approval queue, the rule the detail page already uses; no part A data is needed.
