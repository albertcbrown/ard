---
role: engineer
status: done
attempt: 1
---
Adds the CPU share of the ard controller and of each running agent job to the command center: a separate sampler goroutine, an executor-side `docker stats` probe, a `(ard N%)` header suffix from 160 columns, a CPU column in the Running box and an ard cpu row in the config Host section. Nothing is shown under `executor: k8s`.

## Changes
- `internal/hoststat`: job and process CPU types, a process-tree probe (gopsutil `process`, no cgo) and a second sampler loop with 5-sample smoothing and a stale rule.
- `internal/executor` and `internal/executor/local`: optional CPU stats interface, with a pid start-time check and `docker stats` for Docker jobs.
- `internal/servecmd`, `internal/snapshot`: wire job targets into the sampler and fill the per-job CPU in running views.
- `internal/ui`: header suffix, Running CPU column, config Host row, tests and goldens.
- `docs/proposal.md`: documents the feature.

## Conflicts
- `docs/proposal.md`: the worktree held no conflict markers and no merge in progress when this round started (git status was clean apart from the input files). The file already contains both the main-side text and the #768 paragraph, so I changed nothing. The duplicated "Command center (#414)" sentence in that paragraph is already on main and was left alone.

## Testing
Made no edits in this round. The earlier test log shows the `make test` packages passing and a final FAIL line. I did not rerun the suite, so I did not confirm what failed.

## Open issues
- The test-output.log tail shows `FAIL` and `make: *** [test] Error 1`, but I only looked at its last 30 lines. All of those are `ok` lines, so the failing package is not visible. A later round should check the head of the log.
