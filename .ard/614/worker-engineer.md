---
role: engineer
status: done
attempt: 1
---
Adds unit tests that call AppAuth.DiscoverInstallation, DefaultAPIBaseURL and IsTransientToken by name, so the scanner's three findings are covered. No production code changes.

## Changes
- internal/github/auth_test.go: TestAppAuthDiscoverInstallation (success, trailing-slash base URL, unknown repo, empty repo), TestDefaultAPIBaseURL, and table-driven TestIsTransientToken (nil, wrapped EOF, net error, ghinstallation/go-github/StatusCode errors with 5xx, 4xx and nil Response, plain error).

## Testing
Ran `go test ./internal/github/` and gofmt; both pass. Did not run `make lint test`.

## Open issues
None.
