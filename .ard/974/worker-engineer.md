---
role: engineer
status: done
attempt: 1
---
Moves candidate selection in triage (claims, gate fan-in and blocker reads), workers, reviewers and reviewfix from GitHub searches to the in-memory mirror, ordered by priority label then number. Every claim keeps its live `GetIssue`/`GetPR` re-read and aborts when the live state disagrees. The merger is only partly moved (see Open issues).

## Changes
- `internal/mirror`: new `Filter` and `Mirror.Candidates` (open items of the right kind, with every `Has` label and none of `Without`, P0 first, then number ascending; nothing until loaded). `Item.BlockersKnown` is set by `SetBlockers`. New `mirrortest.Live` test helper.
- Triage: candidates, fan-in and blocker reads use the mirror. The ready path makes no `BlockedBy` call; a live call remains only for an issue whose edges are unread.
- Workers, reviewers (claims and ready sweep), reviewfix: mirror candidates. The P0/P1 extra searches and `mergeHits` are deleted. `SearchIssues` is gone from these `Reader` interfaces.
- Merger: priority of the linked issue comes from the mirror, not a search.
- `internal/servecmd`: wires `w.mirror` into the five loops.
- `docs/proposal.md`: pool paragraph, per-role query paragraph, gate and blocker text.
- Tests: new per-loop mirror tests; existing harnesses use `mirrortest.Live`.

## Testing
`make lint test` passes. New tests: `TestCandidates` (mirror ordering); in triage, worker, reviewer and reviewfix, tests for mirror candidates, stale-mirror claim abort (label removed, hold added, closed) and the unloaded mirror selecting nothing. Triage also has `TestReadyClaimMakesNoBlockedByCalls`, stored-edge cases (open, closed completed, not planned, cycle) and the one-call fallback. The old stale-search tests became stale-mirror tests.

## Open issues
- Merger candidate listing remains for part 6: the mirror has no PR head or base refs, so it still calls `ListPRs`. Only its priority search moved.
- "Oldest first" is by number (the mirror has no creation time). Reviewer ordering uses the linked issue's creation time.
- Triage intake still makes one `SearchIssues` call (all-mode start time, once per install), because the mirror has no creation time.
- Stored blocked-by edges can lag a dependency added on GitHub until the mirror re-reads them; the live re-read of the issue does not cover edges.
- No new merger test for abort-on-disagreement; the merger's live reads at merge time are unchanged.
- `docs/proposal.md` is also edited by #957; edits were kept narrow.
