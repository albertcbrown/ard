---
role: engineer
status: done
attempt: 1
---
Refreshed the plan against main: it adds an `ard config keys` subcommand that prints the effective key map in config syntax with a default, repo or local source on each entry, documents the actions and the local config file in both docs, and adds a go/parser test that rejects key string literals in `internal/ui` handlers. The symbols the plan names still exist, so the steps are unchanged. Size M to L, risk low.

## Open issues
- Open issue 948 also edits docs/site/configuration.md, so whichever lands later may need a small merge.
- The source is printed as a trailing YAML comment so the output stays pasteable; a maintainer can ask for another format.
