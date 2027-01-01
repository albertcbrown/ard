---
role: product-manager-review
status: done
attempt: 1
verdict: approve
findings:
  - file: "internal/ui/dashboard.go"
    line: 103
    severity: low
    message: |
      After a hand-added later stage finishes, the command center can show the issue as idle and waiting on the skipped earlier worker, which will never run.
      The earlier role's request label stays on the issue with no `:done` of its own, so this rank puts it above
      the later role's `:done`. Example: `ard:worker:test-engineer`, `ard:worker:engineer` and
      `ard:worker:engineer:done` shows `worker:test-engineer`.
      Fix: do not boost a request when a later role in the sequence is done, or remove skipped roles' request labels.
  - file: "internal/worker/candidates.go"
    line: 131
    severity: low
    message: |
      Going back to an earlier worker is silently ignored while a later role's request or `:done` label is on the issue.
      Example: stage 2 ends needs-human and a maintainer removes `ard:worker:test-engineer:done` to redo stage 1.
      The remaining `ard:worker:engineer` label makes the loop skip `test-engineer`, and only a log line says so.
      `docs/site/labels.md` says a hand-added role in the sequence is where the sequence starts, which is not true here.
      Fix: say in that section that the later roles' request and `:done` labels must be removed first.
  - file: "internal/config/types.go"
    line: 534
    severity: low
    message: |
      With no lead record, adding a role after an existing one in `workers.order` turns that role's later fix rounds into hand-offs.
      Example: an engineer PR is open with no lead close-out and the order is then set to `[engineer, x]`.
      A review fix or conflict round claims `engineer` as a non-last stage, which runs no tests and uses the `x`
      branch. It needs a config change mid-flight and a missing lead record. Treating a claim with an open PR on
      that role's branch as the last stage would fix it.
  - file: "internal/cli/commands.go"
    severity: medium
    message: |
      AC14 cannot verify: this review does not run builds, so a full `make lint test` at the head commit is unconfirmed.
      A human should check that CI, lint included, is green at the head.
---
The previous blocking finding is fixed: an earlier worker is no longer claimed once a later one is requested, running or done. Approved, with non-blocking notes on hand-edited labels and a mid-flight config change; AC14 needs a human check.

## Acceptance criteria
- AC1 met: with no order and a single text `worker:`, the sequence is one role and the approval text is unchanged.
- AC2 met: unknown, repeated and unknown-key entries are load errors naming the entry; a set order is rendered by config check.
- AC3 met: a list is used exactly; empty, over 4 or repeated is rejected; an unknown name drops the whole list.
- AC4 met: the last name as text runs the whole order; the first name or `[<last>]` runs alone.
- AC5 met: the gate requests only the first role and the approval comment names every worker.
- AC6 met: every role must exist, and the network check applies to each.
- AC7 met: the hand-off sets `:done` and the next request, opens no PR, requests no reviews and says no tests ran.
- AC8 met: all stages use the last role's branch, and earlier reports and logs are passed as untrusted input.
- AC9 met: a non-last stage that stops hands off nothing.
- AC10 met: an open worker close-out keeps the issue busy.
- AC11 met in the normal flow; see the config-change finding for an edge case.
- AC12 met: `laterStageStarted` skips earlier roles, and a role outside the sequence runs alone.
- AC13 met: between stages the dashboard shows the next worker as idle, not done.
- AC14 cannot verify: needs a full `make lint test` run.

Criteria from the plan's Requirements.
