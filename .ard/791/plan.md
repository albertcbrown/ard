# Plan for #791

## Implementation

### Steps
1. `internal/snapshot/open.go`: add `Issue int` and `Title string` (raw; the UI cleans it) to `PRHold`. In `deriveOpen`, before the loop over `outcomes`, build `prIssue := map[int]int{}` from `recent` (`state.Job` has `Issue` and `PR`, `internal/state/jobs.go:34`; keep the newest job per PR). Per hold set `h.Issue = prIssue[it.Number]` (0 when unknown) and, when `h.Issue > 0`, `h.Title` from the cached issue titles (`cached`); Title stays "" when the issue is not cached. This uses local state only (no GitHub read, as `deriveOpen` requires). Reason: the merger's own link is the worker branch name (`prgate.ParseWorkerBranch`, `internal/merger/candidates.go:13`) but `controller.SkipItem` carries only the PR number, and changing `OutcomeRecorder.Skip` touches the merger, reviewer and triage call sites; the job record carries the same PR-to-issue link. Optional alternative if the worker prefers it: add `Issue int` to `controller.SkipItem` and fill it where the merger and reviewer know the issue. Do not do both.
2. `internal/ui/stages.go` `buildStages` (PRHolds loop, ~line 291): build `stageCard{Issue: h.Issue, PR: h.PR, Mark: '~', State: state, Worker: cardRole("merge", lastRole[h.Issue], stMerge) or "" when Issue is 0, Cost: cost(h.Issue, nil) when Issue > 0, Title: titles[h.Issue] falling back to h.Title, then "held by "+h.Loop, Why: why}`. Note `lastRole` is built only from `s.Open` timelines; that covers open issues, which PR-held issues are.
3. `internal/ui/stages.go`: add a PR cell. `cardRef` keeps `#n` (or `PR#n` alone when Issue is 0; then the PR slot is empty). New `cardCells` return value `pr` (`"PR#761"` when `c.Issue > 0 && c.PR > 0`, else ""). Add `pr int` to `fieldWidths`, new const `capPR = 8`, computed in `colWidths` (0 when no card in the column has one, so other columns are unchanged and goldens for them do not move). In `cardRows`: bands 1 and 2 put `padRight(pr, fw.pr)+gap` after the ref when `fw.pr > 0` and include `fw.pr+fieldGap` in `meta`; band 3 (`#n  status`, cost right): PR sits between `#n` and the worker in every band, so in band 3 line 1 is `#n PR#n  status` with the cost right-aligned (extend the width test by the PR cell), and in band 4 line 1 is `#742 PR#761` then status if room.
4. `internal/ui/stages.go` keys: `enter` already opens `cardIssue()` and `h/H/t` use it. Change `o` (case "o", `stages.go:522`, currently issue first then PR) to prefer the PR when the card has one: `if pr := m.cardPR(); pr > 0 { m.openURL(pr, PRURL(m.Repo, pr)) } else if n := m.cardIssue(); n > 0 {...}`; `cardPR` already exists (`stages.go:418`). Check `internal/ui/keys.go:146,250` for other `o` handlers and the help text (`stages.go:462`, `help.go`) so the hint reads "o open PR" on PR cards. Existing running/pending cards also carry `PR` (`stages.go:202,231`) so this changes `o` there too, which matches #743's decision; confirm against existing tests.
5. Optional (say in the PR whether done): the running/pending cards already set `PR`, so the new PR cell shows on them automatically through step 3. If widths make goldens noisy, leave them alone by setting the cell only for `stMerge` cards.
6. `docs/proposal.md:576` (view-2 description): replace the sentence about PR holds being "cards that are not issues" and extend the card row text to `#n  PR#p  worker  status  cost`, the four bands with the PR cell, and the `enter`/`o` keys. Also check `internal/ui/calm.go:158` (unchanged) and update `docs/` mentions found with `grep -rn "PR#" docs`.
7. Regenerate goldens `internal/ui/testdata/stages-*.golden` with the repository's golden update flag (see `internal/ui/*_test.go`, likely `-update`) and review the diff by hand.

### Network inputs
None.

### Test plan
- `internal/snapshot/open_test.go`: `TestPRHoldsLinkIssue`: a merger outcome item PR 761 and a recent job {Issue 742, PR 761}, cached issue 742 titled "T" gives `PRHold{PR:761, Issue:742, Title:"T"}`; `TestPRHoldsNoLink`: no job for the PR gives `Issue == 0`, `Title == ""`.
- `internal/ui/stages_test.go`: per width band (W giving 1, 2, 3 and 4 rows) a merge card with Issue 742, PR 761, worker, status, cost renders the PR cell between ref and worker (or in line 1 in band 4); a PR-only card renders `PR#761` and no PR cell; two cards in one column align; a column without PR cards renders as before.
- Key tests: `enter` on a merge card opens issue 742 detail; `o` calls the open hook with the PR URL; `o` on an issue-only card opens the issue; `h`, `H`, `t` use the issue.
- Goldens `stages-*` updated; fixture should include one merge hold with a link and one without.
- Command: `make lint test` (or `go test ./internal/snapshot ./internal/ui`). No network.

### Risk
Low to medium. Changes the `snapshot.PRHold` struct (additive, consumers: `internal/ui/stages.go`, `calm.go`), the card layout shared by every column (width math), and the `o` key. No migrations, security-sensitive code or concurrency. No protected paths expected; check `merge.protected_paths` in `.ard/config.yaml` for `docs/proposal.md`. Merge conflicts are likely with the open help-page issues (#771 to #776), which edit `internal/ui` and `docs/proposal.md`.

### Size
M, about 150 to 300 changed lines plus goldens (golden lines may push it toward L). Files: `internal/snapshot/open.go`, `internal/snapshot/open_test.go`, `internal/ui/stages.go`, `internal/ui/stages_test.go`, `internal/ui/testdata/stages-*.golden`, `docs/proposal.md`.
