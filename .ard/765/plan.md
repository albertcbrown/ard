# Plan for #765

## Implementation

Follows the owner's decisions in the issue comments (Design B plus sparklines at 160+ columns, gopsutil v4, new disk rule for volumes of 1 TiB and up, `!` red and `?` yellow markers, spend and limits kept, `HH:MM zone` clock, no meters under k8s). Where the issue body differs (for example `~` as the yellow marker, hiding spend, k8s showing disk only), the comments win.

### Steps

1. **Dependency** (go.mod, go.sum): `go get github.com/shirou/gopsutil/v4@v4.26.11` and `go mod tidy`. Import only `cpu`, `mem`, `disk`. Do not edit `.ard/TECH_STACK.md` (protected; a human PR records it). Check `CGO_ENABLED=0 go build ./...` for GOOS=darwin and linux.
2. **New package `internal/hoststat`** (new):
   - `types.go`: `Level` (`LevelUnknown`, `LevelOK`, `LevelWarn`, `LevelCrit`), `Reading`, `HostView` (per metric value, `Level`, CPU and mem history slices for sparklines, per-volume list with path, free, total, worst volume), and one constants table of thresholds.
   - `probe.go`: `type Probe interface { CPUTimes(ctx) (...); Mem(ctx) (used, total uint64, err error); Disk(ctx, path string) (free, total uint64, fsid uint64, err error) }` and `gopsutilProbe` (the only file importing gopsutil). Disk fsid from `unix.Statfs` (move `golang.org/x/sys` to direct).
   - `classify.go`: pure classifiers with hysteresis and 10 s minimum hold, escalation immediate. CPU 70/90 enter, exit 65/85 on a 10 s mean of 5 samples; RAM 80/90 enter, exit 77/87; disk: volumes under 1 TiB use the stricter of percent (free <15% yellow, <10% red; exit 16%/11%) and GiB (<20 / <5; exit 21/6); volumes of 1 TiB and up use GiB only.
   - `sampler.go`: `Sampler` with `Run(ctx)`, CPU and RAM every 2 s, disk every 10 s, an injectable clock, history ring (about 60 samples, no persistence), `atomic.Pointer` publish, `Latest() HostView` never blocks. Stale (over 3 intervals) or probe error gives `LevelUnknown`; log the error once with `slog`. De-duplicate `~/.ard` and the clone path by fsid; the worst volume is the headline.
