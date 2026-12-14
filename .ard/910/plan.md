# Plan for #910

## Implementation

Decision: the search-mode entry key is `ctrl+f` (free in every keymap screen, no clash with help `?`); inside the input, `tab` switches filter ↔ search. `n`/`N` jump between matches in either mode.

### Steps
1. `internal/keymap/keymap.go` (ScreenLog block, ~l.117–127): register new actions `filter` (`/`), `search` (`ctrl+f`), `match_next` (`n`), `match_prev` (`N`), all new. Check `keymap_test.go` (Validate, duplicate keys) still pass; `/` is already used on ScreenAgents/ScreenIssueList only, not ScreenLog. Reason: the registry is the source of key labels for hints and help.
2. New `internal/ui/logfilter.go`: 
   - `type filterMode uint8` (`filterOff`, `filterHide`, `filterMark`) and `type logFilter struct { input string; typing bool; mode filterMode; re *regexp.Regexp; pat string; err string }` (new).
   - `compileFilter(s string) (*regexp.Regexp, string)`: `Clean`, cap at 200 runes, `regexp.Compile("(?i)"+s)`; on error return a `Clean`ed, rune-capped message; empty input means no filter.
   - `(*logFilter) key(k tea.KeyPressMsg) (done bool)`: enter keeps (invalid pattern: set `err`, keep old `re`), esc cancels typing, backspace, tab toggles hide/mark, text appended after `Clean`, cap 200 runes (mirror `issueListKey`, issuelist.go:~200).
   - `highlightLine(clean string, re *regexp.Regexp) string`: match on the cleaned text, skip empty matches, extend match edges to grapheme boundaries (`github.com/charmbracelet/x/ansi` grapheme width/`uniseg` already in go.sum via x/ansi; check go.mod before use), style matches with a new `matchStyle`; returns styled text. It is the last step before `ansi.Wrap`/`ansi.Cut`; styled text never goes through `Trunc`/`Clean`.
   - `matchLines(lines []string, re) []int` for `n`/`N` (match positions by line index of the filtered/unfiltered lines).
3. `internal/ui/model.go`: add `logFilter logFilter` to `Model` (shared like `logPrefs`, kept for the session; filter cleared on job switch where `logVP` is reset, logtab.go:~120, jobpage and scannerpage open).
4. `internal/ui/logtab.go`, `jobpage.go`, `scannerpage.go`: apply the filter in each line builder *after* items are built and *before* wrapping: `renderLogItems` (hide mode drops items whose `Clean(text)` (plus label) does not match; mark mode styles matches), `jobLines`/`jobLogBody`, `scLines`. Keep the seq of kept lines so anchored follow still works. For transcript mode in `renderLogMode` apply the same filter to its lines. Raw mode (`v`) filters the raw text. Wrap or `ansi.Cut` (`cutPad`, `sideLine`) must handle styled text: change `sideLine`/`cutPad` callers to cut the clean text and then apply highlight on the cut piece (or highlight first and use `ansi.Cut`), never `Trunc`.
5. Cache keys: add `m.logFilter.pat` and `m.logFilter.mode` to the key in `logAllLines` (logtab.go:~278), `jobLinesKey` (jobpage.go:~609); give the scanner run log a `linesCache` key too (new field on Model next to `jobCache`, created in `New`, model.go:265) so highlight rebuilds only on change.
6. Key capture: in `keys.go` `handleKey` (l.~80, next to the view 6 input catch) add a branch: when `m.logFilter.typing` and a log view is showing (`m.logActive()`, or `m.jobPage && m.jobView`, or `m.scPage && m.scLog`) call `m.logFilter.key(k)` and return, so `q`, digits and `esc` are text/cancel; `ctrl+c` and redraw stay before it. Start typing from `/` and `ctrl+f` in `logKeyPress` (logtab.go:~425), `jobKey` and `scannerKey` via `logAct` (add `filter`, `search`, `match_next`, `match_prev` to the `logAct` switch, logview.go:~241). `n`/`N` move the viewport with `setTop(seqs, idx)` to the next/previous matching line relative to `top` (wrap around), only in mark mode or with a filter active.
7. `esc` order: in the three `back` handlers (logtab.go:~432, jobpage.go:~190, scannerpage.go:~250) put "active filter → clear it" ahead of the existing full-screen case, giving typing → filter → full screen → file/log view → page.
8. Footer/hints: show the active filter beside the footer (`/pattern` or `search: pattern`, cleaned, truncated; the error shown dim) in the Log tab marker row (`markerRow` in logtab.go `logTabLines`), `runLogView` and the job page marker row; add `/ filter` to `hints()` (masterdetail.go:~535), `jobpage.go:~258` hint and `help.go` (~l.311, ~l.415) texts. Keep `mdFooter` within 80 cells.
9. `docs/proposal.md`: update the view 3 Log tab, job page and scanner page key lists for `/`, `ctrl+f`, `n`/`N`, filter display and esc order (this part only; `m` marks and other parts stay for their issues).
10. Tests and goldens (below), then `make lint test`.

### Network inputs
None.

### Test plan
Run `go test ./internal/ui/... ./internal/keymap/...` then `make lint test`. Add to `internal/ui/logfilter_test.go` (new) and extend `logtab_test.go`, `jobpage_log_test.go`:
- `TestCompileFilter` (table): valid `err.*x` matches `ERR foo X` (case-insensitive); invalid `(` returns a cleaned error and the old filter is kept; empty input clears; 300-rune input capped to 200; pattern with escape sequences is cleaned; empty-match pattern `x*` highlights nothing and does not hang.
- `TestFilterInputCapturesKeys` for each of view 3 Log tab, job page file view, scanner page log: `/` then `q`, `1`, `s`, `esc` leave the model on the same view and add text / cancel; `enter` keeps the filter.
- `TestFilterHidesLines`, `TestSearchKeepsLines` (all lines stay, matches styled), `TestSearchNextPrev` (`n`, `N`, wrap-around, no match = no move), `TestFilterRawMode` (`v` raw filters raw text), `TestFilterKeepsAnchor` (autoscroll off, position stable when filter changes/new lines arrive).
- `TestHighlightOrder`: highlighted text through wrap and `cutPad` keeps styling intact, no split grapheme clusters (emoji ZWJ, combining marks, wide runes), no `Trunc` on styled text.
- `TestEscOrder`: typing → filter → full screen → file view → page.
- `TestLogCacheFilterKey`: builds counter unchanged on scroll, increments on pattern or mode change.
- Goldens (`-update` flag as in jobpage_log_test.go:269): view 3 Log tab at 120 columns with filter and with search; job page and scanner page at 80 and 120 with an active filter; footer with the active filter.
- Keymap tests: `Validate` passes with the new ScreenLog actions; `ctrl+f` and `/` have no clash.

### Risk
Medium. Touches shared viewport code used by three views and the early key dispatch (a bug could swallow keys or trap the user in typing). No migrations, no protected paths (the repository's `merge.protected_paths` are `.github/`, CODEOWNERS, CLAUDE.md and similar; none touched), no concurrency beyond existing Model copying (the cache is shared by pointer, so keys must include all inputs). Security-sensitive: untrusted log text and user regexes must be cleaned before display; RE2 has no catastrophic backtracking.

### Size
L (about 600–900 changed lines including goldens). Files: internal/keymap/keymap.go, internal/ui/logfilter.go (new), logfilter_test.go (new), logview.go, logtab.go, jobpage.go, scannerpage.go, keys.go, model.go, masterdetail.go, help.go, testdata/*.golden (new), docs/proposal.md.
