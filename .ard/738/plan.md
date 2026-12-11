# Plan for #738

## Implementation

### Steps

1. `internal/ui/eta.go` (new): the shared formatter, which #737 reuses. First check whether #737 already added one (`git log origin/main`, grep `internal/ui` for a remaining-time helper); if so, reuse it and only adjust it to this format.
   - `func remaining(d time.Duration) string`. Negative values clamp to 0. Round to whole seconds. Output: `<60s` → `6s`; `<1h` → `1m 4s`; `<24h` → `2h 5m`; else `1d 3h`. Whole-unit boundaries are `59s`, `1m 0s`, `1h 0m`, `1d 0h`.
   - `func etaRemaining(e snapshot.ETA, now time.Time) string`. It returns `~`+remaining(e.At.Sub(now)). If `e.PastMedianAt` is non-zero it returns `overdue `+remaining(now.Sub(e.PastMedianAt)). It does not handle unknown: callers keep `~?`.
   - `func absUTC(t time.Time) string` returns `15:04Z`.
   - Absolute-time choice, the same in every view: no suffix in the list and panel views (dashboard, calm, stages, master-detail). The detail page (`detail.go` thenLine) shows the dim suffix ` (23:41Z)`. Overdue entries get no suffix.
   - Rationale: the 80-column layouts have no room.
2. `internal/snapshot/eta.go`: add `PastMedianAt time.Time` to `ETA`, with the doc comment "zero unless a running job has outlasted its median; the moment it did". In `RunningETA`, when `ok && elapsed > median`, return `ETA{At: now, Known: true, PastMedianAt: now.Add(-(elapsed - median))}`. `At` keeps its clamp, so `timeline.go:260` and the dashboard max logic are unchanged. `snapshot.go:510` needs no change.
3. `internal/ui/model.go` / `view.go`: the render path needs a live `now`. Add `func (m Model) renderNow() time.Time { return m.clock() }`. The snapshot is refetched every `RefreshEvery`, so `m.clock()` ticks even between snapshots. Existing `countdown` keeps `s.TakenAt`; do not change it.
4. `internal/ui/dashboard.go:364-388` (`runningRows`, which already takes `now`, so pass `m.clock()` in the caller if it currently passes `TakenAt`). Keep the max-ETA logic. Replace the final `Format` with `"ETA all clear  " + etaRemaining(ETA{At: eta}, now)`. If any running job is overdue and is the latest ETA, show its `overdue …`. Keep `~?` and `n/a` as they are.
5. `internal/ui/masterdetail.go:483-492` `etaText`: add a `now time.Time` parameter (caller at `:426` passes `m.clock()`). Known: `"running, ends in "+etaRemaining(...)`, e.g. `running, ends in ~6s`; overdue gives `running, overdue 2m 10s`.
6. `internal/ui/calm.go:161-162`: `l += "  ETA " + etaRemaining(q.ETA, now)`. Thread `now` from `renderCalm` (`calmOthers(s)` becomes `calmOthers(s, now)`).
7. `internal/ui/detail.go:146-163` `thenLine`: take `now`. `eta = etaRemaining(q.ETA, now) + dim(" (" + absUTC + ")")` and the label reads "ETA after acting ~3m 10s (23:41Z)". Update the caller in `renderDetail`.
8. `internal/ui/stages.go:70` `etaAt`: also switch to `etaRemaining`. The issue does not list it, but it prints the same UTC ETA and would otherwise be inconsistent. `buildStages(s)` needs a `now`; it also has callers in `model.go` (`clampStage`), so pass `m.clock()` there.
9. `docs/proposal.md`: update the ETA wording to describe the remaining-time form (`6s` / `1m 4s` / `2h 5m` / `1d 3h`), `overdue …` and the unchanged `~?` / `n/a`. Find the paragraph with `grep -n "ETA" docs/proposal.md` (and `docs/site/` if it mentions it).
10. Tests and goldens (see below). Regenerate goldens with the repository's existing update flag (check the `-update` flag in `internal/ui/*_test.go`) after setting a fixed clock.

### Network inputs
None.

### Test plan
Command: `make lint test` (or `go test ./internal/ui/... ./internal/snapshot/...`). No network.
- `internal/ui/eta_test.go` `TestRemaining` (table): 0s→`0s`, 1s→`1s`, 59s→`59s`, 60s→`1m 0s`, 64s→`1m 4s`, 59m59s→`59m 59s`, 1h→`1h 0m`, 2h5m→`2h 5m`, 23h59m→`23h 59m`, 24h→`1d 0h`, 27h→`1d 3h`, negative→`0s`.
- `TestETARemainingTicks`: same snapshot, `m.now` at T and T+1s, so the output differs by one second (`~1m 4s` then `~1m 3s`). In `internal/ui/dashboard_test.go` and `masterdetail_test.go`.
- `TestRunningETAOverdue` in `internal/snapshot/eta_test.go`: elapsed beyond the median gives `PastMedianAt` = now − (elapsed − median) and `At` = now. Elapsed under the median leaves it zero. Unknown (`ok` false) gives a zero ETA.
- UI overdue test: an ETA with `PastMedianAt` renders `overdue 2m 10s` and advances with `m.now`.
- Unknown and none unchanged: `~?`, `n/a`, `running, estimate unknown`, `ETA ?`.
- Goldens: the files in `internal/ui/testdata` containing `ETA` or `~HH:MMZ` (dashboard, detail, view3, stages, runnow, plus the unnamed 120x40/200x60 files). Make the golden helpers set `m.now` to the fixture's `TakenAt`, the same way `controls_test.go:41` injects it. Without that the output depends on real time.
- Edge: ETA in the past but not overdue (a late queue) gives `~0s`.

### Risk
Low. UI-only rendering plus one additive snapshot field. No protected paths (`.github/`, `.ard/*`) are touched. No migration, no concurrency. Many goldens change, so review them. `now` threading touches several render signatures; they are internal.

### Size
L: roughly 700 changed lines, mostly regenerated goldens. Files: `internal/ui/{eta.go,eta_test.go,dashboard.go,masterdetail.go,calm.go,detail.go,stages.go,model.go,dashboard_test.go,masterdetail_test.go,detail_test.go,stages_test.go}`, `internal/ui/testdata/*.golden`, `internal/snapshot/{eta.go,eta_test.go}`, `docs/proposal.md`.
