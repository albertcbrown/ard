# Plan for #955

## Implementation

### Steps
All edits are to `docs/site/security.md` (existing page, bullet-list house style; write for operators). No `mkdocs.yml` change: no new page. Add one bullet each, after the "Host mode and Docker" bullet, and link to existing pages where noted.

1. **Local config file.** Verified: `.gitignore` line 24 lists `.ard/config.local.yaml`; `internal/committer/codepath.go:48` rejects it; the worker diff guard rejects it; `internal/configsrc/configsrc.go` reads it only from the operator's checkout; the file may hold only `keyboard:` (`docs/site/configuration.md:46`, proposal line 487). Write: the file is personal, stays on your machine, is gitignored (`ard init` adds it to yours), is refused by the committer and the worker diff guard, and is never copied into a job worktree or agent input. Link to `configuration.md`. Do not mention `ard config keys` (#872 not merged).
2. **`network` setting.** The audit says "advisory, not enforced". This is only partly right. Verified in `internal/executor/envpolicy.go` (sets `ARD_NETWORK=0/1` plus the "Network: available/unavailable." prompt line), `internal/executor/local/docker.go:67` (`--network none` only when the job's network is `none`), `internal/worker/run.go:854` (set only for the worker test step when `network: false`, because that step carries no model credential) and `internal/reviewer/aid.go:107` (reviewer aid always runs with no network); proposal lines 525-534. Write: for agent steps `network: false` is a request, not a boundary (host mode and Docker give the agent network either way); Docker enforces no network only for a worker's test step and a reviewer's aid. Advise a spend-capped workspace key for roles with network (proposal line 534). PR body must say the audit was wrong on this point.
3. **Fetched inputs.** Verified in proposal line 134, `internal/closeout/fetched.go`: workers record fetched bytes under `fetched:` in their role file (max 50, https URLs only); the PR body lists URL, landing path, sha256, verified_by (`none` shows as unverified); after a `done` step the controller hashes each landed file, fills in an absent sha256 and fails the job (no retry) when a given sha256 does not match. Note the sha256 is optional in the record, and the agent's own capture note (`CAPTURE.md`) is not evidence. Also one sentence on `needs-network` bounce (proposal line 136), optional.
4. **`ARD_AGENT_IMAGE`.** Verified: `internal/servecmd/serve.go:578` (`EnvAgentImage`). Roles without a `Dockerfile` that read untrusted input run in this image under Docker instead of on the host; unset means host mode (`internal/config/types.go:303-352`; proposal line 477). Extend the existing "Host mode and Docker" bullet or add a short bullet.
5. **Host-job warning.** Verified: `internal/ui/config.go:84-95` shows a WARNING on the config screen when jobs run on the host; the list is `HostReach()` in `internal/executor/local/hostwarn.go:22`: the GitHub App private key file (`ARD_GITHUB_PRIVATE_KEY_FILE`) by path, `~/.config/gh`, write access to the controller's clone, `~/.ard` (state, snapshots, pause file, other jobs' worktrees and logs), and undoing `chmod a-w` on a read-only worktree. Fix: set `ARD_AGENT_IMAGE`. Mention the same text is logged as `executor.host_untrusted` and printed to stderr. Correct the existing "Agents hold no GitHub token" bullet only by cross-reference: host jobs can read the key file even though the agent is not given a token.
6. Cross-link: link `security.md` from nothing new unless an existing page already names these topics (check `configuration.md`, `install.md` with grep); keep edits to links only.

### Network inputs
None.

### Test plan
Docs only; no Go tests. Run `mkdocs build --strict` if mkdocs is installed (deps in `docs/site/requirements.txt`; do not install), and check that each relative link resolves. Check every claim against the cited file again before writing. Failure case: any claim not supported by code goes in the PR description.

### Risk
Low. Docs only; no protected paths, interfaces or migrations. The only risk is a wrong security claim, hence the verified citations above.

### Size
S. Files touched: `docs/site/security.md` (and at most one-line links in other `docs/site/` pages).
