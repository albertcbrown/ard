---
role: engineer
status: done
attempt: 1
---
Adds the `lts` scanner to the starter list in the scanners page and documents it in a new section, so operators know what it checks, how it reports and what it contacts.

## Changes
- docs/site/roles/scanners.md: `lts` in the starter list; new "The lts scanner" section covering end-of-life checks, outdated-dependency languages and manifests, finding shape, severity, fail-closed behaviour, registries contacted and that no project code runs.

## Testing
Docs only. `mkdocs` is not installed here, so `mkdocs build --strict` was not run; no links or headings were added or renamed. Every claim was checked against the header of `internal/roles/scanners/lts/scan`, `eol.jq` and the lts paragraph in `docs/proposal.md`.

## Open issues
- The code was followed where it differs from the issue: Go outdated findings are always `low` (not medium on a new major), and the issue gave no severity detail. Python without a lock/pin and PHP without a lock use the range or Packagist, and the page says so.
- The default `every` for lts is not stated: the proposal and this repo's own `.ard/config.yaml` disagree (7d vs 1d) and I did not find a built-in default.
- No change to `roles/index.md` or `getting-started.md`: neither lists starter scanners.
