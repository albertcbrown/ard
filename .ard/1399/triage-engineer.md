---
role: engineer
status: done
attempt: 1
size: M
risk: low
---
Bumps the Go toolchain to the fixed 1.27.5 patch release: a toolchain line in go.mod and the pinned golang image tag and digest in all the Dockerfiles. Size M because of the number of files, risk low because it is a patch release.

## Open issues
- The new image digest has to be looked up on the network by the worker. The plan does not guess it.
- Issues 1397, 1398, 1400, 1401 and 1402 are probably fixed by the same bump and could be closed once it merges.
