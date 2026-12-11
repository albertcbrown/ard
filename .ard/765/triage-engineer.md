---
role: engineer
status: done
attempt: 1
inputs:
  - path: go.mod
    provider: worker
    url: https://proxy.golang.org/github.com/shirou/gopsutil/v4/@v/v4.26.11.zip
  - path: go.sum
    provider: worker
---
Adds a new internal/hoststat sampler behind a Probe interface, a snapshot host field, and the owner's chosen header design with CPU, memory and disk meters, thresholds with hysteresis, and `!` and `?` markers. The plan has nine steps. Size L, risk medium because the shared header, a new dependency and many goldens change.

## Open issues
- The diff may approach the worker's block limit once goldens are regenerated; a split (sampler and snapshot first, header second) is possible if it overruns.
- The zone formatter from the related time zone issue has not landed, so the clock uses UTC with a suffix until it does.
- The owner's comment says no meters under k8s, while the issue body says disk only; the plan follows the comment.
- `.ard/TECH_STACK.md` must be updated by a human to record gopsutil.
