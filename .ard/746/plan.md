# Plan for #746

## Implementation

Placement follows the owner's decision in the comments: the label goes on **view 6 (Issue list)**, not view 2. View 2 (`stages-*` goldens) and view 1 stay unchanged. Both dependencies are on main (#745 `issues` loop, `intervals.issues` in `internal/config/defaults.go`; #780 view 6).

### Steps

1. `internal/ui/refresh.go` (new): pure `func refreshLabel(interval time.Duration, last time.Time, active bool, now time.Time, w int, ascii bool) string` (plain text, no styling) plus `func refreshStale(interval time.Duration, last, now time.Time) bool`.
   - Age uses a new compact helper `ageText(d time.Duration) string` (`12s`, `2m`, `1h5m`; existing `dur` in `view.go:29` gives `2m05s`, so it is not reused). Interval uses the same helper (`5m`).
   - Candidates, tried in order, first with `ansi.StringWidth <= w` wins; `""` if `w < 40`-style cutoff is applied by the caller (see step 3) and nothing fits:
     - Full: `issues ↻ 5m · 2m ago`; Short: `↻5m · 2m`; Age only: `2m`.
     - `active`: age part becomes `refreshing…` (full), and `…` is not used in short forms: short `↻5m · …`, age-only `…` (ASCII: `...`).
     - `last.IsZero()`: `not yet` (full), `↻5m · -` (short), `-` (age only).
     - `interval <= 0` (loop not wired): drop `↻` and the interval: `issues · 2m ago`, short `2m`... (no `↻` claim anywhere); fall back to the approvals interval only for the stale threshold, not for display.
     - Stale (`now-last > 2*interval`): the full form gets a second word, `issues ↻ 5m · 14m ago stale`; short and age forms carry no word (colour only).
   - ASCII: `glyph(ascii, "↻", "~")` (`glyph.go:20`), and `…` becomes `...`.
2. `internal/ui/refresh.go`: `func refreshInputs(m Model) (interval time.Duration, last time.Time, active bool)` reading only the snapshot: interval from `m.snap.Config.Intervals` entry named `"issues"` (`snapshot.NamedDuration`, `internal/snapshot/config.go:50,107`); `last` and `active` from the `m.snap.Ticks` entry with `Loop == "issues"` (`TickView`, `snapshot.go:177`): `End` when `Err == ""` and `End` non-zero, else `m.snap.OpenAsOf`; `active` = `Active`. Now = `m.snap.TakenAt` (Render stays pure; no `time.Now`). If the tick's last run failed, keep the previous good time via `OpenAsOf`.
3. `internal/ui/header.go`: extend `header2` (line 283; its only non-test caller is `frameTop`, `view.go:119`) so the right slot takes candidates instead of one string: add `func header2Label(m Model, w int, right func(room int) string) string`, or change the `right string` argument to `rights []string` tried longest first. In the existing variant loop, after the left text `l` is built, pick the first candidate with `width(l)+2+width(right) <= w`. Below 40 columns pass nothing. The label sits at the right edge of row 2, left of nothing else (the version is on row 1), so no `joinEnds` change is needed; the existing right-alignment code in `header2` already pads. Style: dim, `warnStyle` when stale (apply to the label after width selection).
4. `internal/ui/view.go:118` `frameTop`: when `m.view == 6` (and not on drill-in pages, which do not call `frameTop`), compute the candidates from `refreshInputs` and pass them to `header2`. Other views pass none, so their rows are byte-identical.
5. `internal/ui/issuelist.go:457` `ilTitleLine`: it already ends with ` · as of HH:MM:SSZ` from `OpenAsOf`. Keep it (do not touch, so the title/filter chips are unchanged) unless it duplicates confusingly; leave as is and note in Open issues.
6. Tests (see Test plan); regenerate goldens with `go test ./internal/ui -update`, then review the diff: only `issuelist-*` goldens (and any view-6 help/hold/approve variants) may change, with only header row 2 different.
7. `docs/proposal.md`: in the command-center paragraph (starts "Command center (#414)…", the "Row 2 is the health word…" sentence) add the view-6 refresh label `issues ↻ 5m · 2m ago`: its source (`intervals.issues`, the `issues` loop's last good tick end, else the cache's as-of stamp), states (`refreshing…`, `not yet`, `stale`, warn colour past twice the interval), width fallbacks (full, `↻5m · 2m`, `2m`, none below 40 columns) and the `~` ASCII form. Also amend the view 6 bullet ("Command center, view 6 …") to mention it. Edit with care: the lines are very long, use exact-string replacements.

### Network inputs

None.

### Test plan

Command: `make lint test` (focused: `go test ./internal/ui`).

- `internal/ui/refresh_test.go`, table test `TestRefreshLabel` on `refreshLabel` with a fixed `now`:
  - fresh: 5m interval, last 2m ago, w=40 → `issues ↻ 5m · 2m ago`.
  - mid-tick: active → `issues ↻ 5m · refreshing…`.
  - never: zero last → `issues ↻ 5m · not yet`.
  - stale: last 2.1× interval ago (10m30s) → contains `stale`; exactly 2× → not stale.
  - width steps: w=20 → full is 20 cells and fits; w=19 → `↻5m · 2m`; w=8 → short; w=7 → `2m`; w=2 → `2m`; w=1 and w=0 → `""`.
  - ASCII: `issues ~ 5m · 2m ago`, `...` for refreshing; check no non-ASCII runes.
  - interval 0 (loop not wired): no `↻`/`~` in any form, `issues · 2m ago`.
  - age formats: 12s, 2m, 1h5m, negative → `0s`.
- `internal/ui/header_test.go` (or `refresh_test.go`), view 6 at 80x24, 120x40, 160x45: row 2 of `frameTop` contains the label and `ansi.StringWidth` equals `w`; at 79 columns the short form appears; below 40 the label is absent; views 1–5 rows unchanged (no `↻` on view 2).
- Snapshot cases: an `issues` `TickView` with `End` newer than `OpenAsOf` wins; with `Err` set falls back to `OpenAsOf`; no tick and zero `OpenAsOf` → `not yet`.
- Goldens: regenerate `issuelist-*`; confirm `stages-*` and `dashboard-*` are unchanged.
- Failure cases: label never makes a row exceed `w`; no panic with empty `Config.Intervals`.

### Risk

Low. A UI-only change, read-only from the snapshot, no GitHub calls. `header2` is shared by every view, so its candidate-selection change is the one regression risk; the test that views 1–5 are unchanged covers it. No protected paths from `merge.protected_paths` are expected (`docs/proposal.md` is a doc; confirm against `.ard/config.yaml`). No migrations, security or concurrency impact.

### Size

M (about 250 changed lines including tests and regenerated golden lines). Files: `internal/ui/refresh.go` (new), `internal/ui/refresh_test.go` (new), `internal/ui/header.go`, `internal/ui/view.go`, `internal/ui/header_test.go`, `internal/ui/testdata/issuelist-*.golden`, `docs/proposal.md`.
