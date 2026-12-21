---
role: engineer
status: done
attempt: 1
---
Adds size, risk and areas to the triage engineer's role-file frontmatter, validated like inputs, plus a `triage.needs_human` config block that the fan-in gate applies before any approval or worker start. The plan has nine steps with table-driven tests. Size L, risk high because it changes the gate that starts unreviewed work.

## Open issues
- The worker must not edit anything under .ard/; the owner refreshes the repo prompt and config with `ard init` afterwards.
- The vocabulary must be importable by both config and closeout; the plan suggests a small shared package if the architecture test forbids the direct import.
- Open issues 1253, 1269 and 1172 touch the same gate or status files, so conflicts are likely. The status counts depend on 1253 having landed.
