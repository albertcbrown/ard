---
role: engineer
status: done
attempt: 1
size: L
risk: medium
areas: [protected-paths]
blocked_by: [{issue: 1394, kind: overlap, why: "both edit internal/config and the configuration and operations docs"}, {issue: 1393, kind: overlap, why: "both edit internal/config, docs/proposal.md and the configuration docs"}]
---
Adds the embedded `agents/main` starter tree (prompt and rules) and wires it into config loading, overrides, init, starter drift and the default protected paths, with tests and docs. Size L, risk medium because it changes config loading and a public config key.

## Open issues
- The persona text should be checked against the parent design, since the original behaviours issue was not an input.
- The worker diff guard already rejects the path, so only a test is added.
- Existing repositories must add the protected path to their config by hand.
