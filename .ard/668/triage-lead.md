---
role: lead
status: done
attempt: 1
next: [triage:engineer]
worker: engineer
---
This slice of the command-center work adds controller-side data for the terminal UI: a bounded, cleaned cache of open issues, a blocking reason with its clearing action for each issue, an idle reason taken from an optional per-loop outcome report, and the "needs you" items. The engineer is the only triage role in this repository, so it plans the steps and the worker engineer implements them.

## Routing
- triage:engineer: plans the open-issues cache, the blocking-reason and idle-reason derivations, the optional loop outcome hook, the fixture tests for every reason, and the glossary entry on the help screen.
- worker engineer: Go changes in the controller, state and UI packages, with unit and fixture tests.

## Open issues
- The change spans several packages (controller loops, state and close-out, and the UI) and adds an optional interface on the controller loop. No architect, product-manager, designer or documentation-planner role exists, so the engineer's plan carries those concerns.
- The issue depends on the parent issue's requirements for the exact reason wording and the help screen. If the help screen comes from a sibling slice that has not landed yet, the glossary may need to wait for it or go in as a minimal entry.
- The eng-review reviewer has no when: rule, so it runs on this PR without an extra entry.
