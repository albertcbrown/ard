# Plan for #957

## Implementation

### Steps
1. `git mv docs/site/operations/gate-2-runbook.md docs/runbooks/gate-2-runbook.md` (new path; the only file in `docs/site/operations/`, so that directory disappears). Reason: it is an owner-specific record, and `docs/runbooks/` already holds operator runbooks (`docs/layout.md` line 83).
2. Edit the top of `docs/runbooks/gate-2-runbook.md`: add a short "Historical" note under the title saying it is the record of the first Gate 2 run, owner-specific, and that its `--loops` list predates later loops. Verify the loop names against `ard serve --loops` in `internal/servecmd` before writing anything about them. Either correct the `--loops` example in the "After the merger landed" callout to the current names, or leave it and label it as historical. Follow the code and say so in the PR where the audit differs. Fix the relative link to the proposal if needed (it is already an absolute GitHub URL, so none is needed).
3. Secrets check on the moved file: it contains the App ID, installation ID, the key file path and 1Password item names, plus an `op read` reference. There is no key, token or PEM text (grep for `BEGIN`, `ghp_`, `sk-` found nothing). Record in the PR that these are identifiers, not secrets.
4. `mkdocs.yml` (line 33): delete `- Gate 2 runbook: operations/gate-2-runbook.md`. The Operations section then lists only `operations.md`. Keep that item's list form so the other open docs issues' nav edits stay mergeable.
5. `docs/site/operations.md` lines 94-96 ("## Runbooks"): the target is outside the site, so a relative link would break under mkdocs strict mode. Remove the "## Runbooks" section and the link (recommended, because it is owner-specific and not for operators). If the section is kept, use an absolute `https://github.com/albertcbrown/ard/blob/main/docs/runbooks/gate-2-runbook.md` URL.
6. `docs/proposal.md` line 639 (Rollout): change `site/operations/gate-2-runbook.md` to `runbooks/gate-2-runbook.md` (both link text and target).
7. Grep the repo for any other `gate-2-runbook` or `operations/gate-2` references (only the above were found outside `.ard/<N>/`). Check that `docs/layout.md` needs no change.

### Network inputs
None.

### Test plan
- Case `docscheck`: `go test ./internal/docscheck/...` and `make test`. Expected: pass, since docscheck scans `docs/site` only and the page is leaving it. Check the file is `internal/docscheck` and the callers' tests.
- Case links: `grep -rn "gate-2-runbook" . --exclude-dir=.git --exclude-dir=.ard` returns only the new path and the proposal link.
- Case nav: if mkdocs is available, `mkdocs build --strict`, expecting no missing-file or nav warnings (use `docs/site/requirements.txt`). Otherwise check by reading that every nav entry exists.
- Failure case: `docs/site/operations.md` must have no link to a path outside `docs/site`.

### Risk
Low. Docs only, plus `mkdocs.yml`, which is not under `.ard/` or `.github/`. Check `merge.protected_paths` in `.ard/config.yaml`; I did not find that docs or `mkdocs.yml` are covered. Overlap with open issues #956 (`mkdocs.yml`, `docs/site/operations.md`), #954 (`mkdocs.yml`, `operations.md`) and #953 (`mkdocs.yml`) may cause small merge conflicts. #973 also edits `docs/proposal.md`.

### Size
S. Files: `docs/runbooks/gate-2-runbook.md` (moved plus a few lines), `mkdocs.yml`, `docs/site/operations.md`, `docs/proposal.md`.
