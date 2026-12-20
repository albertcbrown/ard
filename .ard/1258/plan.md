# Plan for #1258

## Implementation

### Steps
1. `internal/servecmd/serve.go` (`knownLoops`, ~line 116): add `"costs"` after `"reaper"` and `"disk"` after `"budget"`, matching registration order in `registerLoops` (reaper, costs, budget, disk, limits); in `ServeLoopNames` and `knownLoops` the last is `limits`/`notify.Name`, so `disk` goes between `budget` and `limits`. Update its comment: `costs` and `disk` are always on when `--loops` is given. Reason: both names are missing, so they cannot be named.
2. `internal/servecmd/serve.go` `selectLoops`: add an unexported `alwaysOn = map[string]bool{"costs": true, "disk": true}` (new). In the final loop keep a loop when `keep[l.Name()] || alwaysOn[l.Name()]`. An empty `want` still returns every loop, and an unknown name is still exit 2. Update the doc comment. Reason: neither loop claims work, so a filter must not drop them.
3. `internal/cli/cmd_serve.go` (`ServeLoopNames`, line 16): insert `"costs"` and `"disk"` in the same positions as in step 1. Extend the `--loops` help string (line ~70) to say `costs` and `disk` always run (the pool's claim gate does too). The existing help test reads this list, so it stays green.
4. `internal/servecmd/loops_test.go`: update the `want` list in `TestKnownLoopsMatchLoopNames`, and the prefix string in `TestSelectLoopsUnknownName` if it breaks. Add cases to `TestSelectLoops` (see Test plan).
5. `docs/site/operations.md`:
   - "Running and stopping" (line 5): add `costs` and `disk` to the name list. Describe each loop in one clause: `costs` writes each issue's cost table, `disk` posts the low-disk notices. State that both always run when `--loops` is given, like the claim gate, and can be named without effect. Drop the "help lists fewer names" parenthetical if it is no longer true. Also meet the issue's done-when: the section must list every loop with one line on what it does (today only `stale`, `reviewfix` and `prwatch` are described; add `costs`, `disk` and any other loop missing). Another open issue (#1260) edits the same section, so rebase on it if it lands first.
   - Line 24 ("keep running while paused"): list the loops that keep running while paused, including `disk`, after checking the loops' pause handling in code (`costs/costs.go`, `servecmd/disknotice.go`).
6. `docs/proposal.md`: the loop list in the paragraph that says `--loops` takes a comma-separated list (scanners ... budget). Replace it with the full list (scanners, stale, triage, workers, reviewers, reviewfix, merger, prwatch, janitor, reaper, costs, budget, disk, limits, digest, approvals, mirror) and add the always-on note for `costs` and `disk`. Find it with `grep -n "comma-separated list of loop names" docs/proposal.md`.

### Network inputs
None.

### Test plan
Command: `make lint test` (or `go test ./internal/servecmd ./internal/cli`).
- `TestSelectLoops` (`internal/servecmd/loops_test.go`), new cases over `loopsNamed(knownLoops...)`:
  - `--loops scanners` returns `scanners, costs, disk`, in registration order.
  - `--loops costs,disk` is accepted and returns `costs, disk`.
  - `--loops reaper,costs` returns `reaper, costs, disk`, so `disk` is kept even when unnamed.
- A filter that names no registered loop (existing "triage not registered" case): update the expectation if `costs` and `disk` are registered in the fixture.
- `TestSelectLoopsUnknownName`: still exit 2, and the message lists `costs` and `disk`.
- `TestKnownLoopsMatchLoopNames` and `TestServeLoopNamesMatchKnownLoops`: the lists are equal.
- `TestServeHelpListsLoops` (the existing help test in `internal/cli`): help names `costs` and `disk`.
- Edge: an empty `--loops` still keeps every loop.

### Risk
Low. A small change to the loop filter. It touches no protected path (the issue names no `.ard/` or `.github/` files). `serve.go` is shared with open issues #1253, #1171 and #1254, so expect small textual conflicts. `docs/site/operations.md` overlaps with #1260.

### Size
S (about 40 changed lines, plus docs). Files: internal/servecmd/serve.go, internal/servecmd/loops_test.go, internal/cli/cmd_serve.go, docs/site/operations.md, docs/proposal.md.
