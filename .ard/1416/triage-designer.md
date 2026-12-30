---
role: designer
status: done
attempt: 1
---
Specifies the config check problem, the serve log event, the dashboard and config screen warnings, and the wording for `ard init`, its PR body and the starter update dialog. Each names the skipped role and the variable to set. No new keys, flags or commands, and no design files.

## Open issues
- The messages leave out the ard issue number that the request suggested, because in other repositories it would point to an unrelated issue.
- `ard config check` will exit non-zero wherever the agent image variable is not set in its own environment, even if `ard serve` has it.
- A skipped reviewer means pull requests can merge without that review. The dashboard line is short, so only the config screen says this.
