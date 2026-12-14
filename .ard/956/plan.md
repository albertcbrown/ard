# Plan for #956

## Implementation

### Steps
1. `docs/site/index.md`, label table: add rows after `ard:needs-human`, matching `docs/site/labels.md` (verified: lines 15 and 23 there; `ard:waiting` is set by the controller, `ard:p0`–`ard:p3` are human-only, no label counts as `p2`, several count as the highest):
   - `ard:waiting`: planned and approved but blocked by an open issue; ard removes it when every blocker closes, and the issue then needs a fresh `ard:approved`. Link `labels.md#blocked-by`.
   - `ard:p0`…`ard:p3`: priority, `p0` highest, set by humans only. Link `labels.md`.
   Also link `labels.md` as the full label reference (the table currently points only at the proposal).
2. `docs/site/index.md`: add one sentence or line linking `command-center.md` (e.g. in the loop section and the closing "Next:" line): "In a terminal `ard serve` draws the [command center](command-center.md)". Both pages already exist and are in `mkdocs.yml` nav, so no nav change. Do not duplicate the content of #953/#954 pages.
3. `README.md`, "How it works": replace "runs six loops" with wording that has no hard-coded count (the lead asks for this because #972 may change serve.go), e.g. "runs a set of loops". Extend the loop table with: Stale (closes untouched scanner issues, `stale.inactive_for`, default 30 days), PR watch (every 5 min, `intervals.prwatch`), Approvals (every 1 min, `intervals.approvals`), Digest (daily status-issue comment), plus Janitor, Budget/limits notices, and Mirror (issue mirror for the command center, 30 s) in one row or two, kept short. Intervals verified in `internal/config/defaults.go` (lines 28-35). Add a line linking `docs/site/operations.md` for the full list of loop names and `docs/site/command-center.md`. Keep the README short.
4. Audit corrections to fix while editing (code wins):
   - The audit calls the loop "issues". The code (`knownLoops` in `internal/servecmd/serve.go:116`, `mirrorName` in `internal/servecmd/mirror.go:13`) names it `mirror`; `intervals.issues` is deprecated and ignored (`docs/site/configuration.md:85`). Use `mirror` in the README.
   - `docs/site/operations.md:5` lists `issues` in the `--loops` names; the valid name is `mirror`. Fix that one word and its description ("feeds the command center's issue list") since a wrong name exits with code 2. Also `reaper` and `costs`: `costs` is always on and is not a `--loops` name.
   - The audit's "about 15" matches `knownLoops` (15 names). Say so in the PR.
   - Verify `limits` equals `notify.Name` in `internal/limits/notify` before keeping it in text.
5. In the PR body, list each audit item as confirmed or corrected (above).

### Network inputs
None.

### Test plan
- `make test` (includes `internal/docscheck`, which may check docs against code) and `make lint`.
- If `mkdocs` is installed, `mkdocs build --strict` using `docs/site/requirements.txt`; otherwise check by hand that every link target exists (`labels.md`, `command-center.md`, `operations.md`).
- Check: the label rows match `labels.md`; every loop name in the README appears in `knownLoops`; no hard-coded loop count remains.

### Risk
Low. Docs only; no protected paths (`.ard/`, `.github/`) touched. Possible merge conflicts with #953 and #954 (both edit `docs/site/labels.md` and `mkdocs.yml`); this change touches neither.

### Size
S. Files: `docs/site/index.md`, `README.md`, `docs/site/operations.md` (one-word fix).
