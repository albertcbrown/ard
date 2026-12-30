---
role: engineer
status: done
attempt: 1
size: L
risk: medium
blocked_by: [{issue: 1378, kind: overlap, why: "both edit internal/servecmd/starterupdate.go and internal/ui/starter.go"}, {issue: 1397, kind: overlap, why: "both edit the security-review starter Dockerfile"}]
---
Adds a Dockerfile parser to config discovery, so `ard config check` reports roles that need an agent image when none is set and `ard serve` skips them with a warning. It also fixes the misplaced build argument in the security-review starter, adds notes to `ard init` and the starter update dialog, and updates the docs. Size L, risk medium.

## Open issues
- Skipping the security reviewer lets pull requests merge without that review, which is in tension with the fail-closed principle in the vision document. A maintainer should confirm.
- This repository's own copy of the security-review Dockerfile is protected from workers and needs a maintainer update after this lands.
- Pull requests that already carry the executor-failed label need a manual retry.
