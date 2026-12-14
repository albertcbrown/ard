---
role: lead
status: done
attempt: 1
next: [triage:engineer]
worker: engineer
---
This is the first of three parts. It pulls the transcript grouping out of the UI and into a new pure package that has no UI dependencies. Both agent displayers gain event timestamps, and the change comes with golden tests and updates to the proposal and layout docs. The design is already settled and the scope is clear, so only the engineer triage role is needed before the engineer worker starts.

## Routing
- triage:engineer: plan the extraction from the UI transcript view into the new package. This covers the timestamp plumbing in the Claude and Kimi displayers, the renderer options (display zone and result-line limit), the golden files for both agents, and the doc updates.
- worker engineer: refactor plus a new package, with golden tests. All the files it touches are outside the protected paths.

## Open issues
- Only one triage role exists besides lead (engineer), so no separate architect or documentation planning step is available. The engineer plan should cover adding the new package, keeping the UI's look the same apart from the new timestamps, and the doc edits.
- Parts 2 and 3 depend on this renderer, so they should not start until this part lands.
- The only reviewer, eng-review, has no when: rule, so it will run on this pull request without any extra routing.
