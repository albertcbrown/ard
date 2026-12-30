---
role: engineer
status: done
attempt: 1
size: S
risk: low
blocked_by: [{issue: 1397, kind: overlap, why: "same go.mod go directive line for the stdlib toolchain bump"}]
---
Raises the go directive in go.mod from 1.27 to 1.27.5, the release that fixes the net/http/httputil advisory, and re-runs lint, tests and govulncheck. Size S, risk low.

## Open issues
- Issues 1397, 1399, 1400, 1401 and 1402 are also stdlib advisories against go.mod. One bump to the highest fixed patch release may close all of them, so a maintainer may want to merge them or land one PR first.
- CI reads the Go version from go.mod, so no workflow change is needed.
