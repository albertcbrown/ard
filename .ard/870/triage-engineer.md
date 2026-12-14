---
role: engineer
status: done
attempt: 1
---
Moves the job page and scanner page key handlers onto the registry's actions and makes their footer hints show the effective keys, with remap tests. Size S to M, risk low.

## Open issues
- The run-now handler already dispatches on actions (done with the earlier plumbing stage) and the dashboard limits file has no key handler, so neither needs a change. The plan says so to keep the scope accurate.
- Footer hints show the first key of an action, so the default text with arrows stays literal until a key is remapped. A maintainer may want a different rule.
- #868 and #900 edit nearby code, including the job page. Land them one after another.
