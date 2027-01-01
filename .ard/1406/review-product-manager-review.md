---
role: product-manager-review
status: done
attempt: 1
verdict: approve
findings:
  - file: "internal/cli/commands.go"
    line: 242
    severity: medium
    message: |
      AC14 cannot verify: the worker's report says the full `make lint test` was not rerun after the last fix.
      It reports that only `go test ./internal/docscheck ./internal/cli` passed after this change, and that the
      earlier run passed every other package. This review does not run builds. A human should confirm that CI
      or `make lint test` is green at the head commit, lint included.
  - file: "internal/config/types.go"
    line: 534
    severity: low
    message: |
      With no lead record, adding a role after an existing one in `workers.order` turns that role's later fix rounds into hand-offs.
      Example: an engineer PR is open for an issue with no lead close-out, and the order is then set to
      `[engineer, x]`. A review fix or conflict round claims `engineer`, which is now a non-last stage. It would run
      no tests, leave the PR path and work for the `x` branch, although fix rounds should stay with the
      worker named in the PR branch. This needs both a config change mid-flight and a missing lead record, so
      it does not block. A fix would be to treat a claim with an open PR for that role's branch as the last stage.
---
The hand-off and worker order do what the issue asks and stay within this stage's scope, so approved. A human should still confirm the full build, and there is one narrow edge case around changing the order while a PR is open.

## Acceptance criteria
- AC1 met: with no order and a single text `worker:`, the sequence is one role, and the approval comment text is unchanged.
- AC2 met: unknown, repeated and unknown-key entries are load errors that name the entry; a set order is rendered by config check.
- AC3 met: a list is used exactly; empty, over 4 or repeated is rejected; an unknown name drops the whole list.
- AC4 met: `WorkerSequence` gives the whole order for the last name as text, otherwise that role alone.
- AC5 met: the gate requests the first role only, the comment names all, and `ard:approved` is not removed between stages.
- AC6 met: the gate checks every role exists and applies the network check to each.
- AC7 met: the hand-off sets `:done` and the next request, with no PR or reviewers, and says no tests ran.
- AC8 met: all stages use the last role's branch; earlier reports and logs are passed as untrusted input.
- AC9 met: a non-last stage that stops hands off nothing. The last stage keeps today's rule of opening a draft PR for work it has already pushed.
- AC10 met: an open worker close-out keeps the issue busy.
- AC11 met in normal flows: rounds go to the role named in the branch (see the edge case finding).
- AC12 met: a claimed role starts from its place in the sequence, or runs alone if outside it.
- AC13 met: the dashboard shows the waiting next worker as idle rather than done.
- AC14 cannot verify: needs a full `make lint test` run.

Criteria from the plan's Requirements.
