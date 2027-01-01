---
role: architecture
status: done
attempt: 1
---
# internal/pool/pool.go: pool imports internal/timefmt though layout.md says pool is stdlib only (dependency-direction)

Issue #1443, filed by the `architecture` scanner from `5cbcfc07271ee2931aaf6a9fc27cfcb5a616d292`.

## Findings

<!-- ard:findings -->
- [ ] internal/pool/pool.go: pool imports internal/timefmt though layout.md says pool is stdlib only (dependency-direction) <!-- ard:fp=dependency-direction:internal/pool/pool.go:timefmt sev=low -->
<!-- /ard:findings -->

## Details

<details><summary>internal/pool/pool.go: pool imports internal/timefmt though layout.md says pool is stdlib only (dependency-direction)</summary>

## Decision
> slot arbiter for max_pods (stdlib only, no I/O) (docs/layout.md)

## Evidence
internal/pool/pool.go:6 imports internal/timefmt; internal/pool/pool.go:231 calls timefmt.Current().Clock(until).

## Suggested direction
Format the time in the caller and pass a string or a formatter func into pool, or update docs/layout.md to allow the dependency.

Files: `internal/pool/pool.go`, `docs/layout.md`

</details>

