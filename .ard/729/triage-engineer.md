---
role: engineer
status: done
attempt: 1
---
Adds a read-only config screen on the `c` key, a `host` header badge, and a new snapshot config view built in servecmd. The standing host-executor warning leaves the Needs you list. Size L, risk medium because of many goldens and credential-adjacent rendering.

## Open issues
- The plan assumes the host flag keeps coming from the existing sticky event detection plus the new config view; a maintainer may prefer deriving it purely from the agent image setting.
- Screen layout is left to the worker (sections listed in the plan); it must fit 80x24.
