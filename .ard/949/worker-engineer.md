---
role: engineer
status: done
attempt: 1
---
Updates the four role pages under docs/site/roles/ so they match the code: stage-prefixed role-file names, the full status list including `needs-network`, reviewer verdicts, findings and the aid, worker network and fetched records, and the repo context docs.

## Changes
- `index.md`: role file is `.ard/<issue#>/<stage>-<role>.md` with examples; four statuses; keys that belong to one kind of role; context docs listed as prompt inputs.
- `triage.md`: corrected Outputs path; new "Repo context docs" section (precedence, absent files, which starter role reads which); the engineer's network round.
- `workers.md`: status values; new "Network" section (needs-network list, what `network: false` does and does not enforce); `fetched:` format with example and the "Fetched inputs" PR section.
- `reviewers.md`: corrected Outputs path; verdict and findings format with the approve-to-changes downgrade; "The aid", including the gitleaks blocking rule; reviewers' context docs.

## Testing
Docs only. Checked each claim against `internal/closeout/rolefile.go`, `internal/worker/pr.go`, `internal/worker/run.go`, `internal/config`, the starter prompts and `docs/proposal.md`. grep finds no `<role>.md` role-file name left in the four pages. `mkdocs` is not installed here, so I checked the relative links and anchors by hand. I did not run `make lint test`, since no code changed.

## Open issues
- The audit was right on the file name, statuses, verdict values, fetched format and PR section. The pages did say `<role>.md` for all three stages.
- `docs/site/configuration.md` says `network` defaults to `false` and is advisory only. The code defaults to `true`, and `false` is enforced for the worker test step under Docker. I followed the code in `workers.md` and left configuration.md alone, because another docs issue covers it. It needs a fix there.
- No issue numbers are cited in the pages.
