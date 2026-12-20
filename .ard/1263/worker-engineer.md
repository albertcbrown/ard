---
role: engineer
status: done
attempt: 1
---
Reorders and corrects the install page so a new user follows a path that works: build from source comes first, Homebrew is marked unavailable, and the requirements list the optional host tools.

## Changes
- docs/site/install.md: added optional `gh`, `gitleaks` and `jq` requirements with when each is needed; moved Build from source above Homebrew and added a note that `./bin/ard version` prints the version; retitled Homebrew "not available yet, #177" with a lead sentence and attestation note; linked the Guardrails reference to the proposal.

## Testing
`make docs-check` could not run (mkdocs is not installed here). Ran `go test ./internal/docscheck/...`: it passes. The new relative links (`getting-started.md`, `configuration.md#redaction`) point at existing pages.

## Open issues
- The mkdocs strict build was not run locally.
- `yq` is not listed: no host scanner script was found that needs it.
