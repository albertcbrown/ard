# Plan for #1418

## UX

### Flows

**Focus**
- The page opens with Jobs focused, as today.
- `right` goes Jobs → Related → Description → Jobs, and `left` goes the reverse way. Both wrap. This is the screen order in every current layout (stacked, two columns, closed issue).
- Skip a panel that is not there: Related with no lines, Description beyond the closed-issue cache, or an empty body.
- Focused Description: heavy border (`g.heavy`) and `▸` (`g.ptr`) before the title. The Jobs and Related row markers are hidden.
- A refresh that removes the focused Description moves focus to Jobs.
- Back-navigation through related issues restores focus and scroll, as `backEntry` does today.

**Focused Description size**
- Unfocused: position and size as today.
- Two columns (width >= 120): it takes all the rows left in its column.
- Stacked: it moves to the top of the body, with outer height = min(content + 2, bodyH - 6), at least 5. The other panels follow in their usual order and are cut by `pack`. It goes back when focus leaves. This keeps it visible at 80x24, where it is otherwise cut off.

**Keys with Description focused**

| Key | Does |
| --- | --- |
| `up`/`down` (`move_up`/`move_down`) | scroll one line |
| `pgup`/`pgdn`, `ctrl+u`/`ctrl+d` | scroll one window less one line |
| `home`/`end` (new `issue_detail` `scroll_top`/`scroll_bottom`) | top / bottom |
| `enter` (`open`) or `f` (new `issue_detail` `full_screen`) | open the full-page view |

- With another panel focused, paging still scrolls the Description 5 lines, and `home`, `end` and `f` do nothing.
- `j`/`k` stay next/previous blocked issue.
- Scrolling clamps at both ends. The window is the number of rows actually drawn, not `panelRows`, so the last line is always reachable and the title is exact.

**Title** (focused or not, whenever not everything fits)
- `Description · 12–31 of 140` counts wrapped screen lines.
- The right of the title shows `↓ more` while lines remain below; nothing at the bottom.
- This replaces the `↑ N more / ↓ N more` row and the ` …` cut row in this panel.

**Full-page view** (new)
- Rows: title row, one heavy box filling the screen (same title and `↓ more`), footer. No state or meter row. Text wraps to width - 4.
- It opens at the source line that was first in the panel.
- It has its own scroll position. `esc` (or `f`) returns with Description focused and the panel scroll as it was before opening.
- Keys: `up`/`down` one line, paging a page, `home`/`end`, `o` open the issue, `?`, redraw, `q`, `ctrl+c`.
- Everything else is inert: `enter`, `left`/`right`, `j`/`k`, `a`, `t`, `h`, `H`, `O`, `c`.
- Text is the same `descAll` output (cleaned and neutralised, plain text). A refresh re-wraps it and clamps the scroll.

**Cut bodies**
The stored body is capped at 16 KB (`mirror.CutBody`) and `descAll` stops at 2000 lines. When either limit cut it, append the line under Messages, so the reader does not present a cut body as complete. Raising the limits is out of scope.

### Messages

**Titles**
- `▸ Description · 12–31 of 140` (focused), `Description · 1–7 of 140` (unfocused), `Description` (all fits)
- right label: `↓ more`
- ASCII mode: `-` for `·` and `–`, `v more` for `↓ more`

**Cut-body line** (dim, last line; `o` is the `open_browser` key)
`… the rest is not kept here; o opens the issue on GitHub`

**Empty body** (unchanged): `no description`

**Header hint**, width >= 100, Description focused
`esc back  left/right panel  ↑/↓ scroll  enter full page  j/k next blocked`
Other focus: unchanged.

**Footer**, Description focused
`esc back  left/right panel  ↑/↓ scroll  home/end  enter full page  ? all keys`
Other focus: unchanged. Confirm prompts replace it as today.

**Full-page view**
- Header: `ard › <repo> › #N  <title>` with right hint `esc back`
- Footer: `esc back  ↑/↓ scroll  pgup/pgdn page  home/end top/bottom  o browser  ? all keys`

Build all hints from the key map (`expandRow`), so rebinds show.

**Action descriptions** (`keymap.go`; names unchanged for existing actions)
- `panel_left`: `focus the previous panel`
- `panel_right`: `focus the next panel`
- `move_down`: `select the next row, or scroll the Description down a line`
- `move_up`: `select the previous row, or scroll the Description up a line`
- `scroll_top`: `scroll to the top of the Description`
- `scroll_bottom`: `scroll to the end of the Description`
- `full_screen`: `open or close the full-page Description`

