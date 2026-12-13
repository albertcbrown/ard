---
role: engineer
status: done
attempt: 1
---
Routes the detail page's `o` through `openURL`, adds `O` for the PR and an approve arm, and makes approve, retry and the two hold toggles refuse on closed issues. It also registers `O` in `internal/keymap/keymap.go` and updates help and the proposal. Size M, risk low to medium.

## Open issues
- The issue names `internal/ui/keymap.go`, but the key map is `internal/keymap/keymap.go`; the plan uses that file.
- The PR number for closed issues depends on data part A (#901 area); the plan toasts "no pull request" when none is found rather than waiting.
- Help and footer text will conflict with #871, #901 and #902 on rebase.
