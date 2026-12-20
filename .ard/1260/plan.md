# Plan for #1260

## Implementation

### Steps

All edits are in `docs/site/operations.md` (docs only, no code). Wording must be checked against the cited code.

1. Line 5: delete the sentence "(The built-in command help lists fewer names; the list here is the full one.)". Reason: help is generated from `ServeLoopNames` (`internal/cli/cmd_serve.go:16`). In the same paragraph, add one line per loop for `stale`, `reviewfix` and `prwatch` (new text), e.g. `stale` closes scanner issues untouched for `stale.inactive_for` and suppresses the finding for `stale.suppress_for` (see Configuration, "Stale scanner issues"); `reviewfix` sends a worker PR with blocking review findings back to its worker, capped by `max_review_rounds` (`internal/reviewfix` package comment); `prwatch` watches ard's own PRs and notices a PR closed or changed behind ard's back, then records and notifies, never merging (`internal/prwatch` package comment). Verify `stale` against its loop code (`grep -rn stale internal/servecmd internal/controller`) before writing. Do not touch the `costs`/`disk` name question (#1258).
2. Line 24: replace the paused-loop sentence with the full list: costs, Reaper, budget, limits, mirror, digest (`internal/digest/digest.go:79-80`) and disk (`internal/servecmd/disknotice.go:73`) keep running; the approvals watch skips its poll while paused (`internal/controller/approvals.go:80`). Read each cited line first.
3. Lines 54-66, Reaper causes table: add rows (meanings from `internal/closeout/closeout.go:109-129`) for `outside_write` (a host job wrote outside its worktree), `push_transient` (push or fetch hit a GitHub 5xx or network error after retries), `push_protected` (GitHub refused the push with GH006, branch protection blocks the App; never retried), `inputs_too_large` (inputs exceed what a pod manifest carries; never retried), `pr_create_failed` (branch pushed but GitHub would not open the PR; removing the label makes the loop open it). Change the `usage_limit` row to "Not a failure; retried when the limit resets" (`closeout.go:121-124`, `plan.go:237-240`). Also reword the lead-in on line 54 so it does not say every cause sets `ard:executor:failed`.
4. Add a "## Janitor" section (e.g. after "Logs and state"): the `janitor` loop wakes daily and every 30 days deletes `.ard/<issue#>/` (plans and committed logs) for issues closed more than 90 days ago, through the main committer; git history keeps them (`internal/janitor/janitor.go:1-5`, `:30-36`: Retention, Interval, Period). Adjust the "Logs" bullet (line 48) and the "Backups" line (87) so logs are not implied to stay forever; link to the new section.
5. Leave line 40 (status issue) alone (#1253). Run `make docs-check`.

### Network inputs
None.

### Test plan
- `make docs-check` (mkdocs strict build plus `go test ./internal/docscheck/...`) passes. Needs `mkdocs` installed.
- Manual: each new claim matches its cited code line; anchors such as `#janitor` resolve under strict build; line 40 and the `costs`/`disk` loop names are unchanged.
- Failure case: a broken link or missing anchor fails the strict build; fix it.

### Risk
Low. Docs only, no protected paths. Other open issues (#1253, #1254, #1252) also edit operations.md: expect minor merge conflicts, so keep edits localised.

### Size
S. Files touched: `docs/site/operations.md`.
