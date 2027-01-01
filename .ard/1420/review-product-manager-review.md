---
role: product-manager-review
status: done
attempt: 1
verdict: changes
findings:
  - file: "internal/controller/approvals.go"
    line: 111
    severity: high
    blocking: true
    message: |
      AC7 not met: a dropped blocker is not escalated while the issue still has another open blocker.
      The earlier `case open:` branch wins, so nothing happens until every other blocker has closed. The
      criterion says that when a blocker of a triage-waiting issue closes as not planned or duplicate, the
      issue gets `ard:needs-human`, loses `ard:waiting` and gets one comment for that blocker. Until then
      the maintainer is not told, and the card still says triage re-runs when the blockers close. The docs
      added here also promise the escalation without that condition.
      Fix: check for a dropped blocker on a triage-waiting issue before the open check, and keep the
      gate-waiting behaviour as it is. The new test expects issue 1 (one dropped, one open) not to be
      escalated, so it needs to change too.
  - file: "docs/proposal.md"
    line: 361
    severity: low
    message: |
      The approvals watch paragraph still says it makes no GitHub call and describes only the gate-waiting release.
      A triage-waiting release now reads the blockers live, re-requests the outstanding roles, and the watch
      itself escalates dropped blockers. The plan's Docs section asked for this paragraph to be updated.
      Say that the existing text applies to gate-waiting issues and add the triage-waiting steps.
---
AC7 is not met: a blocker closed as not planned or duplicate is ignored while another blocker is still open, so this needs changes. The other criteria are met as far as reading the code can show; nothing was built or run.

## Acceptance criteria
- AC1 met: close-out turns a blocked triage result with open links into `ard:waiting`, adds no `:done`, ends the comment with the re-triage line and appends one `triage_blocked` event (internal/closeout/prepare.go, comment.go, closeout.go).
- AC2 met: triage selection and admission exclude `ard:waiting` (internal/triage/loop.go, candidates.go).
- AC3 met: the release re-adds the outstanding request labels, `ard:pending` for the lead, and removes `ard:waiting` last (internal/servecmd/release.go).
- AC4 met: an open blocker or a failed live read re-requests nothing.
- AC5 met: with no open link the result stays `ard:needs-human` and no event is recorded.
- AC6 met: each fallback adds its reason line (internal/closeout/waiting.go). An issue with no open link gets no extra line, as the plan's UX section says.
- AC7 not met: escalation waits until no other blocker is open.
- AC8 met: label changes go through the effect layer and the event is skipped in dry-run.
- AC9 met: both stale closer searches exclude `ard:waiting` (internal/scanner/stale/stale.go).
- AC10 met: the new close-out path is limited to triage jobs, and the gate-waiting release steps are unchanged.

Criteria from the plan's Requirements. No worker report was found in .ard/1420.
