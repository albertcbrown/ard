---
role: engineer
status: needs-human
attempt: 1
---
The architect's design for this slice spans the agent stage and Claude adapter, a new worktree-less local runner, the operator turn queue, wakes and context export, a new usage table and budget gate, and the pane, header, config and help screens. It also spans about a dozen documentation pages and an isolation test. That is size XL, well over the 3,000-line limit for one worker, so no implementation steps were written and the plan is unchanged.

## Open issues
- Proposed split, each part mergeable on its own, in this order:
  1. Budget and state: migration 0011 `operator_usage`, recording method, inclusion in `spendBetween`, `SpendPeriods` and `EarliestUsage`, the operator gate in `internal/budget`, and the snapshot fields. Nothing calls it yet, so the risk is low.
  2. Sandbox and session runner, the part a maintainer should read closely: `agent.StageOperator`, `Spec.Message`, `Result.SessionMissing`, the operator argv in the Claude adapter, the worktree-less runner in `internal/executor/local` (host and Docker, no fallback), the from-scratch environment checked with `executor.EnvPolicy`, and the isolation integration test. Risk is high, covering security and credentials. Depends on part 1 only for the gate, so it can follow it directly.
  3. Operator service: turn queue, session id and new-session rules, wake batching, notes redaction, context export, and `servecmd` wiring. Depends on parts 1 and 2.
  4. UI and docs: `enter` sends, history, title row, header `op $X`, config and help screens, goldens, and the doc pages in the documentation plan. Depends on part 3.
- Parts 3 and 4 could be split further if part 3 runs over the limit. The exporter is the natural cut.
- The architect's plan notes that this repository has no `.ard/agents/` directory, so the operator cannot run here until a maintainer adds the persona and lists that path as protected.
- The isolation test must be run by a human before merge and on each CLI bump. If reads of the key file or the gh config cannot be denied in host mode, the work should stop and report it.
- Two points need a maintainer decision or a capture before coding: how the pinned CLI reports a missing session, and whether the reported cost on a resumed run is per run or cumulative.
- The documentation planner asks whether the opening wording in the product file, about agents working in a worktree, needs an owner edit.
- Part 1 can go ahead first if the split is accepted.
