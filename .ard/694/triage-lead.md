---
role: lead
status: done
attempt: 1
next: [triage:engineer]
worker: engineer
---
The committer rejects a worker branch whose merge parent is an older main commit when main moves before the push. The fix should re-merge the new tip when that merge is clean, or hand off to the conflict round when it is not. The change is limited to the committer's merge check (internal/committer/merge.go) and how its failure is classified, so the engineer plans it and the engineer worker builds it.

## Routing
- triage:engineer: choose between re-merging the current tip and retrying as a transient failure, plan the conflict hand-off, and write the two tests the acceptance criteria ask for.
- worker engineer: controller code change in the committer with unit tests.

## Open issues
- This is the only triage role in the repository. No product-manager, architect or documentation-planner roles exist, so no one else reviews the plan.
- The fix changes how failures are classified (transient vs executor failed). The plan should check that this agrees with the failure and retry rules in docs/proposal.md.
- Issue #684 changes the same committer worktree code (merge.go). The two branches may conflict if both are in flight.
