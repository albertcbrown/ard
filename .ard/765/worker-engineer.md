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

## Testing
`go test ./internal/hoststat ./internal/ui` pass. This round regenerated the stale dashboard-idle-200x60 and dashboard-busy-200x60 goldens with `-update` and checked the new header rows. Added RAM and disk exit-threshold tests with tracker runs.

## Review findings
- internal/ui/testdata/dashboard-*-200x60.golden: fixed: regenerated; `go test ./internal/ui` passes.
- internal/hoststat/classify_test.go:415: fixed: added TestMemExitThresholds and TestDiskExitThresholds.
- internal/ui/header.go:147: fixed: doc comment states the empty-string return.

## Open issues
- `make lint` was not rerun; the earlier reviewer saw a parse error in an unrelated testdata file.
