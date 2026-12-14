---
role: engineer
status: done
attempt: 1
---
Fixes and completes the operator configuration page: corrects the duration and token-cap statements, restores the misplaced time zone paragraph, and documents executor and agent values, reviewer `when:`, the `network` override, `tests: ""`, `ard config check --ref`, and an environment-variable table. The fix round registers the newly documented keys with the docs consistency check.

## Changes
- docs/site/configuration.md: the edits above, each checked against the code. No keys.md link was added because no such page exists and the keys table is already on this page. With `ARD_AGENT_IMAGE` set, only jobs that read untrusted input use the image.
- internal/config/keys.go: added `network`, `when.paths` and `when.triage` to the key registry that the docs check compares against.
- internal/docscheck/docscheck.go: the key check skips `ARD_*` environment variable rows, which are not config keys.

## Testing
The previous run failed in TestRealDocsConfigKeysMatch, which flagged `when.paths`, `when.triage`, `network`, `ARD_TIMEZONE` and `ARD_AGENT_IMAGE` as documented but unknown. Fixed as above. `go build ./...` and `go test ./internal/docscheck ./internal/config` pass. I did not rerun the full suite.

## Open issues
- Small code changes were needed beyond docs because the docs test is strict; the registry addition is documentation-only in effect.
