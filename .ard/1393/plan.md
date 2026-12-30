# Plan for #1393

## Design

### Approach

This is slice P1 of the #1388 design (`.ard/1388/plan.md`): the dock only. No `internal/operator` package, agent, feed, budget, header spend or `operator.*` config block.

**Height budget in one place.** Screens have no per-screen `View`; they all read `m.width` and `m.height` inside `ui.Render`. So do not change renderer signatures.
- Keep the terminal height in a new `Model.termHeight`. A new `Model.relayout()` sets `m.height` to the rows above the dock. Call it on `tea.WindowSizeMsg`. Existing renderers and scroll maths then work unchanged.
- `Render` draws the current screen at `m.height`, then appends the dock rows. Move today's body of `Render` into a helper for this.
- Dock rows, with `t` = terminal rows: `max(8, t*30/100)` when `t >= 20`; 1 status line when `minHeight < t < 20`; none when `t <= minHeight` or the width is under `minWidth`.
- Help is the exception: when `m.help`, `Render` uses the full `termHeight` and draws no dock. Every other screen, config and dialogs included, keeps the dock.
- Zoom does not change `m.height`, so the hidden screen's scroll state is untouched. `Render` draws the pane over `termHeight-1` rows plus one footer row (quit prompt, toast or status, else `esc restore  ? help  q quit`).

**Opt-in on the model.** A new `Model.WithOperator(persona bool)` enables the dock. `ui.New` alone has no dock, so existing tests and goldens stay as they are. `servecmd` calls it when `ui.operator` is on.

**Keys.**
- New global actions in `keymap.buildActionTable`: `operator_zoom` on `z` ("zoom or restore the operator pane") and `operator_focus` on `:` ("type to the operator"). Neither key is in the defaults today.
- Focused input is checked in `handleKey` directly after `ctrl+c`, before the search, filter and redraw branches. It takes every key. Only `esc` (unfocus, and restore if zoomed) and `ctrl+c` leave.
- `tea.PasteMsg` (not handled today) goes to the input when focused. Newlines and tabs become spaces, and the text goes through `Clean`.
- The input is a placeholder that edits text: printable text from `k.Text`, `space`, `backspace`, `delete`, `left`, `right`, `home`, `end`, `ctrl+u` to clear, 4000 characters at most, one row scrolling sideways. `enter`, arrows up/down and paging do nothing.
- Add the input's fixed literals to `literalAllow` in `keyliterals_test.go`.
- Unfocused `z` and `:` are handled after the redraw branch and before the config screen branch. They apply only when there is no help overlay, starter dialog or pending y/N prompt. The issue list search and filter bar and the log filter keep taking them as text, as they do any key. Resolve them against the keymap scope of the screen in effect, so per-screen rebinds work.
- While zoomed and unfocused, only `z`, `esc`, `:`, `?`, `q`, redraw and `ctrl+c` act. No key acts on the hidden screen.
- On a collapsed pane, `:` zooms and focuses. A resize that collapses a focused pane zooms it. A resize that removes the dock clears focus and zoom.
- With `ui.operator: off`, `z` and `:` only show the toast `operator is off (ui.operator: off)`, and there are no operator footer hints or help rows.

**Pane content.** Title row (a rule reading `operator`, with the hints `: type  z zoom`, `enter send  esc back` or `: type  z restore`), an empty conversation area and one input row. ASCII separators when `m.ascii`.

**First-run hint.** When the persona is missing, the pane still docks, zooms and takes focus. The first conversation row reads ``operator: run `ard init` to add the operator persona``, and the collapsed line shows the same text. This follows the issue. It differs from the #1388 UX section, which replaces the pane with one line and blocks `z` and `:`; that would make the dock unreachable until a persona exists.

**Hints and help.** Put `: operator  z zoom` at the right of every screen's footer row, using the effective keys. Cut the screen's own hints first; prompts and toasts keep the whole row; drop the hint if it cannot fit. Apply it once where `Render` places the last row, and add it to `configFooter` for the config screen. Every help page gets a short `Operator` section directly under its intro, listing `{operator_focus}`, `{operator_zoom}` and `esc`.

