---
role: engineer
status: done
attempt: 1
---
Adds a CPU share for the ard controller and each running job, sampled off the UI path by the existing hoststat sampler. It uses process trees on the host executor and `docker stats` through the executor under Docker. It shows on the Host screen, as a Running column and as a dim header note at 160+ columns. Size L, risk medium because every golden changes and a new subprocess polls.

## Open issues
- The gopsutil process package builds with CGO_ENABLED=0 for darwin (checked), so the no-CGO rule in TECH_STACK.md (Dependency rules) holds.
- The plan reports CPU as a share of the whole machine (core-seconds divided by logical CPUs) to match the cpu meter; a maintainer may prefer percent of one core, as `docker stats` prints it.
