# Operator pane mock-ups

Widths are shortened here. Real rows are exactly the terminal width. No side borders, so terminal text selection copies cleanly.

## Docked (24 rows: screen 16, pane 8)

```
Ard  o/r  [1 Dashboard]                                     cpu 12%  mem 41%
ok  14:05  today $12.30/$50  op $0.42
  ... current screen, 16 rows in total ...
1-6 views  tab next  ? help  c config  j/k select ...      : operator  z zoom
-- operator · idle · today $0.42/$10.00 · last $0.03 ----- : type  z zoom --
14:02  #1342  worker:engineer failed · needs-human added        (dim)
14:03  operator  #1342: worktree add timed out (job 01MB…, log line 88).
                 Press t on #1342 to retry.
14:05  you       status
14:05  operator  running 1a2b3c4, 2 behind origin/main
                 …
> : to type
```

## Focused

```
-- operator · thinking 12s · today $0.42/$10.00 --------- enter send  esc back --
…history…
> what did we decide about #1342?█
```

## Status reply (at most about 10 lines)

```
binary 1a2b3c4, 2 behind origin/main
merged since you last asked: #1370, #1344
open PRs: #1391 (#1378, review)
running: #1388 worker (12m)
failed: #1342   needs-human: #1350   held: none
waiting: #1389 on #1388
pending: #1392
warnings: 3× mirror: rate limited
for you: 1) press t on #1342  2) press a on #1345 (M, low risk)
```

## Collapsed (under 20 rows, one line)

```
operator · idle · op $0.42 · 3 new                          : open  z zoom
```

## First run (one line, any height)

```
operator: run `ard init` (or `U`) to add the operator persona
```
