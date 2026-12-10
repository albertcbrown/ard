---
role: engineer
status: done
attempt: 1
---
Adds the master-detail view as the default view 3 in `internal/ui`: grouped issue list, tabbed detail, three width layouts, an ASCII glyph fallback, and goldens at 80x24, 120x40 and 160x45. Size L, risk medium because the default view change rewrites existing goldens.

## Open issues
- View 3 is already the default (`New` sets `view: 3`), but today it draws the shared body; the plan changes what the default looks like and regenerates the existing goldens.
- The snapshot holds no text of ard's last PR comment, and the UI makes no GitHub calls. The Why tab will use the blocking reason and its clear action instead; a maintainer should confirm.
- The frames show keys `R` (re-run) and `l` (log) with no existing action behind them. The plan renders hints only for keys that work; a re-run action is a separate decision.
- Tab switching inside the detail pane conflicts with `tab` as the view switch; the plan proposes `h`/`l`-style keys or `[`/`]` for detail tabs, to be confirmed.
