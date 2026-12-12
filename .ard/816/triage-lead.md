---
role: lead
status: done
attempt: 1
next: [triage:engineer]
worker: engineer
---
The lint scanner found unchecked error returns in one file, internal/configcmd/config.go: stderr writes with fmt.Fprint, Fprintf and Fprintln, and a deferred os.RemoveAll on a temporary directory. The fix stays inside that file and changes no behaviour, so only the engineer needs to plan it.

## Routing
- triage:engineer: choose how to handle each unchecked call (explicitly discard best-effort stderr writes and the temp-directory cleanup, or check them) and confirm that golangci-lint errcheck passes and the tests still pass.
- worker engineer: lint-only code change in internal/configcmd.

## Open issues
- The sibling errcheck issues 817 (internal/configsrc) and 818 (internal/controller) are separate packages and do not overlap with this one. The engineer may want to use the same discard pattern across all three.
