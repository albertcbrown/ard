# Plan for #944

## Implementation

### Steps
1. New file `docs/site/command-center/issue-and-job-pages.md`, title "Issue detail, jobs and logs". Placement: a subdirectory beside the existing `docs/site/command-center.md`, the same pattern as `operations.md` with `operations/gate-2-runbook.md`. The URLs do not collide. No other open issue creates this directory. House style: operator voice, short tables, key names in backticks, links like `configuration.md#keyboard`. Verify each claim in the code before writing it (sources below).
   - **Issue detail** (`internal/ui/detail.go`, `internal/ui/related.go`, the `detail*` goldens in `internal/ui/testdata`, the "Issue detail" bullets in `docs/proposal.md`). Cover:
     - Panels: Facts, Description, Jobs, Related, and Why/Do/Said on wide layouts.
     - Jobs table: columns `# start stage:role try status took cost` (`jobRows`, detail.go ~559), oldest first, `enter` opens a job.
     - Keys `a`, `t`, `h`, `H`, `o`, `O`: confirm against `internal/keymap/keymap.go` (ScreenIssueDetail) and `internal/ui/keys.go`.
     - Toasts: `could not open the browser: <url>` (`openURL`, keys.go:44) and `#N is closed` (`refuseClosed`, keys.go:385).
   - **Related panel and back navigation: document them.** They are on main (`internal/ui/related.go`, commit f00a84f, #942), so the lead's concern is resolved. Cover:
     - Row kinds: blocked by, blocking, parent, sub-issue, PR.
     - Focus on the panel with `tab` or whichever key `focusRelated` uses; `enter` on a row opens that issue; `esc` goes back. Confirm the exact keys in `related.go` and `keymap.go`.
     - Messages: `related not loaded: …`, `partly loaded: …`.
   - **Job page** (`internal/ui/jobpage.go`, `jobpage*_test.go`, goldens). Cover:
     - Files list: labels close-out, log, costs, `prompt`.
     - Missing-file notes: `not committed yet` (any file not yet on the branch) and `no redacted copy yet` (log only, `NoRedactedCopy`).
     - Keys: `enter` opens the file; `esc` closes the file, then the page; `v` raw/parsed (`raw_log`); `G`/`end` follow; `i` fold prompt header; `s` autoscroll; `g`/`home`, `pgup`/`pgdown`, `ctrl+u`/`ctrl+d` scroll. Check the Log-scope keys.
     - Live tail of a running job: see `jobpage.go` ~640–715 (`agentLog`, `jobLive`).
     - Never an unredacted log of a finished job (already stated in command-center.md).
   - **Audit error to correct, and say so in the PR.** `withheld: not redacted` and `log expired (7-day retention)` are NOT job-page texts. They are in `internal/ui/scannerpage.go:480-485` and belong to the scanner page's run log (hold = log exists but not marked redacted; expired = past 7-day retention). Do not describe them on the job page. Either put them in a short section "Scanner run logs" with a pointer, or leave them out (check whether another docs issue covers scanner pages). The explanation that a redaction hold is not a bug belongs there, and the job-page equivalent is `no redacted copy yet`. Grounding in `docs/proposal.md` lines ~181 (redaction, 7-day host-local log).
   - Also check the audit's other claims: issue refs #897 and #900–#903 are only for the worker to read, not to cite on the page. Do not cite issue numbers in the page.
2. `mkdocs.yml`: replace `- The command center: command-center.md` with a section:
   ```
   - The command center:
       - command-center.md
       - Issue detail, jobs and logs: command-center/issue-and-job-pages.md
   ```
   This mirrors the Operations entry. `strict: true`, so every link must resolve.
3. Link the new page from `docs/site/command-center.md`: the "3 Master-detail" paragraph that says `enter` opens the issue's own page (and the "Acting on an issue" section), and the sentence on job pages. Fix any claim there that the code contradicts (for example "related issues" in the jobs table sentence, which is the Related panel). Optionally link from `docs/site/troubleshooting.md` if it mentions logs or redaction holds. Do not touch `docs/site/operations.md` or `docs/site/configuration.md`, since other open docs issues (#952, #948) edit them.
4. Run `mkdocs build --strict` if mkdocs is installed (`docs/site/requirements.txt`); otherwise check links by hand. Run `make lint test` only if any Go file changed (none should).

### Network inputs
None.

### Test plan
- No code tests. Docs-only change.
- `mkdocs build --strict` (needs the packages in `docs/site/requirements.txt`) passes: the nav entry resolves and the relative links and anchors resolve.
- Spot-check every quoted string against code: `could not open the browser:`, `#N is closed`, `not committed yet`, `no redacted copy yet`. Check every key against `internal/keymap/keymap.go` defaults.
- Edge cases: no related issues; running job; closed issue; remapped keys (point to `configuration.md#keyboard`).

### Risk
Low. Markdown plus a nav change. No protected paths expected (`.ard/`, `.github/` are untouched). The main risk is describing behaviour wrongly, so verify against the code. Concurrent docs PRs also edit `mkdocs.yml` (#958, #955, #951, #950, #949, #948), so a nav merge conflict is possible; rebase on main.

### Size
M. Files: `docs/site/command-center/issue-and-job-pages.md` (new, ~120–200 lines), `mkdocs.yml`, `docs/site/command-center.md`, optionally `docs/site/troubleshooting.md`.
