---
role: engineer
status: done
attempt: 1
---
Refreshes the plan against main: one shared log viewport with an explicit autoscroll flag anchored to entry sequence numbers, used by the Log tab, job page and scanner page. It adds a new `log` key map scroll sub-mode, the indicator, a rendered-line cache, goldens, and updates to the configuration docs and proposal. Size L, risk medium because it replaces three scroll implementations and adds a user-visible config screen name.

## Open issues
- The scroll sub-mode is a new key map screen named `log`; maintainers may want to confirm the name, which is documented in docs/site/configuration.md.
- Open issues #941, #943 and #948 also edit internal/ui, internal/keymap/keymap.go or docs/proposal.md, so merge conflicts are possible.
