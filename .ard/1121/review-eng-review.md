---
role: eng-review
status: done
attempt: 1
verdict: approve
---
The serial queue (head-only updates, in-order merges, queue_depth, head_timeout, queue positions in the UI) matches plan.md and the issue. The planned tests exist and pass. Approved.

## Checks
- Lint: `make lint` runs `go vet ./...`. It reports only `internal/roles/testdata/docs/skips/src/_x.go:3:8: expected ')'`, a testdata file the change did not touch. Nothing on the changed files.
- Tests with coverage: `go test -cover` on merger (85.8%), config (90.8%), snapshot (92.5%) and ui (94.2%) all pass. The new head_timeout tests (`TestHeadTimeoutMovesBack`, `TestHeadTimeoutResetsOnNewSHA`, `TestHeadTimeoutGreenBeforeLimit`, `TestLoadHeadTimeout`) and the queue tests are present. I did not produce a per-line coverage profile.