**Help** (`detailHelp`; the same help shows over the full-page view). Replace the first three "Move" rows with:

```
  {panel_left}/{panel_right}            previous / next panel: Jobs, Related, Description
  {move_up}/{move_down}            select a row; on Description, scroll a line
  {paging}   scroll the Description (a page when it is focused)
  {scroll_top}/{scroll_bottom}             Description focused: top / bottom
```

Under "Look", add after the `{open}` row:

```
  {open} / {full_screen}          Description focused: read it full page
                     there: scroll keys and {open_browser} work; esc or {full_screen} returns
```

Change the `esc` row to `back one page: full page, the issue you came from, then the list`.

### Design files
- `.ard/1418/design/description-reader.md`
## Docs

Key names, action descriptions and behaviour come from `## UX`. If the implementation differs from it, document what the code does.

### Docs to change

- `docs/site/keys.md`, "All actions" table (checked against the registry by `TestRealKeysPageMatchesRegistry` in `internal/docscheck/keys_test.go`):
  - `issue_detail` `panel_left` / `panel_right`: "focus the previous panel" / "focus the next panel".
  - `issue_detail` `move_down` / `move_up`: "select the next row, or scroll the Description down a line" / "select the previous row, or scroll the Description up a line".
  - New `issue_detail` rows: `scroll_top` (`home`, "scroll to the top of the Description"), `scroll_bottom` (`end`, "scroll to the end of the Description"), `full_screen` (`f`, "open or close the full-page Description").
- `docs/site/command-center/issue-and-job-pages.md`, under "The issue page":
  - **Description** table row: the issue body as plain text; focus it to scroll or read it full page (link to the new subsection).
  - New subsection "Reading the description", after "What is on it", saying:
    - `right` cycles focus Jobs → Related → Description and wraps; `left` goes the other way. A panel that is not there is skipped.
    - On the focused Description, `up`/`down` scroll one line, `pgup`/`pgdn` (or `ctrl+u`/`ctrl+d`) one window less one line, `home`/`end` go to the top and bottom.
    - With another panel focused, the paging keys still scroll it five lines.
    - When not all of it fits, the title reads like `Description · 12–31 of 140` (wrapped screen lines), with `↓ more` while lines remain below.
    - When focused it gets more room: the rest of its column on wide terminals; on stacked layouts it moves to the top until focus leaves.
    - `enter` or `f` opens it full page. The scroll keys, `o` and `?` work there; `esc` or `f` returns with the Description focused and the panel scrolled as before.
    - ard keeps only the first 16 KB of a body, and the page shows at most 2000 lines. A cut body ends with a line saying so; `o` opens the issue on GitHub.
  - "Related issues", first bullet: replace with `left`/`right` moving focus between panels (link to the new subsection), keeping the sentence about the cursor marker for Jobs and Related. `enter`, `up`/`down` and `esc` bullets stay.
  - "What is on it", paragraph after the table: change "140 columns" to "120 columns" (`detailWide` in `internal/ui/detail.go`).
- `docs/proposal.md`:
  - "Key map actions", `issue_detail` bullet: add `scroll_top`, `scroll_bottom`, `full_screen`.
  - "Command center, issue detail (#901)": add that the Description is a scrollable focus stop with a line position in its title and a full-page view, still cleaned plain text.
  - "Related panel and back stack (#904)": `left`/`right` cycle Jobs, Related and Description, not only Jobs and Related.

### Docs not changed

- `docs/site/command-center.md`: its issue-page summary stays true and links to the page above.
- `docs/site/configuration.md`: remapping works the same; the new actions need no new syntax.
- `README.md`: it does not describe the issue page's keys.
- The in-app `?` help and key hints are code, covered by `## UX`.
## Implementation

### Steps

