# Plan for #1252

## Implementation

### Steps
1. `internal/state/jobs.go` (new method, no schema change): `func (s *Store) PRJobsBetween(ctx, from, to time.Time) ([]PRJob, error)` returning, for non-scanner jobs with `pr > 0` whose `ended_at` is in [from, to), `{Issue, PR int; Opened time.Time}` (Opened = job `ended_at`, the closest recorded moment of "PR opened"; no PR-opened timestamp exists and none is added, so no migration), plus `FirstTriageAt` = the issue's first triage job `created_at` (the closest recorded moment of "entered `ard:pending`"). Document both proxies on the method and in the docs. Add `func (s *Store) IssueCost(ctx, issue int) (usd float64, unpriced int, err error)` summing `IssueUsage` (`internal/state/usage.go:167`) so the digest does not do a query per row beyond the 20 rows plus the merged count.
2. `internal/digest/render.go`: extend `Data` with `Shipped []Row`, `ShippedMore int`, `Waiting []WaitRow`, `WaitingMore int`, `Merged int`, `MergedCostUSD float64`, `MedianPRSecs *int64` (nil = none). New types `Row{Issue, PR int; CostUSD float64}` and `WaitRow{Issue int; Reason string; Since time.Time}` (Reason is a label name or state name from a fixed set, passed through `safe`). After the existing sections, `Render` writes `**Shipped**`, `**Waiting on you**` and `**Progress**`; empty list prints `none`. Rows as `- #n · PR #p · $x.xx`; waiting as `- #n · ard:needs-human · 3h 12m` (use `internal/timefmt` duration helper if one exists, else a small local formatter). Cap 20 rows per section via a const `maxRows = 20`, then `and N more`. Never print Title, Body or any free text; keep the header comment about "numbers, label and role names only".
3. `internal/digest/digest.go`: add `Mirror` (interface with `Open() []mirror.Item`, `Closed() []mirror.Item`) to `Deps`, and the new Store methods to `Store`. In `Tick`:
   - Shipped: merged PRs = `EventMerge` events (`state.EventMerge`, written by `internal/merger/merge.go:472` and `internal/prwatch/watch.go:285`) in [from, today), restricted to ard's merges (merger events lacking `actor`; prwatch human merges carry `actor` and are excluded). Issues closed as completed = `mirror.Closed()` items with `StateReason == "completed"` and `ClosedAt` in the day (the mirror keeps 7 days), `!IsPR`. De-duplicate by issue; sort by number; cost from `IssueCost`.
   - Waiting on you (now, from `Open()`): `ard:needs-human`, `ard:executor:failed`, `ard:needs-approval` (PR with protected path, shown by its PR number), and plans awaiting `ard:approved`: reuse the rule the snapshot uses for `Queue`/`BlockAwaiting` (`internal/snapshot/open.go:139`, `internal/snapshot/blocking.go:103`); the worker must find that helper and, if it is not importable without a layering violation (check the architecture test), apply the label rule `RequireApproval && !Approved && worker request label` with `require_approval` from the resolved config. Waited time = now minus the newest of the mirror `UpdatedAt` (no label-added timestamp is mirrored; state this as "since last change" in docs). One row per issue by priority needs-human, failed, awaiting approval, needs-approval.
   - Progress: `Merged` = count of shipped merged PRs; cost per merged PR = sum of `IssueCost` of the merged issues / count (print `n/a` when 0); median of (Opened − FirstTriageAt) over PRs opened that day, `n/a` when none. Skip the "no human code edits" metric and say so in docs (not recorded locally).
   - Add the new fields to the digest event data only as numbers.
4. `internal/servecmd/digest.go`: pass `Mirror: w.mirror` in `digest.Deps`.
5. `docs/proposal.md` Observability bullet (the "A daily digest on the pinned status issue..." text and the `digest` loop description) and `docs/site/operations.md` ("The daily digest", line ~79): describe the three sections, the 20-row cap, `none`, and the two proxies (job end for "PR opened", first triage job for "pending").

### Network inputs
None.

### Test plan
Command: `make lint test` (CLAUDE.md, Makefile).
- `internal/digest/render_test.go`, table-driven: empty data (each new section prints `none`); one row each; exactly 20 rows (no "and N more"); 25 rows (`and 5 more`); zero merged (`n/a` cost and median); median present; unsafe `Reason` renders `?`.
- No free text: a Data/loop fixture whose issues have titles and bodies like `SECRET-TITLE @someone`; assert the output contains neither, nor `@`.
- `internal/digest/digest_test.go`, loop test with `internal/github/fake` and a real temp `state.Store` plus `mirror.New`: seed a closed-completed issue, a merge event (ard) and a human merge event (excluded), needs-human, failed, needs-approval PR; assert the comment body, and that no extra per-issue GitHub calls are made (fake call count equals today's list call).
- `internal/state` tests for `PRJobsBetween` and `IssueCost` (including unpriced steps, scanner jobs excluded).
- Edge: day boundary in a non-UTC zone (existing `zone_test.go` pattern); dry-run posts nothing.

### Risk
Low to medium. User-visible comment format changes (public repo: leak risk, covered by the no-free-text test). Touches `internal/state` read queries only (no migration). Not under `merge.protected_paths` (`.github/` only). The digest loop's `Store` and `Deps` interfaces grow, so test fakes need updating. Overlap with #1253 (status issue summary) is in different files (`internal/digest` vs status body code); expect small merge conflicts at most in `internal/servecmd`.

### Size
M to L (about 400-600 changed lines with tests and docs). Files: `internal/state/jobs.go`, `internal/state/usage.go`, state tests, `internal/digest/{render,digest,render_test,digest_test}.go`, `internal/servecmd/digest.go`, `docs/proposal.md`, `docs/site/operations.md`.
