---
role: lead
status: done
attempt: 1
next: [triage:engineer]
worker: engineer
---
This issue makes ard honour GitHub's native "Blocked by" issue dependencies. Approved issues with an open blocker wait under a new `ard:waiting` label, and when the last blocker closes ard re-plans and asks for approval again. The issue spells out the owner's decision, so the change is clear. It touches several packages: the GitHub client and its fake, the triage start gate, the approvals watch, labels, the UI and snapshot, the digest and docs/proposal.md. The engineer is the only triage role, so it plans the whole change.

## Routing
- triage:engineer: lay out the steps across the GitHub client (new BlockedBy call, a per-tick cache and the fake), the triage gate in internal/triage/fanin.go (the waiting verdict, needs-human for not-planned or duplicate blockers and for cycles), the release path in the approvals watch (re-arm the engineer, clear the stale approval), the new label, the UI and digest, and the docs/proposal.md updates. Also list the table tests that use the fake GitHub.
- worker engineer: Go code change with fake-GitHub tests and doc updates. No network is needed at run time for the tests.

## Open issues
- The change is large: it touches the GitHub client, triage, the approvals watch, labels, the UI, snapshot, the digest and docs. The engineer may want to split it into ordered steps, or a maintainer may want to split the issue.
- The dependency endpoints and the timeline actor check (who added a dependency) depend on GitHub API details the engineer should confirm. Where the API does not show the actor, the issue asks for the gap to be documented.
- The issue adds a new label (`ard:waiting`), which changes the label table in docs/proposal.md (invariant 4). This is design-doc scope, not a protected path.
