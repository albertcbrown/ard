---
role: engineer
status: done
attempt: 1
---
Discards the unused parse error in the fetch-retry branch of the job round, removing the ineffectual assignment to `perr` that ineffassign reported. Behaviour is unchanged.

## Changes
- internal/worker/run.go: `rf, perr, ok = jb.peekRole(s.h)` became `rf, _, ok = jb.peekRole(s.h)`.

## Testing
Ran `go build`, `go vet` and `go test ./internal/worker/`; all pass. I did not run `make lint`. No new tests, since this edit does not change behaviour.

## Open issues
None.
