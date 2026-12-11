# Plan for #739

## Implementation

### Steps

1. `internal/ui/dashboard.go`: add `hasArdLabel(o snapshot.OpenIssue) bool` (new; true when any `o.Labels` entry has the prefix `labels.Prefix` after `strings.ToLower`, as `internal/servecmd/snapshot.go:108` does). Keep it in this file at package level so #744's view 2 filters can call it. Check `internal/ui` already imports `internal/labels`; the architecture test must still pass.
2. `internal/ui/dashboard.go`: add `idleReason(o snapshot.OpenIssue) (reason string, done bool)` (new). Parse each label with `labels.Parse`; consider `KindRole` labels only; rank by stage (triage < worker < review), then state (request < running/changes < done); return the highest as the label name without `labels.Prefix` (for example `worker:engineer:done`) and `done = Parsed.State == labels.StateDone`. If no role label parses (for example only `ard:hold`, `ard:approved`, `ard:pending`), return `"idle", false`.
3. `internal/ui/dashboard.go`: add `kIdle` after `kDone` in the `markKind` consts. In `kindOf`, for a non-running, non-blocked issue return `kDone` only when `idleReason` reports done, else `kIdle`. In `markFor`, `kIdle` gets a neutral ASCII-safe `"-"` with `dimStyle`; `kDone` keeps `"+"`. Check other `switch` uses of `markKind` (grep `kDone`) still compile.
4. `internal/ui/dashboard.go`, `dashRows`: `continue` when `!hasArdLabel(o)`; in the `default` case set `r.Reason` from `idleReason` instead of `"done"`. Size `rows` as before. `issueNumbers`, the Selected box and the `Issues · %d open` title (about line 524) all read `dashRows`, so selection, drill-in and the count follow; verify the title uses `len(rows)` from `dashRows` and not `len(s.Open)`, and fix if so. `Trunc(r.Reason, 14)` at line 292 clips long labels; widen the reason column only if goldens look wrong, and the Selected box (line 310) shows the full text.
5. `internal/servecmd/snapshot.go`: add to `cachingReader` (a) `GetIssue(ctx, n) (github.Issue, error)`: call `r.Reader.GetIssue`; on error or nil cache return as is; if `IsPR` return; if `State == github.StateClosed` call `r.cache.Remove(n)`; else refresh the entry: `cache.Add(r.now(), CachedIssue{...})` with only `ard:` labels. (b) `ListIssues(ctx, o github.ListIssuesOpts) ([]github.Issue, error)` with the same per-issue handling. Factor the existing per-issue loop body of `SearchIssues` into one helper `cacheIssues(hits []github.Issue)` and use it in all three, so labels filtering and closed handling stay in one place. Note `ListIssues` may return closed issues only when asked for them; the helper handles both states. Make sure a `GetIssue` of an issue not in the cache and open does not add noise beyond what `SearchIssues` already does (adding is fine: the UI filters unlabelled rows).
6. `internal/ui/dashboard_test.go`: update the fixture: `dashIdle` gets one labelled idle issue (for example `#538` with `Labels: {"ard:approved"}`, reason `idle`), one labelled done issue is optional, and one unlabelled issue (new number, for example `#601`) that must not show. Existing blocked fixtures (#56, #659, #643, #240) need an `ard:` label each (for example `ard:approved`/`ard:needs-human`) or they vanish.
7. `internal/ui/dashboard_test.go`: new `TestDashRows` table: labelled+running, labelled+blocked, labelled+idle (`idle`), labelled with `ard:worker:engineer:done` (reason `worker:engineer:done`, kind `kDone`), `ard:review:pending`-style label (`review:eng-review`, not done), unlabelled (dropped), `ARD:hold` (kept), empty `Labels` (dropped). Also test `issueNumbers` omits the unlabelled issue. Update `TestDashboardMarks`: drop `"+ #538", "done"`, expect `"- #538", "idle"` and one `"+ #..."` case with the done stage label.
8. `internal/servecmd/snapshot_cache_test.go`: new tests using a reader stub embedding `github.Reader` with `GetIssue`/`ListIssues`: closed issue returned by `GetIssue` is removed from the cache; open issue updates `Labels` (old `ard:` labels replaced, non-`ard:` labels dropped); an error leaves the cache alone; `ListIssues` closed removal.
9. Regenerate goldens: `go test ./internal/ui -update` (`dashboard-busy-*`, `dashboard-idle-*`, `dashboard-focus-*`). Review the diff by eye: title count equals the filtered rows, no unlabelled row, no `done` on an idle row.
10. `docs/proposal.md`, the "Command center, view 1 (dashboard)" bullet (about line 566): say the Issues box shows open issues with at least one `ard:` label, idle rows show their furthest stage label (or `idle`), `+` means that stage label's state is done, and idle rows use a `-` mark; a closed issue leaves once any reader call sees it closed. Also fix any other text in docs/ that describes `+` as done (grep `docs/` for the glyph list).
11. Run `make lint test`.

### Network inputs
None.

### Test plan
- `TestDashRows` (`internal/ui/dashboard_test.go`): the eight cases in step 7; expected kinds, reasons and row count.
- `TestDashboardMarks`: busy fixture shows `- #538` / `idle`; no row says `done` unless its label state is done.
- `TestDashboardGolden`: regenerated for 80x24, 120x40, 160x45, idle and busy, and focus.
- `internal/servecmd/snapshot_cache_test.go`: `GetIssue` closed removes, open refreshes labels, error keeps cache, `ListIssues` closed removes.
- Edge cases: mixed-case label prefix; only non-role `ard:` labels (idle); two stage labels (furthest wins); nil cache.
- Command: `go test ./internal/ui ./internal/servecmd ./internal/snapshot`, then `make lint test`.

### Risk
Low. UI filtering and a cache pass-through; no migration, no protected paths, no public interface change (`cachingReader` only gains methods that the embedded `github.Reader` already declares). Concurrency: `IssueCache` is already mutex-guarded. The extra cache writes on `GetIssue` are in memory only. The owner choice on item 4 of the issue (stage label versus keeping `done`) is assumed to follow the proposal.

### Size
M (about 150 to 250 changed lines, plus regenerated golden files). Files: `internal/ui/dashboard.go`, `internal/ui/dashboard_test.go`, `internal/ui/testdata/dashboard-*.golden`, `internal/servecmd/snapshot.go`, `internal/servecmd/snapshot_cache_test.go`, `docs/proposal.md`.
