---
role: engineer
status: done
attempt: 1
---
Makes the help screens, footers, prompts and key-naming toasts in internal/ui read the effective key map, keeping default output byte-identical so existing goldens stay unchanged. The plan has six steps and tests for remapped repo and local configs, footer widths and defaults. Size L, risk medium because of golden churn.

## Open issues
- Open issues 901, 902 and 903 also edit help.go, keys.go, detail.go and jobpage.go, so expect conflicts for whichever lands second.
- Several footers (dashboard, calm, agents, job and scanner pages) already use the key map; the plan only covers the remaining literals.
- Docs changes (step 6) may belong to the next stage; the worker should check before editing.
