# Plan for #954

## Implementation

### Steps
1. Edit `docs/site/troubleshooting.md` only (the page already has a `nav:` entry in `mkdocs.yml`, line 40; no new page, so no nav change). Append entries in the page's existing style (`## symptom` heading, short cause, fix, a link to the page that holds the detail). Verified facts for each entry:
   1. **`ard:waiting` / Blocked by**: cause is an open blocker in GitHub's native Blocked by field; ard adds the label and posts one comment naming the blockers (`docs/site/labels.md`, "Blocked by"). Fix: close or unlink the blocker; the approvals watch (`intervals.approvals`, every minute) removes the label and re-plans; the new plan needs a fresh `ard:approved`. A blocker closed as not planned or a duplicate, or a cycle, gives `ard:needs-human` instead (`internal/triage/deps.go`). Link to `labels.md#blocked-by`.
   2. **Card at `pending · budget` / `pending · limit`**: cause is the daily budget or a usage limit holding ready work (`docs/site/command-center.md` Stages; `internal/ui/stages.go`). Fix: wait for the window or budget reset (the Schedule view shows both and the header shows `limited`), or raise the cap in config. Plain `pending 1st` is just a place in line. Link to `command-center.md`.
   3. **Serve started paused (config load error)**: when `origin/main`'s config cannot load, serve starts paused, posts a comment on the status issue with the error in a code block, and retries every tick, resuming on its own once the config loads (`internal/servecmd/cfgloader.go`, `serve.go`; `docs/site/operations.md` kill switch). Fix: fix the config on `main`; run `ard config check`. Mention that a fetch of `origin/main` that failed is also a pause. Link to `operations.md`.
   4. **Lock**: AUDIT DIFFERENCE. The real text is `another ard serve holds the leader lock: pid=<n> host=<h> started=<time>` (or `holder unknown (<path>)`), from `internal/controller/lock_unix.go` (`ErrLeaderHeld`). It is an flock at `~/.ard/locks/<owner>/<repo>.lock` and is shared by dry-run and live, so a `--dry-run` serve blocks a live one. The lock dies with the process, so there is no stale lock to delete. Fix: stop the process named, or run on the same host only one serve per repo. On Kubernetes the chart uses one pod (Recreate).
   5. **`could not open the browser: <url>`**: a toast; copy the URL. Already documented in `docs/site/command-center/issue-and-job-pages.md` (line 51). Short entry linking there.
   6. **`withheld: not redacted` / `no redacted copy yet`**: two different pages. `no redacted copy yet` is on job pages (`internal/ui/jobpage.go`); it waits for close-out to commit the redacted copy. `withheld: not redacted` is on scanner pages (`internal/ui/scannerpage.go`), where the log exists but is not marked redacted. Neither is a fault. Audit blurs the two, so say which page shows which. A log that fails the secret scan stays withheld; link to `security.md` and `command-center/issue-and-job-pages.md`.
   7. **Keyboard config errors**: use the messages table in `docs/site/keys.md` (Errors): unknown action `keyboard.<screen>.<action>: unknown action`, conflict `keyboard.<screen>: key "<key>" is bound to both <action> and <action>`, and `.ard/config.local.yaml` may contain only `keyboard:` (any other top-level key is an error naming the file). Fix: edit the named key; `ard config check` reports it. Do NOT mention `ard config keys`: checked against main, `internal/cli/cmd_config.go` still registers it as a stub that prints "not implemented yet (tracked in #872)", even though `docs/site/keys.md` line 56 documents it. Mention that mismatch in the PR; do not fix it here.
   8. **Worker run failing on a malformed `fetched:` entry**: the worker's role file `fetched:` list is parsed strictly (docs/proposal.md "Fetched inputs (#300)": https URL, valid date and status, optional 64-hex sha256, `verified_by` of `none` or an https URL, clean `path`, at most 50). A parse error or an entry whose `path` is not a landed file gets ONE automatic retry in the same job (`internal/worker/run.go` `fetchRetry`), with no new attempt. If it fails again, or the given sha256 differs from the landed file, the job ends with cause `no_process`; a human retry (remove the failure label) starts a fresh job. Read the cause in the issue comment and `.ard/<issue#>/logs/`. Operators cannot fix the agent's file; they retry, or fix the plan's Network inputs.
2. Add cross-links from the new entries to the pages named above (relative links like the existing ones). Optionally add one sentence to `docs/site/command-center/issue-and-job-pages.md` pointing back, only if it fits; otherwise leave it.
3. In the PR description list the audit differences: item 4 (message says "leader lock" and includes holder details; dry-run shares it) and item 6 (two messages, two different pages).
4. Run `make lint test` (CLAUDE.md) and, if mkdocs is installed, `mkdocs build --strict` using `docs/site/requirements.txt`. Do not install packages.

### Network inputs
None.

### Test plan
- Docs only; no code tests. Check: `mkdocs build --strict` (if available) passes with no broken links; each message string in the page matches `grep -rn` of the quoted source file; `make lint test` still passes.
- Failure case: a link to `ard config keys` while the subcommand is not on main must not appear.

### Risk
Low: docs only, no protected paths, no interfaces. The only risk is a wrong claim, covered by the verification above.

### Size
S. Files: `docs/site/troubleshooting.md` (about 70 added lines; may reach M if entries are long), possibly `docs/site/command-center/issue-and-job-pages.md` (one line).
