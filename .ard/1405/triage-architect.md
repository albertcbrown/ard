---
role: architect
status: done
attempt: 1
---
The design makes the Tests section of the plan writable by the lead and the engineer only, defines a strict format for its test cases, and validates it at the fan-in gate before any worker starts. Docs-only and config-only routing is a rule in the starter lead prompt. The section names the affected files and says no ADR is needed.

## Open issues
- This is an exception to the recorded rule that each plan section has one owner. The request asks for both roles to write it, so the design extends the rule and updates the proposal.
- The test name rules are Go-specific. In repositories without Go tests the lead is told to leave the section out.
- A plan with no Tests section passes the gate, so nothing in code forces tests for a code change. Stage 2 builds on this.
- Custom triage roles can no longer claim Tests as their plan section.
- This repository's own triage prompts are human-owned, so nothing writes the section here until a maintainer adopts the new starters. Adopting only the lead prompt would stop issues at the gate, because the older engineer prompt does not fill in the names.
- The parent issue's full design was not available to this role, so the format rests on this stage's scope and the earlier split proposal.
