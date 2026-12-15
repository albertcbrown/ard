---
role: engineer
status: done
attempt: 1
---
Converts the token-response switch in the role-image digest lookup to a tagged switch on the status code, clearing the staticcheck QF1002 finding. Behaviour is unchanged.

## Changes
- internal/executor/kube/roleimage.go: `switch resp.StatusCode` with `case 200` and `case 401, 403, 404`; bodies and default untouched.

## Testing
Ran `go test ./internal/executor/kube/`: passes. gofmt reports nothing. I did not run `make lint` or add a new test, because the change only restructures the switch.

## Open issues
None.
