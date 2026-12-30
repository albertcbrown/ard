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
