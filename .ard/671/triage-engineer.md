---
role: engineer
status: done
attempt: 1
---
Adds view 2 (pipeline by stage) to the `ard serve` UI: a stage-building function over the existing snapshot, wide, two-column and narrow layouts, `h`/`l`/`j`/`k`/`enter` keys, an ASCII fallback, and goldens at three sizes with idle and busy fixtures. Size L, risk low to medium.

## Open issues
- Sibling view issues edit the same `Render` and `handleKey` code, so merge conflicts are likely.
- The snapshot has no explicit stage for some items (for example Merge·CI cards), so the worker must make a mapping choice; the plan's mapping is a proposal.
- The frames show an Events panel and a Jobs panel that are shared frame content, not part of this slice; the plan leaves them out.
