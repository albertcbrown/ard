---
role: architecture
status: done
attempt: 1
---
# internal/pool/pool.go: pool imports internal/timefmt though it is documented as stdlib only (layering)

Issue #1243, filed by the `architecture` scanner from `1b299ca2bb44bac82b28923b5319aaf520ea82d6`.

## Findings

<!-- ard:findings -->
- [ ] internal/pool/pool.go: pool imports internal/timefmt though it is documented as stdlib only (layering) <!-- ard:fp=layering:internal/pool/pool.go:timefmt sev=low -->
<!-- /ard:findings -->

## Details

<details><summary>internal/pool/pool.go: pool imports internal/timefmt though it is documented as stdlib only (layering)</summary>

## Decision
> internal/pool/ slot arbiter for max_pods (stdlib only, no I/O) (docs/layout.md)

## Evidence
internal/pool/pool.go:6 imports github.com/albertcbrown/ard/internal/timefmt; pool.go:231 calls timefmt.Current().Clock(until).

## Suggested direction
Pass the formatted time (or a formatter func) into pool from the caller, or update docs/layout.md if the dependency is intended.

Files: `internal/pool/pool.go`, `docs/layout.md`

</details>

