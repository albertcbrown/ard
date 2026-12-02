---
role: engineer
status: done
attempt: 1
---
Adds the missing doc comment on `StatusError.Error` in the kube API client, as the docs scanner requested. Comment only; no behaviour change.

## Changes
- internal/executor/kube/api/client.go: doc comment above `StatusError.Error`, starting with the method name.

## Testing
Ran `go test ./internal/executor/kube/api/...` and gofmt; both clean. No new tests (comment-only).

## Open issues
None.
