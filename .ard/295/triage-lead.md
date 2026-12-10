---
role: lead
status: done
attempt: 1
next: [triage:engineer]
worker: engineer
---
This change tightens the generic-assignment skip in the log secret scan so that short unquoted opaque values get flagged again, while the false positives fixed in #254 stay unflagged. It stays inside the redact package and its table tests and has no interface or config change, so only the engineer needs to plan it.

## Routing
- triage:engineer: pick one of the three options the issue lists and plan the rule change in internal/redact/rules.go, its comment, and table tests that cover both the new catches and the #254 non-findings.
- worker engineer: rule and test change in internal/redact.

## Open issues
- The issue lists three options and leaves the choice open. The engineer's plan should name the chosen option and explain why, so a maintainer can check that choice when approving the plan.
- This change affects the scan that decides whether a log is committed, which is a security gate (CLAUDE.md invariant 7). Any new false positives would withhold logs, so the tests should include real agent-log samples as well as the issue's examples.
