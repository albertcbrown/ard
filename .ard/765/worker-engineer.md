---
role: engineer
status: done
attempt: 1
---
Adds host CPU, RAM and disk-free meters with yellow/red thresholds to the command center header, backed by a new hoststat sampler (see plan). This round fixes the review findings.

## Changes
- internal/hoststat: new sampler, classifier and probe; filesystem id lookup split into unix and non-unix files.
- internal/snapshot, internal/servecmd: host source wiring and `disk-low` item.
- internal/ui: header builder, drill-in pages, config Host section, regenerated goldens (including stages-200x60-busy).
- docs: proposal and layout updates.

## Testing
`go test ./internal/hoststat ./internal/ui ./internal/snapshot` pass. `CGO_ENABLED=0 GOOS=windows go build ./internal/hoststat` is clean for the package's own code.

## Review findings
- stages-200x60-busy.golden: fixed: regenerated with `-update`; only that golden changed.
- fsid_unix.go: fixed: unix build tag, new fsid_other.go stub, Statfs moved into `fsidFor`.
- sampler_test.go:56: fixed: asserts LevelCrit (the first 100 sample escalates and the frozen clock holds it).
- header.go:147: fixed: comment completed.
- classify_test.go:413: not changed: RAM/disk exit-threshold table cases left for a follow-up (non-blocking).
- servecmd import grouping: not changed: non-blocking.

## Open issues
- The windows build of the full gopsutil dependency tree was not verified (it fetches extra modules).
- Missing RAM and disk hysteresis tests.
