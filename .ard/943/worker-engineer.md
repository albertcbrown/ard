---
role: engineer
status: done
attempt: 1
---
Adds an operator-facing page describing the command center (`ard serve`'s terminal UI), adds it to the site nav and links it from the pages that mention the topic. Every claim was checked against `internal/ui`, `internal/hoststat`, `internal/keymap`, the serve flags and the goldens.

## Changes
- `docs/site/command-center.md` (new): starting it (`--ui`/`--no-ui`, when it draws, `serve.log`), the header and meter alerts with the thresholds from the code, views 1 to 6, acting on issues, the pause key, the config screen and `?` help. Key tables are left to the Keyboard section of the configuration page.
- `mkdocs.yml`: nav entry after Operations.
- `docs/site/operations.md`, `getting-started.md`, `configuration.md`: one-sentence links.

## Testing
`mkdocs` is not installed here, so no site build ran; the nav entry, relative links and the three anchors used (`configuration.md#keyboard`, `#display-time-zone`, `operations.md#kill-switch`) were checked by hand. Diff is docs and `mkdocs.yml` only.

## Open issues
- Audit differences: the `--ui` help text calls the UI "read-only", but operators act from it; the page does not repeat that (the help text is a separate issue). The audit listed "CPU, memory, disk" alerts without values; the page uses the code's thresholds, and the meters are hidden under the Kubernetes executor. Views 4 and 5 are not in the proposal bullets, so they were taken from the code.
- The `p` key writes the local pause file; it does not add the `ard:pause` label. The page says so.
- Quitting the UI is described as stopping `ard serve`; this was inferred from `runUI` and not run.
- The issue and job page docs are covered only briefly, as no separate page exists.
