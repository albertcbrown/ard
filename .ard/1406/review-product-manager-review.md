---
role: product-manager-review
status: done
attempt: 1
verdict: changes
findings:
  - file: "internal/worker/run.go"
    line: 138
    severity: high
    blocking: true
    message: |
      AC12 not met: adding a later role by hand does not skip the earlier one while the earlier request label is still on the issue.
      A close-out leaves other roles' request labels alone, and candidates only excludes a role by its own labels.
      Typical case with `[test-engineer, engineer]`: stage 1 ends needs-human or failed, a maintainer adds
      `ard:worker:engineer` and clears the block. `engineer` is claimed first (role name order) and opens the PR.
      `test-engineer` still has its request and no `:done`, so it is claimed next, pushes onto the PR branch and
      hands off to `engineer` again. It could also be claimed ahead of a later review fix or conflict round (AC11).
      If the earlier role's name sorts first, it is simply claimed first and nothing is skipped.
      `docs/site/labels.md` promises that earlier workers are skipped.
      Fix: when a later role in the sequence is requested, running or done, do not claim earlier roles, or remove
      their request labels. Add a case where both labels are present and the loop ticks again after the later
      stage closes.
  - file: "internal/config/types.go"
    line: 534
    severity: low
    message: |
      With no lead record, adding a role after an existing one in `workers.order` turns that role's later fix rounds into hand-offs.
      Example: an engineer PR is open for an issue with no lead close-out, and the order is then set to
      `[engineer, x]`. A review fix or conflict round claims `engineer`, now a non-last stage, which runs no tests
      and works for the `x` branch. This needs a config change mid-flight and a missing lead record. Treating a
      claim with an open PR on that role's branch as the last stage would fix it.
  - file: "internal/cli/commands.go"
    severity: medium
    message: |
      AC14 cannot verify: this review does not run builds, so a full `make lint test` at the head commit is unconfirmed.
      A human should check that CI, lint included, is green at the head.
---
AC12 is not met: a hand-added later role does not skip an earlier role whose request label remains, so this needs changes. The previous round marked AC12 met and missed this case. The other criteria that can be checked by reading are met in the normal flow.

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
- AC11 met in the normal flow; see the AC12 and config-change findings for exceptions.
- AC12 not met: the earlier role still runs when its request label remains.
- AC13 met: the dashboard shows the waiting next worker as idle, not done.
- AC14 cannot verify: needs a full `make lint test` run.

Criteria from the plan's Requirements.
