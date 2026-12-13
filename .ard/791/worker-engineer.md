---
role: engineer
status: done
attempt: 1
---
Merge · CI cards in the command center's Agents view now use the standard card row and show the linked issue and the PR (`#742  PR#761  worker  status  cost`, then the title). `enter` opens the issue and `o` opens the PR.

## Changes
- `internal/snapshot/open.go`: `PRHold` gains `Issue` and `Title`. The issue comes from the newest recent job that has both the PR and an issue (local state only); the title comes from the open-issue cache. No link leaves both empty.
- `internal/ui/stages.go`: merge cards carry issue, worker (last role), cost and the issue title (PR hold title as fallback). New PR cell (`capPR` 8) in `cardCells`, `fieldWidths` and `cardRows`. It sits between `#n` and the worker in every band. In the 3-row band line 1 is `#n  PR#p  status` with cost right-aligned, and in the 4-row band it is `#n PR#p` plus status if room. The cell is absent in columns without such cards. `o` now prefers the PR.
- `docs/proposal.md`: view-2 card description updated.
- Goldens `stages-*-busy` regenerated.

## Testing
`go test ./internal/...` passes. Added `TestPRHoldsLinkIssue` (linked and unlinked hold), `TestCardRowsPR` (all four bands, PR-only card, column widths) and `TestStagesMergeCardKeys` (`o` opens the PR). The busy fixture gains a linked hold.

## Open issues
- The PR cell also shows on running and pending cards that have both an issue and a PR (the optional item), so some goldens changed beyond the merge column.
- A PR whose job is outside the recent-jobs window shows `PR#n` alone.
- `o` on running or pending cards with a PR now opens the PR rather than the issue.
- The key hint text was not changed.