1. `internal/keymap/keymap.go` (~l.151-157): reword `panel_left` ("focus the previous panel"), `panel_right` ("focus the next panel"), the `issue_detail` `move_down`/`move_up` descriptions, as in `## UX`. Add `sc(ScreenIssueDetail, "scroll_top", "scroll to the top of the Description", "home")`, `scroll_bottom` (`end`) and `full_screen` (`f`, "open or close the full-page Description"). Check `keymap_test.go` for any rule on duplicate keys per screen (`f` is free on `issue_detail`; `ScreenLog` already uses `full_screen`/`f`, so reuse that action name only if the registry allows it per screen).
2. `internal/ui/related.go`: add `focusDesc = 2` beside `focusJobs`/`focusRelated`; update the `detailFocus` comment in `internal/ui/model.go:77`. New (in `detail.go`) `func (m Model) focusOrder() []int`, which returns the focus stops that exist now (Jobs; Related when it has lines; Description when the body is non-empty and not beyond the cache), in screen order Jobs, Related, Description. `panel_left`/`panel_right` in `internal/ui/keys.go:221-224` step through it with wrap. After a refresh, if the focus is no longer in `focusOrder()`, fall back to `focusJobs`.
3. `internal/ui/model.go`: new fields `descFull bool` and `descFullScroll int`. Reset them in `resetDetailPage` and `closeDetail`.
4. `internal/ui/detail.go`, scrolling: new `descWindow(m Model, bodyH int) int` giving the rows actually drawn for the Description (focused: the rest of its column in wide layouts, the stacked height min(content+2, bodyH-6), at least 5; unfocused: `panelRows`). Change `detailScrollBy` to clamp with that window instead of `panelRows`. New `detailScrollTo(top bool)`. In `keys.go` route `move_up`/`move_down`, `page_up`/`page_down` (focused: window-1; unfocused: 5 as now), `scroll_top`/`scroll_bottom` to the Description when `detailFocus == focusDesc`; `home`/`end`/`f` do nothing for other focus.
5. `internal/ui/detail.go`, rendering: in `renderDetail` replace the `descLines` "↑/↓ N more" row with a title of the form `Description · a–b of N` and a right label `↓ more`, built with `g` glyph helpers (ASCII: `-`, `v more`). The focused panel uses `g.heavy` and a `▸` (`g.ptr`) title prefix; hide the Jobs/Related row markers when Description is focused (line ~406 `jmark`). Focused layout: wide gives the Description column the remaining rows; stacked puts `pDesc` first in the `pack` list. Append the dim cut-body line when `descAll` hit its 2000-line limit or the body was cut at 16 KB (`mirror.CutBody`; find how to detect the cut, e.g. a length check against the cap constant). `descAll` should report the cut (new second return, or a new `descCut`). Update `descLines` and its tests accordingly.
6. `internal/ui/detail.go`, hints: Description-focused header hint (width >= 100) and footer per `## UX`, via `expandRow`. The footer is built at `internal/ui/view.go:172-174`.
7. Full-page view (new `internal/ui/descpage.go`): `renderDescPage(m Model, bodyH int) []string` draws the title row (`ard › repo › #N  title`, hint `esc back`), one heavy box filling the screen with the title and `↓ more`, wrapped by `descAll(body, width-4)`, and the footer. Hook into `view.go:305` (`case m.detail:`) before `renderDetail` when `m.descFull`. New `descPageKey` in `keys.go`: `up`/`down`, paging, `home`/`end`, `open_browser`, `help`, `quit`, `back` and `full_screen` (close), and ignore all other keys. `enter` (`open`) or `f` on a focused Description sets `descFull`, with the scroll starting at `detailScroll`. Closing keeps `detailFocus` and `detailScroll`. `back` while `descFull` must close the reader, not the page.
8. `internal/ui/help.go` (~l.504, `detailHelp`): replace the Move rows and add the Look rows per `## UX`; change the `esc` row. The same help shows over the full-page view (check `help.go:545`).
9. Docs per `## Docs`: `docs/site/keys.md` (checked by `TestRealKeysPageMatchesRegistry`, `internal/docscheck/keys_test.go`), `docs/site/command-center/issue-and-job-pages.md` (new "Reading the description", 140 -> 120), `docs/proposal.md`.
10. Tests and goldens (see Test plan). Regenerate goldens with the repository's existing update flag for `internal/ui` (find it in the test helpers next to `testdata/*.golden`) and review the diff by eye.

### Network inputs

None.

### Test plan

Command: `make lint test` (or `go test ./internal/ui ./internal/keymap ./internal/docscheck`).

