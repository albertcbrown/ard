---
role: lead
status: blocked
attempt: 1
---
This is stage 3 of the five-stage needs-human reports split under #1375. The digest's Waiting on you section in internal/digest would read the stored Decision needed line and sort by the shared order, with that order in one package the digest and the UI both import. The split proposed for the parent issue makes this stage depend on stage 2 (#1411), which stores the four report parts with the close-out record. Stage 2 is still open and is itself waiting on stage 1 (#1410), so this stage waits for both.

## Routing
None until the prerequisites land.

## Open issues
- Waits for #1411 to merge. That issue stores the four report parts in internal/state, and the digest reads the Decision needed line from that storage. #1411 waits in turn for #1410.
- When it is unblocked, expect this routing: triage:engineer for the steps and tests, triage:architect for the new shared ordering package that internal/digest and internal/ui both import, triage:designer for the changed digest output, and triage:documentation-planner for the proposal and docs site updates. The worker would be engineer.
- Stage 4 (#1413) is meant to import the same ordering package. Whichever of the two lands first defines the package's interface.
