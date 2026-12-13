---
role: engineer
status: done
attempt: 1
---
Adds page-specific help for the Dashboard view: a new section list in internal/ui/help.go, a shorter footer ending in "? all keys", a table test that checks the help against the key handler, regenerated goldens, and an update to the key description in docs/proposal.md. Size M, risk low.

## Open issues
- Only the Next tick box handles the run key on the Dashboard, left/right move between boxes (not stages as in view 2), and reload and the "why" key do nothing here, so help says so and nothing is rebound.
- No filter key exists on the Dashboard yet, so the Filter group would be empty and the plan leaves it out until the filter work lands.
- Other open command-center help issues edit the same help function, so merge conflicts there are likely.
