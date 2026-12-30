---
role: designer
status: done
attempt: 1
---
Specifies the label sequence a maintainer sees across the two worker stages, the hand-off, approval, gate and config error wording, and the docs site additions. It adds no commands, keys or label names, and includes one command center fix so an issue between stages does not show as done.

## Open issues
- A maintainer who adds a later worker's label by hand skips the earlier workers. The docs are to say so.
- An earlier stage runs no tests in this change, and the hand-off comment states that.
