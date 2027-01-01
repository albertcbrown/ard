---
role: architect
status: done
attempt: 1
---
The operator runs as a service of the command center with one resumed claude run per message or wake, a host or Docker sandbox that can write only its notes file, and its own usage table counted in the daily cap. The section names the affected modules, takes model, timeout and budgets from the existing agents/main override with no new config keys, and says no ADR is needed.

## Open issues
- The three slices this waited on are now in the code, so the earlier block is cleared.
- Run the operator isolation integration test before merging and on each CLI version bump; it is not part of `make test`. Host mode depends on the claude CLI, not an OS sandbox, to deny reads of the App private key and gh credentials.
- This repository has no `.ard/agents/` directory, so the operator will not run here until a maintainer adds the persona and lists that path in the protected paths.
- This design differs from the parent one in two places: the notes file sits inside the read-only data directory to match the merged persona prompt, and read permission is limited to that directory.
- The change is large for one pull request, but the session should not ship without its sandbox.
