---
role: engineer
status: done
attempt: 1
---
Upgrades golang.org/x/tools to v0.54.0 in go.mod and go.sum with `go get` and `go mod tidy`. The only consumer is the architecture test, which gets a fix only if the new version breaks it. The plan is size S, risk low.

## Open issues
- The other open dependency upgrade issues also edit go.mod and go.sum, so merge them one at a time. This branch may need a rebase.
