---
role: engineer
status: done
attempt: 1
---
Adds Go doc comments to the three exported HTTP client methods the docs scanner flagged, so they show up in `go doc`. The comment-only change is already on the branch from an earlier run; no further edits were needed.

## Changes
- internal/github/http.go: doc comments above HTTP.GetIssue, HTTP.GetPR and HTTP.GetMergeSettings, each starting with the method name.

## Testing
The earlier run's test result was passing. This run made no code change and did not rerun the tests. I checked that the three comments are present directly above their declarations. The change is comments only, so behaviour is unchanged.

## Open issues
None.
