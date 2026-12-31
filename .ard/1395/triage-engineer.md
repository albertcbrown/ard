---
role: engineer
status: done
attempt: 1
size: L
risk: medium
areas: [protected-paths]
---
Re-checked the existing implementation plan against current main and kept it. It adds the embedded agents/main starter tree (prompt and rules) and wires it into config loading, overrides, init, starter drift and the default protected paths, with tests and docs. Size L, risk medium because it changes config loading and a public config key.

## Open issues
- The persona text should be checked against the parent design, since the original behaviours issue was not an input.
- The worker diff guard already rejects the path, so only a test is added.
- Existing repositories must add the protected path to their config by hand.
