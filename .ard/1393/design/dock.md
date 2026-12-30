# Operator dock mock-ups (slice 1: placeholder, no agent)

Widths are shortened. Real rows are exactly the terminal width. No side borders.
With `m.ascii`, the rule is `-` and the cursor is `_`.

## Docked, unfocused (24 rows: screen 16, pane 8)

```
  ... current screen, rows 1-15 ...
1-6 views  tab next  ? help  c config  …  q quit        : operator  z zoom
── operator ──────────────────────────────────────────── : type  z zoom ──




          (6 empty conversation rows)

> : to type
```

## Focused, empty input

```
  ... current screen ...
typing to the operator  esc back  ctrl+c stop
── operator ────────────────────────────────────────────────── esc back ──
          (conversation rows)
> █ask the operator (esc to leave)
```

The placeholder after the cursor is dim.

## Focused, with text

```
> what failed overnight?█
```

## Zoomed, unfocused

```
── operator ─────────────────────────────────────────── : type  z restore ──
          (conversation rows fill the screen)
> : to type
esc restore  ? help  q quit
```

## Collapsed (9 to 19 rows: one line under the screen)

```
operator                                              : open  z zoom
```

## Persona missing

Docked or zoomed, first conversation row (wraps when narrow):

```
operator: run `ard init` to add the operator persona
```

Collapsed:

```
operator: run `ard init` to add the operator persona        : open  z zoom
```
