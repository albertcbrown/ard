---
role: engineer
status: done
attempt: 1
---
Replaces the nolint directive on the first harness tick in the merger not-merged table test with an explicit blank discard, so the lint finding goes away. The first tick may legitimately error in the wantErr cases, so asserting nil would be wrong.

## Changes
- internal/merger/loop_test.go (line 156): `_, _ = h.tick()` with a comment, replacing `h.tick() //nolint:errcheck`. The branch already held this edit from an earlier run; no further code change was needed.

## Testing
Ran `go test ./internal/merger/...` with TMPDIR set to a real directory; it passes. No new tests, since this is a lint-only edit.

## Open issues
- Earlier runs failed in internal/roles because the sandbox TMPDIR pointed to a missing directory. That failure is environmental and unrelated to this change.
