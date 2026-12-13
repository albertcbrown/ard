---
role: engineer
status: needs-human
attempt: 1
---
No plan was written. The key-name table this stage must implement and test (rows, case rules, the shift+h hint) exists only in the body of the parent design issue 795, and neither the repository nor this issue contains it. I may not fetch it from GitHub, and the worker could not test "every key-table row" without it.

## Open issues
- A maintainer should paste the key-name table, the enter/esc rules and the can't-unbind list into this issue (or commit them to a docs file), then re-apply the triage label. After that the change is size M and risk low: a new internal/ui/keymap.go and keymap_test.go, no handler, config or golden changes.
- The action list is already readable from the handlers: internal/ui/keys.go handleKey (global, dashboard, timeline, detail, config screen, help), issuelist.go, jobpage.go, scannerpage.go, stages.go, dashfocus.go and logtab.go. Defaults would be copied from those case arms. Some arms are context-dependent, for example enter and j/k in view 2 versus 6, and h/H/t/a in the detail page versus the lists. A maintainer should say whether those split into separate per-screen actions.
- The per-user file decision in the issue (config.local.yaml) belongs to stage 2 and does not affect this stage's registry.