**Config.**
- New `ui.operator`, a string `on` or `off`, default `on`, any other value an error. It follows `display.timezone` through parse, apply, render and `Keys()`.
- New `Resolved.OperatorPersona`: true when `.ard/agents/main` is a directory in the loaded tree. Add `.ard/agents` to `SourcePaths()` so the origin/main snapshot holds it. Keep it out of `SharedSourcePaths()`, which today is `SourcePaths()[1:]`. Loading the persona files is #1395 and #1394/#1396 work, not this slice.
- `servecmd` reads both values once at start, like the key map. With a nil config the operator is on and the persona missing.

**Existing tests that must change.** `internal/ui/keys_remap_test.go` binds `open` (global) and `sort_reverse` (issue list) to `z`, which now conflicts. Give them another free key. Check the `z` rows in `internal/config/keyboard_test.go` too. Do not weaken `keymap.Validate`.

### Affected modules

- `internal/ui`:
  - new `operator.go`: state, layout, keys, pane rendering, `WithOperator`.
  - `model.go`: `termHeight`, resize, paste.
  - `keys.go`: `handleKey`.
  - `view.go`: `Render`, footer hint.
  - `help.go`: the `Operator` section.
  - `config.go`: `configFooter`, and an `operator  on|off` row.
  - tests: new `operator_test.go` with `checkFrame` and goldens at 80x24, 120x40, 160x40 and a short height such as 80x16, driven by `tea.WindowSizeMsg`; also `keys_remap_test.go`, `keyliterals_test.go`.
- `internal/keymap/keymap.go`: the two actions.
- `internal/config`: `raw.go`, `types.go`, `defaults.go`, `render.go`, `keys.go`, `load.go` (persona check), `source.go`, and their tests.
- `internal/servecmd`: `serve.go` and `ui.go` (`runWithUI` passes the two values to `WithOperator`).
- Docs, only what this slice ships:
  - `docs/site/command-center.md`: dock, collapse, focus, zoom, first-run hint, off.
  - `docs/site/keys.md`: both actions (checked against the registry by `internal/docscheck`).
  - `docs/site/configuration.md`: `ui.operator`.
  - `docs/proposal.md`: command center section, "Key map actions", configuration YAML.

### ADR
ADR needed: no. It adds a pane, two key actions and one config key without reversing a recorded decision.
## UX

Mock-ups are in `.ard/1393/design/dock.md`. Layout, sizes, key dispatch and opt-in are as in `## Design`; this section adds what the user sees. Keys shown as `:` and `z` are always the effective `operator_focus` and `operator_zoom` keys. `esc` and `ctrl+c` are literal.

### Flows

**Docked.** The screen renders in the rows above, its own footer included. The pane is under it: a title row, empty conversation rows, one input row. At 24 rows the pane is 8, at 40 rows 12. From 9 to 19 rows it is one line. At 8 rows or fewer, or under 20 columns, there is none. The `?` help overlay hides it.

**Focus.** `:` moves typing into the input row and shows a cursor. Every key is text, `q`, `?` and `z` included. `enter`, `up`, `down`, `pgup` and `pgdown` do nothing in this slice, and `enter` keeps the text. `esc` leaves, restores a zoomed pane and keeps the unsent text. `ctrl+c` stops as usual. On a one-line pane, `:` zooms and focuses.

**Zoom.** `z` gives the pane the whole screen; `z` or `esc` restores it.

**Footer row of the screen.**
- Unfocused: `: operator  z zoom` at the right edge of every screen's last row, the config screen's bottom border included. A blank last row shows the hint alone.
- Narrow: the screen's own hints give way first, as whole items from the right. `? all keys` or `? help`, and the `quit` item, are kept. If the operator hint still does not fit, drop it.
- A y/N prompt, quit prompt, toast or status keeps the whole row. The starter dialog shows no operator hint, because the keys do not work there.
- Focused: the row is replaced by the focused footer (see Messages), since the screen's keys are inert. A toast or status still takes the row.

**Persona missing.** Same keys and sizes. The hint is the first conversation row, wrapped rather than cut; on a one-line pane it replaces the word `operator`.

**Off.** No pane, footer hint or help section. `:` and `z` show the "off" toast.

### Messages

Title row: a rule `── operator ───…─── <hints> ──` (`-` when `m.ascii`). `<hints>`:
- unfocused: `: type  z zoom`
- focused (docked or zoomed): `esc back`
- zoomed, unfocused: `: type  z restore`

Do not show `enter send`: nothing is sent until the agent exists. When the width is too small, drop the hints and keep `operator`.

