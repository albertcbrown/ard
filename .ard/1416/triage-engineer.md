---
role: engineer
status: done
attempt: 1
size: L
risk: medium
areas: [protected-paths]
blocked_by: [{issue: 1397, kind: overlap, why: "both edit the security-review starter Dockerfile"}]
---
Detects roles whose Dockerfile builds on the agent image at config load, reports them in `ard config check`, and skips them in `ard serve` when no agent image is set. It also fixes the starter Dockerfile's misplaced build argument and adds warnings to the command center, `ard init` and the starter update dialog, plus docs. Size L, risk medium because every role passes through the new filter.

## Open issues
- A skipped security reviewer lets pull requests merge without that review, which is in tension with the fail-closed principle; a maintainer should confirm.
- This repository's own copy of the security-review Dockerfile under `.ard/reviewers/` cannot be edited by a worker; a maintainer must update it after this lands.
- Pull requests that already carry the executor-failed label need a manual retry.
