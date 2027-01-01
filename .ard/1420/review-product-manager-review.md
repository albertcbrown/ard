---
role: product-manager-review
status: done
attempt: 1
verdict: approve
findings:
  - file: "internal/closeout/waiting.go"
    line: 45
    severity: low
    message: |
      An unlinked prerequisite gets no "ard will not wait" line when every existing "Blocked by" link is already closed as completed.
      The function returns here before the prerequisite check. The issue still gets `ard:needs-human`, but the comment
      does not give the prerequisite as the reason. The plan's UX section leaves the line out only for an issue with no links.
      Fix: run the prerequisite check when there are links but none is open.
  - file: "docs/proposal.md"
    line: 51
    severity: low
    message: |
      "Triage selection excludes `ard:waiting`" is placed before the sentence that introduces the label grammar, so it reads out of context.
      The list of excluding labels later in the same paragraph still omits `ard:waiting`. The view 2 bullet likewise now opens
      with the triage-waiting card before saying what view 2 shows.
      Fix: add `ard:waiting` to the list, qualified as triage only, and move the view 2 sentence after the column description.
  - file: "docs/site/troubleshooting.md"
    line: 41
    severity: info
    message: |
      A dependency cycle created after an issue is already triage-waiting is not escalated.
      The cycle check runs at close-out and in the triage gate, and the gate does not reach a triage-waiting issue.
      Such an issue keeps `ard:waiting` until a person breaks the cycle. No criterion asks for more.
---
All ten criteria are met as far as reading the code can show; nothing was built or run. Both findings from the previous round are fixed, and the remaining findings are non-blocking.

## Acceptance criteria
- AC1 met: a blocked triage result with open links gets `ard:waiting`, no `:done`, one comment ending with the re-triage line and one `triage_blocked` event (internal/closeout/prepare.go, comment.go, closeout.go).
- AC2 met: triage selection and admission exclude `ard:waiting` (internal/triage/loop.go, candidates.go).
- AC3 met: the release re-adds the outstanding request labels, `ard:pending` for the lead, and removes `ard:waiting` last (internal/servecmd/release.go).
- AC4 met: an open blocker or a failed live read re-requests nothing.
- AC5 met: with no open link the result stays `ard:needs-human` and no event is recorded.
- AC6 met: each fallback gives `ard:needs-human` and adds its reason line (internal/closeout/waiting.go). An issue with no open link can get no line for an unlinked prerequisite; see the finding.
- AC7 met: a dropped blocker is now escalated even while another blocker is open (internal/controller/approvals.go).
- AC8 met: label changes go through the effect layer and the event is skipped in dry-run.
- AC9 met: both stale closer searches exclude `ard:waiting` (internal/scanner/stale/stale.go).
- AC10 met: the new close-out path is limited to triage jobs, and the gate-waiting release steps are unchanged.

Criteria from the plan's Requirements.