Input row, prefix `> `:
- unfocused, empty: `: to type` (dim)
- unfocused, with text: the text, no cursor
- focused: the text then `█` (`_` when `m.ascii`); when empty, the cursor then `ask the operator (esc to leave)` (dim)

One-line pane: `operator` at the left, `: open  z zoom` at the right. No state or cost in this slice. Drop the right part if it does not fit.

Persona missing: ``operator: run `ard init` to add the operator persona``

Focused footer: `typing to the operator  esc back  ctrl+c stop`

Zoomed, unfocused footer: `esc restore  ? help  q quit` (effective `help` and `quit` keys)

Off toast: `operator is off (ui.operator: off)`

Bad config value: `ui.operator must be on or off, got "<value>"`

Config screen row: `operator  on` or `operator  off`

Help, directly under each page's intro on every help page (key column 15 wide, as other rows):

```
Operator
  :              type to the operator (every key is text; ctrl+c still stops)
  z              zoom the operator pane / restore it
  esc            leave the input; restore a zoomed pane
```

Key map descriptions: `type to the operator` and `zoom or restore the operator pane`.

### Design files
- `.ard/1393/design/dock.md`
## Docs

This slice ships the dock only. Do not describe an agent, replies, sending, events, cost, caps, an `operator.*` block or the persona files. Follow the wording in `## Design` and `## UX`; where the built code differs, document the code.

### Docs to change

- `docs/site/command-center.md`:
  - New "The operator pane" section, after "Acting on an issue". It must say:
    - The pane is a placeholder: an empty conversation area and an input line. Nothing is sent yet and `enter` does nothing.
    - Size: about 30% of the height and at least 8 rows from 20 rows up; one status line from 9 to 19 rows; none at 8 rows or fewer or under 20 columns. The `?` help hides it.
    - `:` (`operator_focus`) focuses the input. Every key is then text, including `q`, `?` and `z`; only `esc` (leave, keeping the text) and `ctrl+c` (quit) act. On the one-line pane, `:` also zooms.
    - `z` (`operator_zoom`) zooms and restores; `esc` also restores. While zoomed and unfocused, only `z`, `esc`, `:`, `?`, quit, redraw and `ctrl+c` act.
    - `z` and `:` are ordinary text in the issue search box and the filter bars, and do nothing on the help overlay, the starter dialog or a y/N prompt.
    - Without `.ard/agents/main/`, the pane shows the `ard init` hint and still focuses and zooms. Do not say that `ard init` creates that directory.
    - `ui.operator: off` removes the pane, its footer hints and help entries; `z` and `:` only show a message saying it is off. Link to the configuration row.
  - "The config screen and help": add the `operator` on/off row, the Operator help section, and that `q` and `?` are text while the input is focused.
- `docs/site/keys.md`:
  - "All actions": add `global` rows `operator_zoom` (`z`, "zoom or restore the operator pane") and `operator_focus` (`:`, "type to the operator"). Descriptions and keys must match the registry exactly (`internal/docscheck`).
  - "Keys that cannot be remapped", with the unmapped-keys text: in the focused operator input every key is text, and only `esc` and `ctrl+c` leave.
  - "Errors": one sentence that an existing map binding `z` or `:` to another action is now a conflict, and one of the two must be rebound.
- `docs/site/configuration.md`: a `ui.operator` row, key in backticks in the first column, default `on`. Values `on` or `off`, anything else is a config error; `off` hides the operator pane; read when `ard serve` starts, so a change needs a restart. Link to the command center section.
- `docs/proposal.md`:
  - Configuration YAML: `ui.operator` (`on` | `off`, default `on`), written like the neighbouring `display` entry.
  - "Key map actions": add `operator_zoom` and `operator_focus` to the `global` list.
  - "Guardrails", beside the "Command center, view N" bullets: a new "Command center, operator pane" bullet covering the dock sizes, focus, zoom, the missing-persona hint and `ui.operator`, and saying it is a placeholder with no agent yet.

### Docs not changed

- `README.md`, `docs/layout.md`: no new package, role directory or agent in this slice.
- `docs/site/security.md`, `operations.md`, `troubleshooting.md`, `roles/`, `kubernetes.md`: they concern the operator agent, which later slices add.
- `docs/site/getting-started.md`: `ard init` writes nothing new here (#1395).
- `docs/site/command-center/issue-and-job-pages.md`: page content is unchanged; the pane is described once in `command-center.md`.
- `CLAUDE.md`, `.ard/PRODUCT.md`: no invariant or product fact changes.
