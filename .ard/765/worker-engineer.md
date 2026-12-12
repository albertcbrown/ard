---
role: engineer
status: done
attempt: 1
---
Adds host CPU, RAM and disk-free meters (new `internal/hoststat` package, gopsutil v4) to the command-center header with yellow/red thresholds, `!`/`?` markers, sparklines at 160+ columns, a `disk-low` needs item, k8s hiding, a config-screen Host section and docs.

## Changes
- go.mod/go.sum: gopsutil v4 and its dependencies.
- internal/hoststat: probe, classifiers with hysteresis and hold, non-blocking sampler.
- internal/snapshot, internal/servecmd: optional host source, `disk-low`, k8s hiding, sampler wiring.
- internal/ui: Design B header builder, drill-in pages, config Host section, help, goldens and tests.
- docs/proposal.md, docs/layout.md.

## Conflicts
- internal/servecmd/snapshot.go: kept both sides: main's `cachingReader.BlockedBy` (with the `fmt` import) and the branch's host sampler helpers (with the `hoststat` and `slog` imports).
- internal/ui/testdata/120x40-help.golden, 200x60-help.golden: took main's side, then regenerated all UI goldens with `go test ./internal/ui -update`, so the help text matches the merged code.

## Testing
After resolving, `go build ./...` and `go test ./...` pass, including internal/ui and internal/servecmd. `make lint` was not run.

## Open issues
- `make lint` was not run in this round.
