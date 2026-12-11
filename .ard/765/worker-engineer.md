---
role: engineer
status: done
attempt: 1
---
Adds host CPU, memory and disk-free meters with yellow/red thresholds to the `ard serve` command-center header, following the owner's choice of Design B with sparklines from 160 columns. A new `internal/hoststat` package samples the machine (gopsutil v4, no cgo) behind a `Probe` interface.

## Changes
- go.mod, go.sum: gopsutil v4.26.11 (cpu, mem, disk only) and its dependencies; `golang.org/x/sys` now direct. `.ard/TECH_STACK.md` is untouched, as the plan says.
- `internal/hoststat/` (new): threshold constants, hysteresis classifiers (10 s hold, immediate escalation), `Sampler` (CPU/RAM every 2 s, disk every 10 s, 60-sample history, atomic publish so `Latest()` never blocks, stale or error gives unknown with one log line, disk volumes de-duplicated by fsid).
- `internal/snapshot`: `Sources.Host`, `Snapshot.Host`, `disk-low` NeedsYou item for red disk only; under k8s the host view is marked `Hidden`.
- `internal/servecmd`: starts the sampler for `~/.ard` and the bare clone (not under k8s) and passes it to the taker.
- `internal/ui/header.go` (new): Design B rows 1 and 2, width-dependent meter forms, `!` red and `?` yellow markers, dim `-` for unknown, sparklines at 160+ (ASCII ramp fallback), row 2 drop order, meters on the right of row 2 of the detail, job and scanner pages. `view.go` `frameTop` uses it.
- `internal/ui/config.go`, `view.go`: Host section on the config screen and a help entry.
- Goldens regenerated; new goldens `header-alerts-80x24`, `header-alerts-160x45`, `header-ascii-80x24`, `header-k8s-120x40`.
- docs/proposal.md (frame, thresholds, markers, k8s rule, `disk-low`; the "header shows the path" claim removed), docs/layout.md.

## Testing
Ran `go test -race` for hoststat, snapshot, ui, servecmd and docscheck: all pass. `go vet ./...` is clean, and `CGO_ENABLED=0` builds pass for darwin and linux. golangci-lint reports nothing in the new or changed code (it reports older issues elsewhere). Added tests: threshold edges, hysteresis and hold, rolling mean, stale/error, fsid de-dup, history bound, blocking probe, a real-probe smoke test, `disk-low` and k8s in snapshot, and header width, drop-step, marker, sparkline, unknown and golden tests. I did not run the whole `make lint test`, which was too slow here.

## Open issues
- The clock is UTC (`HH:MM UTC`) because `internal/timefmt` (#749) has not landed. `clockText` in header.go is the one place to switch.
- The per-view context slot (#746) is not implemented, so row 2's right side is empty on views 1 to 5.
- The old frame's `Ard` brand at the top right and its 80-column cutoff are replaced by Design B, so `TestFrameBrandAndView` was rewritten.
- Only the `five_hour` and `seven_day` limit windows show in the header; other windows are in the Budget box.
- The `.ard/TECH_STACK.md` entry for gopsutil still needs the human PR.
