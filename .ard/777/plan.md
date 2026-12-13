# Plan for #777

## Implementation

### Steps
Inventory (internal/ui/keys.go `handleKey`, `if m.cfgScreen` block): the config screen handles `c` and `esc` (close), `j`/`down` (scroll down), `k`/`up` (scroll up), `r` and `ctrl+l` (redraw, handled before the cfg block), `ctrl+c` (stop). Every other key is inert, including `?` today (asserted by `TestConfigKeyOpensAndClosesEverywhere` in config_test.go). No key needs a selection. Nothing on this page changes an issue, filters or runs anything, so those groups are left out. `q` is inert here (differs from other views, where it asks to quit); `esc`/`c` close the page instead of going back a level. Help must say both.

1. internal/ui/keys.go, `handleKey`: inside the `if m.cfgScreen` block, add `?` (opens help) without leaving the config screen: `case "?": m.help = true`. When `m.help` is already true inside that block, only `?` and `esc` close help (back to the config screen) and every other key except ctrl+c/r/ctrl+l is inert. `esc` must close help first, not the config screen. Reason: `?` must work here.
2. internal/ui/view.go, `Render`: test `m.help` before `m.cfgScreen` in the switch, so help draws over the config screen. `renderHelp` takes its lines from `helpLinesFor(m)`: new, returns `helpLines(cfgHelpView)` for the config screen. Use a new const `viewConfig = 0` (new; not a switchable view) or a `helpConfig()` function, whichever fits #743's `helpFor(view int)`. Keep the glossary ("Blocking reasons") out of this page's help, since the page has no blocking reasons.
3. internal/ui/help.go: add `configHelp []helpSection` (new) and make `helpFor` return it for the config key. Sections in #743 style, plain words: intro "Config (c): how this serve is set up. Read-only: nothing here changes GitHub or settings."; "Move": `j/k  down/up  scroll the rows`; "Look": none (omit group); "Other": `?  this help (esc or ? back to config)`, `esc  c  close the config screen`, `r  ctrl+l  redraw`, `ctrl+c  stop now`. Add one row noting `q` and the view keys do nothing here, and that `+ -`, `p`, `R`, `o` etc. do nothing here. Do not list keys that do nothing. Omit the empty groups from the issue's list (Look, Change, Filter, Run); mention that in the PR.
4. internal/ui/config.go, `renderConfig`: show the page footer. The page has no footer row, so put the hint in the bottom border: `╚═ j/k scroll  esc close  r redraw  ? all keys ═╝`, built like the top border with `ansi.StringWidth`, and dropped to `╚════╝` when the width is under the text (min width is `minWidth` in view.go; check it fits 80 cells: the hint is about 45 cells). Also add a const `configFooter` so the test can read it.
5. internal/ui/help_test.go and config_test.go: update `TestConfigKeyOpensAndClosesEverywhere` (`?` now opens help, `esc` returns to config, then `c`/`esc` closes), add the new tests (see Test plan).
6. Regenerate goldens: `go test ./internal/ui -run 'Config|Help' -update`, review the diff of testdata/config-*.golden and any help golden (testdata/*-help.golden is view help; should not change). No network.
7. docs/proposal.md, command center paragraph (the line starting `Command center (#414)` with "Keys: `?` opens a full-screen help"): say `?` on the config screen shows that page's keys only (Move, Other), `j`/`k`/arrows scroll, `esc`/`c` close, `r`/Ctrl-L redraw, other keys inert, and the new bottom-border footer. Edit this sentence only (see Risk about conflicts).

### Network inputs
None.

### Test plan
Command: `go test ./internal/ui/...` then `make lint test`. Files: internal/ui/help_test.go, config_test.go.
- `TestConfigHelpMatchesHandler` (table): list of keys the handler accepts on the config screen (`c`, `esc`, `j`, `down`, `k`, `up`, `?`, `r`, `ctrl+l`, `ctrl+c`) and for each assert it changes state or returns the cmd (scroll, close, help, ClearScreen, Quit); a list of keys that must be inert (`q`, `o`, `a`, `h`, `H`, `t`, `n`, `p`, `+`, `-`, `R`, `enter`, `1`..`5`, `tab`) with state unchanged. Then assert every key in the table appears in `helpLines(config)` using `helpListsKey` and no inert key appears.
- `TestConfigHelpOpensAndReturns`: from the config screen `?` shows help text with "Config" and no `[ / ]`, `esc` returns to config (cfgScreen still true), `c` then closes it.
- `TestConfigFooterWidth`: footer shown at 80x24, every row 80 cells (`ansi.StringWidth`), contains `? all keys`.
- Edge: 80x24 and 18x8 (too small → "terminal too small" unchanged); scrolled config with help open then closed keeps `cfgTop`.
- Goldens: config-docker-80x24, config-host-80x24, config-docker-160x45, config-host-160x45 regenerated; add `config-help-80x24.golden`.
- Failure: update the old assertion in `TestConfigKeyOpensAndClosesEverywhere`.

### Risk
Low to medium. Key handling in `handleKey` (ordering of the help and config blocks) is the only logic change. No protected paths (.ard/config.yaml, .github/) are touched. No migrations, no security-sensitive code, no concurrency. Open issues #770 to #776 edit the same files (help.go, help_test.go, keys.go, view.go, docs/proposal.md); expect merge conflicts, so keep edits local and land one at a time.

### Size
M. Files: internal/ui/help.go, keys.go, view.go, config.go, help_test.go, config_test.go, testdata/config-*.golden (plus a new golden), docs/proposal.md.
