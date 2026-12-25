---
role: engineer
status: done
attempt: 1
---
ard no longer links an issue to a blocker that is on hold or needs a human, and it releases overlap and migration links it set when a blocker becomes parked. Overlap detection also ignores `docs/site/`, so docs pages no longer serialise unrelated work.

## Changes
- `internal/deps`: `docs/site/` is ignored; `Candidate.Parked`, so `Plan` skips overlap and migration edges onto parked blockers and puts "not linked to #N: on hold" in `Result.Skipped` and the deps comment. New `PlanRelease` (pure) and `Release` (cycle check, `MaxBlockedBy`, `Removed`, dry-run, one comment per touched issue). `Runner.Release` reads labels and links from GitHub.
- `DeleteBlockedBy` on the GitHub `Writer`, the HTTP client (404 is success), the fake, and the live, dry-run and mirrored effects. New `Mirror.RemoveBlocker` so the mirror drops the edge.
- `internal/triage`: optional `Deps.ReleaseParked`. `blockerGate` calls it when the mirror shows a parked open blocker, once per set of parked blockers per issue, then re-reads the blockers. It logs `triage.gate_wait reason=blocked_by_parked` when every open blocker is parked.
- `internal/servecmd`: wires `ReleaseParked` to the deps runner.
- `docs/proposal.md`: updated the "Suggested dependencies (#757)" paragraph.

## Testing
`make lint test` passes (the gofmt notice about `internal/roles/testdata/.../_x.go` is an existing fixture). Added table tests: `TestIgnored`, `TestPlanKinds` (docs/site and parked cases), `TestPlanRelease`, `TestRelease*` and `TestRunnerRelease` (fake and real store), the fake, the HTTP client (200, 404, 500), effects (live, dry-run, mirrored), `Mirror.RemoveBlocker`, and the gate (`TestGateParkedBlocker`).

## Open issues
- Only parked blockers are handled; the "unapproved blocker while `require_approval: true`" case is not covered, as the plan said.
- A released link is recorded as removed, so ard will not re-link that pair later, even after the hold is lifted.
- The gate asks for a release once per set of parked blockers per issue (kept in memory), so a restart asks once more. It is idempotent.
- Not dependent on #1318, but both edit `internal/deps` and `docs/proposal.md`, so a textual merge conflict is possible.
