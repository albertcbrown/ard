---
role: engineer
status: done
attempt: 1
---
Adds the CPU share of the ard controller and of each running agent job (host process trees via gopsutil, Docker jobs via executor-side `docker stats`), shown in the header at 160+ columns, the Host section and a Running column. k8s shows none.

## Changes
- internal/hoststat, internal/executor, internal/servecmd, internal/snapshot, internal/ui, goldens: unchanged from earlier rounds.
- docs/proposal.md: describes the ard and job CPU share; the k8s sentence appears once.

## Testing
No code changed this round. The reviewer ran the affected packages with `-race` and they pass.

## Review findings
- docs/proposal.md (duplicate k8s sentence): fixed. Only one "no meters are shown" sentence remains in the Observability paragraph.

## Open issues
None.
