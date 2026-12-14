---
role: engineer
status: done
attempt: 1
---
Updates the getting-started page for what `ard init` writes, when the command center opens, and how a new issue shows up. Claims were checked against the code, not the audit.

## Changes
- docs/site/getting-started.md step 2: `.gitignore` line for `.ard/config.local.yaml` and the three context docs (each only when missing), plus `ard init --dry-run`.
- Step 6: the command center opens when stdin and stdout are a terminal; `--ui` forces it.
- Step 7: the issue shows in the Intake column of view 2 while triage runs; `ard:waiting` is set after planning and approval when blockers are open. Links to the labels page and its Blocked by section.

## Testing
mkdocs is not installed, so `mkdocs build --strict` was not run. Checked the new relative links and anchors by hand (`labels.md#blocked-by`, `command-center.md#2-agents`). Docs only.

## Open issues
- The audit was imprecise: context docs and the `.gitignore` line are written only when absent; the command center opens only in a terminal (or with `--ui`); `ard:waiting` is set after planning, not on filing.
- No Configuration link was added because that page does not describe the context docs. No `mkdocs.yml` change was needed.
