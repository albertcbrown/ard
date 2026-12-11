---
role: lead
status: done
attempt: 1
next: [triage:engineer]
worker: engineer
---
Turns the view-3 Log tab into a live timeline that merges controller events with parsed agent output and follows running jobs. The owner has confirmed in the comments that the scanner-log rule from issue 733 also applies to agent jobs: running jobs show raw output from the host-local tail file, and finished jobs show only filtered logs. The change is clear and can start now. The engineer is the only triage planner, so it plans the whole change.

## Routing
- triage:engineer: plan the adapter-neutral display-event interface for the claude and kimi parsers, the merge, follow and trim logic in internal/ui, the tail-file and filtered-log source selection, the new keys, the goldens and the docs/proposal.md update.
- worker engineer: Go change across internal/agent and internal/ui, with tests and docs in the same PR.

## Open issues
- The change spans several packages (the agent adapters, the UI, and the controller's tail-file writer) and adds a new internal interface. No architect, designer or documentation-planner triage role exists, so the engineer's plan must also cover the key bindings, the footer and help text, and the proposal doc update.
- This change depends on the tail-file mechanism from issue 733 (PR 748). The issue says that whichever change lands first owns the mechanism. The plan should check whether PR 748 has merged, and reuse its code or build it compatibly, so the two PRs don't both build it.
- Security-sensitive: the UI must never open the raw job log, and raw output must not stay on screen once a job finishes (invariant 7 is unchanged). Reviewers should check the test the issue asks for, which confirms that the UI never opens the raw job log path.
