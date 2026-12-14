# Plan for #943

## Implementation

### Steps
1. New `docs/site/command-center.md` (new), titled "The command center", house style of `docs/site/operations.md` and `configuration.md` (short sections, tables, operator voice, no code-path talk). Sections, each claim checked against code before writing:
   - **Starting it**: `ard serve --ui` / `--no-ui` (`internal/cli/cmd_serve.go:69-71`, mutually exclusive). Default draws only when stdin and stdout are terminals and `TERM` is set and not `dumb`; `--ui` without that is an error (`internal/servecmd/tty.go` `uiWanted`). While the UI is up, logs go to `~/.ard/logs/<owner>/<repo>/serve.log` (`internal/servecmd/serve.go` ~185-208; the Recent events box shows the path). Audit correction: the `--ui` help text says "read-only", but operators approve, hold, retry, pause from it (that help text is #959; do not repeat "read-only").
   - **Header row and alerts**: read `internal/ui/header.go` and `header_test.go` plus goldens `header-alerts-*`, `header-ascii-80x24`, `header-k8s-120x40`, `ardcpu-*`. Document what the row shows and the CPU/memory/disk alerts only with thresholds actually in the code. The audit's "CPU, memory, disk" is unverified; follow the code. Pool low-disk pause: proposal line ~324.
   - **Views 1-6**, from `internal/ui/{dashboard*,dashfocus,runnow,view,masterdetail,logtab,timeline,calm,issuelist}.go` and `docs/proposal.md` lines 575-584: 1 Dashboard boxes, focus (left/right, heavy border), Next tick box and `n` run-now (loop wakes free; scanner row asks y/N); 2 Agents six columns and card actions (`enter`, `o`, `h`/`H`/`t`, `n`); 3 master-detail and Log tab (follow/paused; keep to behaviour, avoid #907 autoscroll details); 4 Timeline; 5 Calm; 6 Issue list (search, filters, sort; open plus closed in last 7 days, 200 cap). Confirm view 4 and 5 content in code; the audit gave no detail for them. Layout breakpoints (140 / 100 columns) from proposal.
   - **Config screen (`c`) and `?` help**: `internal/ui/config.go`, `help.go`, goldens `config-*`, `*-help-*`.
   - Mention pause (file/status issue) only as far as the UI exposes it; check `internal/ui/keys.go`.
   - Do not enumerate key tables that #872 / #907 will change; no `ard config keys`. The key table now lives in `docs/site/configuration.md` (keyboard section, ~lines 31-62), so link there for keys instead of a separate keys page. Job and scanner pages (`jobpage.go`, `scannerpage.go`, goldens `job-*`, `scanner-*`) exist in code; describe them in one short overview section only if no separate doc exists in `docs/site` at write time.
2. `mkdocs.yml` (root): add `  - The command center: command-center.md` to `nav:` as a top-level item after the Operations section (after the `operations/gate-2-runbook.md` entry, before Security model), keeping indentation.
3. Cross-links, one sentence each, relative links: `docs/site/operations.md` (where operators watch/pause), `docs/site/getting-started.md` (at the `ard serve` step, ~line 80), `docs/site/configuration.md` line ~31 (keyboard remap sentence). #948 also edits configuration.md: keep that edit to a single added link to minimise conflict.
4. Verify: `mkdocs build --strict` if installed (deps in `docs/site/requirements.txt`; do not install). Otherwise check links by hand. In the PR, list each place the audit differed from the code (at least the "read-only" help text).

### Network inputs
None.

### Test plan
- No code tests. `make lint test` unchanged (run once to confirm nothing else touched).
- `mkdocs build --strict` (if available): new page in nav, no broken links.
- Manual: every key, column, box and flag named in the page appears in code or a golden in `internal/ui/testdata/`; page matches `git diff` showing only `docs/site/*.md` and `mkdocs.yml`.
- Edge cases: UI off in non-TTY, `--ui` on dumb terminal (error), narrow terminals (layouts below 100 columns).

### Risk
Low. Docs only; no protected paths. Merge-conflict risk with #948 (configuration.md) and drift risk with #907, #941, #959, #872, so describe only merged behaviour.

### Size
S to M (about 150-250 lines). Files: `docs/site/command-center.md` (new), `mkdocs.yml`, `docs/site/operations.md`, `docs/site/getting-started.md`, `docs/site/configuration.md`.