- `detail_keys_test.go`: `TestDescFocusCycle`: right x3 from Jobs reaches Description and wraps to Jobs; left reverses; Related is skipped when empty; no Description for an empty body.
- `TestDescScrollKeys`: down/up by one, pgdn/pgup by window-1, end then home, clamped at both ends, last line reachable; with Jobs focused pgdn scrolls 5 and `home`/`end`/`f` are inert.
- `TestDescFullPage`: `enter` and `f` open; `esc` and `f` return; focus and `detailScroll` are unchanged; left/right/j/k/enter inert inside; `esc` goes back one page only.
- `TestDescFocusFallbackOnRefresh`: a snapshot that drops the body moves focus to Jobs. Back-navigation through Related restores focus and scroll.
- `detail_layout_test.go`/golden: focused Description, scrolled title (`12–31 of N`, `↓ more`), and the full-page view at 80x24 and 160x40; plus ASCII-mode title.
- Cut body: a body above 16 KB or 2000 lines shows the cut line; a hostile body (escape sequences, control characters) stays neutralised in the reader.
- `keymap_test.go` and `internal/docscheck` pass with the new actions; `help` golden updated.
- Edge cases: width < 100 (no header hint), height too small for the stacked focused size (the `bodyH-6` floor), a resize while the reader is open (re-wrap and clamp).

### Risk

Medium. A user-visible key map change in a UI package with many golden files, a new modal state that has to swallow keys, and new registry actions that the docs check enforces. Handling of untrusted text is the same `descAll` path, so security risk is low. No protected paths, migrations or concurrency. Overlaps with #1393 (keymap.go, internal/ui, keys.md, issue-and-job-pages.md) and #1378 (keymap.go, help.go, keys.go).

### Size

L: about 600 to 900 changed lines with goldens. Files: `internal/keymap/keymap.go`, `internal/keymap/keymap_test.go`, `internal/ui/{detail.go,keys.go,model.go,related.go,view.go,help.go}`, new `internal/ui/descpage.go`, `internal/ui/detail_keys_test.go`, `internal/ui/detail_layout_test.go`, `internal/ui/testdata/*.golden`, `docs/site/keys.md`, `docs/site/command-center/issue-and-job-pages.md`, `docs/proposal.md`.
## Requirements

### Requirements
On the issue page, the owner can read the whole stored description with the keyboard, either in its panel or full page. `## UX` gives the exact keys, sizes and wording; where `## Implementation` differs from it, `## UX` wins.

- The Description is a focus stop beside Jobs and Related. `left`/`right` cycle in screen order (Jobs, Related, Description), wrap, and skip absent panels. The page still opens on Jobs.
- Focused, it scrolls by line, by page and to either end, and gets more room so it is usable at 80x24.
- When not all of it fits, its title shows the line position, and `↓ more` while lines remain below.
- `enter` or `f` on it opens a full-page reader; `esc` or `f` returns.
- "The entire body" means all that ard stores and draws (16 KB, 2000 lines). A cut body says so and points to `o`.
- The text stays cleaned, neutralised plain text.
- Key hints, `?` help and docs describe the new behaviour.

### Acceptance criteria
1. From the issue page, `right` and `left` reach the Description and wrap in both directions; an empty or uncached Description and an empty Related panel are skipped.
2. The focused Description has the focused border and `▸`, and the Jobs and Related row markers are hidden.
3. With it focused, `up`/`down` move one line, `pgup`/`pgdn` and `ctrl+u`/`ctrl+d` move one window less one line, and `home`/`end` go to the top and bottom. Scrolling stops at both ends and the last line can be reached.
4. With another panel focused, the paging keys still scroll the Description five lines, and `home`, `end` and `f` do nothing.
5. When the text does not fit, the title reads like `Description · 12–31 of 140`, counting wrapped lines, with `↓ more` only while lines remain below.
6. At 80x24 the focused Description is visible on a blocked issue; when focus leaves, the usual layout returns.
7. `enter` or `f` on the focused Description opens a view using the full width and height, which can scroll to every stored line with the same keys.
8. `esc` or `f` in that view returns to the same issue page, with the Description focused and the panel scrolled as it was before opening.
9. Inside the view, `o` and `?` work, and page actions such as approve, pause or moving to another blocked issue do nothing.
10. A body cut by the storage or line limit ends with a line saying the rest is not kept and that `o` opens the issue on GitHub.
11. Escape sequences and control characters in a body are neutralised in both the panel and the full-page view.
12. The header hint, footer and `?` help list the new focus stop and keys, following any rebinding.
13. Goldens at 80x24 and 160x40 cover the focused Description, the scrolled title and the full-page view, and key tests are in `internal/ui/detail_keys_test.go`.
14. `docs/site/keys.md` and `docs/site/command-center/issue-and-job-pages.md` describe the behaviour, and `make lint test` passes.

### Out of scope
- Raising the 16 KB body limit or the 2000-line limit.
- Rendering Markdown, links or colour from the body.
- Scrolling or full-page reading for other panels or screens.
- Changing what `j`/`k` or the other existing issue-page actions do outside the cases above.
- The docked operator pane and its focus and zoom keys (#1393).
