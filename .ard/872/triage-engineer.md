---
role: engineer
status: done
attempt: 1
---
Adds an `ard config keys` subcommand that prints the effective key map in config syntax with a default, repo or local source on each entry. It also documents the actions and the local config file in both docs, and adds a go/parser test that rejects key string literals in `internal/ui` handlers, with a reasoned allowlist for input-mode and prompt keys. Size M to L, risk low.

## Open issues
- Issues 903 and 904 also change internal/ui key handling and internal/keymap. Whichever lands later must keep the new test green and the docs must name any actions those issues add.
- The source is printed as a trailing YAML comment so the output stays pasteable. A maintainer can ask for another format.
