# Plan for #674

## Implementation

### Steps
1. `internal/ui/calm.go` (new): `renderCalm(m Model, w, bodyH int) []string`, the pure renderer for view 5. Reads only `m.snap`: `Idle` (`snapshot.Idle`: Code, Text, Count, YouApprovals, YouNeedsHuman) and `Running`/`Pool` for the status sentence; `NeedsYou` (`snapshot.NeedsItem`: Code, Issue, Title, Text, Clear) and `Open` (`OpenIssue.Block`) for the Do next card and lists; `PRHolds`, `Queued`, `Paused` for "Waiting on others"; `Ticks` (`TickView`) through the existing `countdown` for the tick lines; `Spend.Session` and `Issues` (`IssueView`, per-issue cost) for the session line. Every outside string goes through `Clean`/`Trunc`; every row through `fit`.
2. Same file, helpers (new): `calmStatus(s snapshot.Snapshot) (head, why, timers string)` for the one status sentence plus timers; `oldestBlock(s snapshot.Snapshot) (snapshot.NeedsItem, bool)` picks the oldest block (use the `NeedsYou` order if it is already oldest-first; otherwise the lowest issue number, and say so in a comment); `calmCard(it, w, utf8)` draws the bordered "Do next" card (`╭─╮│╰╯`, ASCII `+-|`) with reason from `Text`, action from `Clear`, and hints `enter: full reason`, `o: open`.
3. Same file, layouts by `w`: `>=140` wide (card centred at an indent of 30, "Also waiting on you", "Waiting on others", Running used/max with `○`/`●` slots, "Next ticks" with the housekeeping line, "This session"); `100..139` two-column stack (same sections in a narrower 2-column arrangement); `<100` narrow (one-line summary rows as in the 80x24 frame, short ticks and session lines). Marks: `!` red, `?` yellow, `~` blue, `●` green, `+` dim, styled with new lipgloss styles beside `dimStyle` in `view.go`; the mark characters are always drawn, so colour is never the only signal.
4. Glyph fallback: ambiguous-width glyphs (`●○╭╮╰╯│─▲→·`) become ASCII (`*o+-|^>.`) when `LANG`/`LC_ALL`/`LC_CTYPE` do not contain UTF-8. Read the env once in `New` (`model.go`) into a `Model.ascii bool` field so `Render` stays pure; tests set it directly. #670-#673 plan the same field; whichever merges first owns it and the others reuse it (new helper `glyphs(ascii bool)` in one shared file, not per view).
5. Selection: `j`/`k` (existing `move` in `keys.go`) walk the NeedsYou items shown by this view, not `snap.Issues`. Add `Model.calmSel` or reuse `m.selected` with a view-5 branch; the Do next card shows the selected item, defaulting to the oldest block. `enter` toggles an expanded card (full `Text`, `Clear` and the last closeout from `OpenIssue.Closeout`); `esc` collapses. `o` (and `a` when the item is a queued approval) must act on the same item: add `func (m Model) selectedIssue() int` in `keys.go` and use it in the `a` and `o` cases. Show only hints for keys that work (`R` re-run is not implemented; leave it out of the card).
6. `internal/ui/view.go`: in `Render`'s default branch call `renderCalm` when `m.view == 5`; other views keep their own renderers. Keep the shared frame (`frameTop`, `footer`) unchanged: the issue's vim status line is already represented by the frame, per the lead's note; do not grow the frame. Add the new key hints to `helpText`.
7. `internal/ui/ui_test.go` and `internal/ui/testdata/`: idle and busy fixtures for view 5; goldens `calm-idle-80x24`, `calm-idle-120x40`, `calm-idle-160x45`, `calm-busy-*` (use the `-update` flag, then review the diff). The existing goldens use the default view 3 and should not change.

### Network inputs
None.

### Test plan
Command: `make lint test` (`go test ./internal/ui` while working).
- TestCalmGolden (`ui_test.go`): idle and busy at 80x24, 120x40, 160x45; `checkFrame` row count and width, golden match.
- TestCalmOldestBlock (`calm_test.go`): fixture with several NeedsYou items gives the oldest in the card, the rest in the lists.
- TestCalmKeys: on view 5, `j`/`k` clamp at the ends and change the card; `enter` expands, `esc` collapses; `o` opens the selected issue's URL.
- TestCalmBreakpoints: 139/140 and 99/100 pick the right layout.
- TestCalmASCII: `ascii=true` output contains none of `●○╭╮╰╯│─▲→`.
- Edge/failure: empty snapshot (calm sentence, no card), zero tick times, 500-char CJK and ANSI-escape titles (`stress`), 18x8 shows "terminal too small", the selected item vanishing after a refresh.

### Risk
Low to medium. Pure UI code in `internal/ui`; no protected paths, migrations, concurrency or security-sensitive code except that issue titles are untrusted (covered by `Clean`). Merge conflicts with #670-#673 on the `Model` fields, the `Render` dispatch and the glyph helper.

### Size
M to L. Files: `internal/ui/calm.go` (new), `calm_test.go` (new), `model.go`, `view.go`, `keys.go`, `ui_test.go`, six new `testdata/calm-*.golden`.