3. **Snapshot** (`internal/snapshot/snapshot.go`, `config.go`, `open.go`): add `HostSource interface{ Host() HostView }` (consumer side) as optional `Sources.Host`; `Take` copies it to new `Snapshot.Host`. When `Config.ExecutorMode` is `k8s`, clear CPU and RAM (disk only; the owner said "no meters at all" under k8s, which contradicts the issue body's disk only: follow the comment, so show none, and set a `Host.Hidden` flag, keeping volumes for the config screen). Add `NeedsItem` code `disk-low` when disk is red (update the `Code` comment, `internal/snapshot/open.go:52`); never for CPU or RAM.
4. **Wire the sampler** (`internal/servecmd/snapshot.go`, `serve.go`): start the sampler next to the snapshot taker with paths `w.ardRoot()` and the bare clone path; pass as `Sources.Host`. Skip starting it under k8s.
5. **Header builder** (`internal/ui/header.go`, new; `view.go` `frameTop`, `brandRows`, `joinEnds`): Design B. Row 1: `Ard v0.1.2`, repo, `[n view]`, `host`, meters right. Row 2: coloured health word (`greenStyle`, `yellowStyle` for paused, `redStyle` for limited), `HH:MM zone`, `today $x/$cap`, `5h n% · 7d n%` (map `five_hour`/`seven_day`), view context slot right. Use UTC with a `UTC` suffix because `internal/timefmt` (#749) has not landed; leave a comment naming it for the PR that lands second. Implement the drop orders from the issue (meters shorten, `v` dropped below 100, compact `c23% m35% d182G`, green hidden below about 60, repo `Trunc` before a non-green meter, `host` kept, red meter survives at 40+, `!disk` below 40; row 2 drop order). Markers: red `!`, yellow `?`, never `~`, in all modes. Unknown shows dim `-`. Sparklines for CPU and memory history at 160+ columns only (block glyphs; ASCII fallback with `m.ascii`). Every row exactly `w` wide (`ansi.StringWidth`).
6. **Drill-in pages** (`internal/ui/detail.go:236`, `jobpage.go:186`, `scannerpage.go:276`): put the meter segment at the right of row 2 using the shared builder.
7. **Config screen and help** (`internal/ui/config.go`, `view.go` `renderHelp`): add a Host section (volumes with path, free/total, CPU, RAM, thresholds, the k8s reason, a dim Docker Desktop note on macOS docker "job memory is inside the Docker VM"); help line on meters and the `!` and `?` markers.
8. **Goldens**: `go test ./internal/ui -update`, review the diff; add `header-alerts-80x24`, `header-alerts-160x45`, `header-ascii-80x24`, `header-k8s-120x40`.
9. **Docs**: `docs/proposal.md` (frame description near line 571, thresholds, markers, k8s rule, `disk-low`, config Host section, fix the "header shows the path" claim), `docs/layout.md` (new package). If `internal/docscheck` or the architecture test lists packages, update accordingly.

### Network inputs

- Go modules `github.com/shirou/gopsutil/v4` v4.26.11 and its dependencies `github.com/ebitengine/purego`, `github.com/tklauser/go-sysconf`, `github.com/tklauser/numcpus` (versions as resolved by `go mod tidy`).
  - URL: https://proxy.golang.org/github.com/shirou/gopsutil/v4/@v/v4.26.11.zip
  - Verification: the Go checksum database https://sum.golang.org/ via `go mod download` and `go mod verify` (go.sum hashes come from it; none are written by hand).
  - Landing paths: go.mod, go.sum.
  - Provider: worker (engineer has network: true).

### Test plan

Command: `make lint test`; also `CGO_ENABLED=0 GOOS=darwin go build ./...` and `GOOS=linux`. All tests use a fake `Probe` and fake clock, except one real-probe smoke test.
- `internal/hoststat/classify_test.go`: threshold edges (CPU 69.9/70/70.1/89.9/90/90.1, RAM same at 80/90, disk 20 GiB and 5 GiB ±1 byte on 1 TiB, 15%/10% ±1 byte on 32 GiB, absolute-stricter and percent-stricter cases, the 1 TiB boundary using GiB only), hysteresis down (CPU red then 86 stays red, 84.9 yellow after hold; yellow 66 stays, 64.9 green; RAM 87/77; disk), 10 s minimum hold, immediate escalation, rolling mean (100,0,100,0,100 gives 60 green).
- `sampler_test.go`: stale or error gives unknown and one log line; a blocking `Probe` does not stall `Latest()` or `snapshot.Take`; fsid de-duplication; history length bound.
- `probe_test.go`: smoke test, total RAM > 0 and disk total > 0.
- `internal/snapshot`: `disk-low` added for red disk only; k8s hides all meters; docker and host show all.
- `internal/ui/header_test.go`: widths 200, 160, 159, 120, 119, 100, 99, 80, 79, 60, 40, 20, with `ansi.StringWidth(row) == w`, expected drop step, red survives at 40+, `host` survives; markers `!` and `?` with ascii on and off and colour stripped, green has none; sparklines only at 160+; no `~` anywhere.
- Goldens as in step 8; existing UI tests updated for the new header text.

### Risk

Medium. Touches the shared header every view uses, new third-party dependency (purego under CGO off on darwin; owner approved), concurrency (sampler goroutine with atomics), and many goldens. No protected paths are touched (`.ard/TECH_STACK.md` is left to a human). No migrations, no security-sensitive code.

### Size

L (roughly 2,000 to 2,800 changed lines including goldens and go.sum; close to the 3,000 limit). Files: go.mod, go.sum, internal/hoststat/* (new), internal/snapshot/{snapshot,config,open}.go and tests, internal/servecmd/{serve,snapshot}.go, internal/ui/{header (new),view,detail,jobpage,scannerpage,config}.go and tests, internal/ui/testdata/*.golden, docs/proposal.md, docs/layout.md.
