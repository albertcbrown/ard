---
role: engineer
status: done
attempt: 1
---
Adds the CPU share of the ard controller and of each running agent job (host process trees via gopsutil, Docker jobs via executor-side `docker stats`), shown in the header at 160+ columns, the Host section and a Running column. k8s shows none. This round resolves the merge of main into the branch.

## Changes
- internal/hoststat, internal/executor, internal/servecmd, internal/snapshot, internal/ui, docs/proposal.md, goldens: unchanged from earlier rounds.
- internal/snapshot/host_test.go: merge conflict resolved (see below).

## Testing
`go build ./...` and `go test ./internal/...` pass after the merge. Lint was not rerun.

## Conflicts
- internal/snapshot/host_test.go: both sides appended tests at the same spot; kept both (`TestHostCPUClearedUnderK8s` from this branch, `fakeDiskSrc`, `TestDiskPausedNeedsItem`, `TestPoolViewDiskReason` from main) and removed the markers.

## Open issues
None.
