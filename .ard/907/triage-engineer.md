---
role: engineer
status: done
attempt: 1
---
Plans one shared log viewport with an explicit autoscroll flag anchored to entry sequence numbers, used by the Log tab, job page and scanner page. It adds the `s`, `g`/`G`, arrow and page keys through a new key map scroll sub-mode, the indicator, a rendered-line cache, and goldens and proposal updates. Size L, risk medium because it replaces three scroll implementations and adds a key map screen name.

## Open issues
- The scroll sub-mode is planned as a new key map screen named `log`. This adds a user-visible config screen name, so the maintainers may want to confirm that name and the docs for it.
- Open issues #903, #904 and #872 also edit internal/keymap/keymap.go, internal/ui and docs/proposal.md, so merge conflicts are likely.
