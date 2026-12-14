---
role: eng-review
status: done
attempt: 1
verdict: approve
---
The change only adds `lts` to the starter list and a new section in `docs/site/roles/scanners.md`. The claims I spot-checked match the scanner's source, so I approve.

## Checks
- Lint: skipped; the change is one Markdown file and I ran no docs lint.
- Diff coverage: skipped; the change adds no code.
- I checked the new text against `internal/roles/scanners/lts/scan`, `eol.jq`, `outdated.jq` and `products.json`. They agree on:
  - the fingerprints and the severity windows (90 and 180 days, capped at medium for minimum-version references);
  - the list of registries contacted;
  - the skipping of yarn berry and bun;
  - exit code 2 for a missing tool;
  - the fact that no project code runs.
- I did not check every ecosystem's severity rule or the Dockerfile filename patterns line by line.
