# Plan for #953

## Implementation

### Steps
1. Edit `docs/site/getting-started.md`, step 2 (`## 2. Initialise the repository`). Verified in `internal/initcmd/local.go` (`Run`, `gitignoreFile`, `writeLocal`), `internal/initcmd/plan.go` (`ContextPaths`) and `internal/cli/root.go:38` (`--dry-run` is a global persistent flag; local mode prints the plan and `dry-run: nothing was written`; with `--pr` it prints `dry-run: would open a PR`). Add:
   - `ard init` also adds `.ard/config.local.yaml` to `.gitignore` (so a personal key map is never checked in), but only when the line is not already there.
   - It also adds the three context docs `.ard/PRODUCT.md`, `.ard/VISION.md` and `.ard/TECH_STACK.md`, only when missing, and never updates one afterwards (`ContextPaths` comment). Fix the audit's wording: "writes" is true only for absent files.
   - `ard init --dry-run` shows what would be written and writes nothing. Add a short code block.
   - Link [Configuration](configuration.md) for the three docs only if it already describes them (grep first; otherwise no link).
2. Step 6 (`## 6. Dry run, then go live`): the page already says `ard serve` draws [the command center](command-center.md) in a terminal and `--no-ui` gives plain logs. Audit is partly stale; keep the link. Make small wording changes only: it opens when stdin and stdout are a terminal, and `--ui` forces it (`internal/cli/cmd_serve.go:73`). Do not say it always opens.
3. Step 7 (`## 7. File and label a first issue`). Verified in `internal/ui/stages.go` (`stageOf`, `stageNames`) and `docs/site/labels.md`: view 2 "Agents" (see `command-center.md#2-agents`) has an **Intake** column holding triage and scanner cards, so an admitted issue shows there while triage is queued or running; it moves on after planning. The audit's "appears in Intake" holds only for that period. `ard:waiting` is added by the controller to a planned (and approved) issue with open **Blocked by** blockers (`labels.md` line 15 and the Blocked by section), not at intake; say so. Link [Labels and issue states](labels.md) and `labels.md#blocked-by`. The labels page already exists.
4. No `mkdocs.yml` change: `command-center.md` and `labels.md` are already in `nav:`. Keep wording on waiting issues consistent with `labels.md` (issues 954 and 956 touch related pages).
5. Run `mkdocs build --strict` if mkdocs is installed (`docs/site/requirements.txt`); otherwise check relative links by hand.
6. In the PR description, list where the audit was wrong or imprecise: context docs are written only when missing; the `.gitignore` line only when absent; the command center only opens in a terminal; waiting is set after planning, not on filing.

### Network inputs
None.

### Test plan
- Link check: every new relative link (`command-center.md`, `labels.md`, `labels.md#blocked-by`, `configuration.md` if used) resolves; file `docs/site/getting-started.md`.
- `mkdocs build --strict` (if available) passes with no warnings.
- Read-through: each new sentence matches the code locations in Steps 1 to 3.
- Repository command `make test` is unaffected (docs only); no code tests are added.

### Risk
Low. Docs only; no protected paths (`.github/`, CODEOWNERS, CLAUDE.md) touched. Main risk is stating an unverified claim, handled by the verification above.

### Size
S. Files touched: `docs/site/getting-started.md`.
