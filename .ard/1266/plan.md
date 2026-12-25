# Plan for #1266

## Implementation

Docs-only; edit files under `docs/site/` only. Facts below were checked against `internal/starterdrift/drift.go`, `lock.go`, `internal/servecmd/starterdrift.go`, `starterupdate.go`, `internal/ui/starter.go`, `internal/setupcmd/cmd.go`, `internal/configcmd/config.go` and `internal/initcmd/upgrade.go`.

### Steps

1. `docs/site/operations.md`, rewrite the `## Upgrades` section (line ~142). Keep the first sentences (build new `ard`, stop `ard serve`, run `ard config check`). Add subsections or paragraphs for:
   - **How an upgrade reaches the repo.** `ard init --pr` or the command center `U` key opens a pull request from the `ard-init` branch (same code, `initcmd.Plan`/`initcmd.Propose`). ard never writes `main`: a human must merge the PR, using Squash or a merge commit (never fast-forward or rebase, as in `getting-started.md` line 39). Nothing takes effect until merged because `ard serve` reads `origin/main`. It updates only unedited files, leaves edited files alone with a diff against the starter, never deletes. The context docs (`PRODUCT.md`, `VISION.md`, `TECH_STACK.md`) are created only when missing and never drift.
   - **Drift states**, as a table (state, meaning): `current` (content and exec bit equal the starter); `starter_updated` (differs from the starter but still matches the hash in the lock, so you did not edit it and the starter moved; `ard init` updates it); `edited_and_starter_changed` (differs from the starter and from the lock hash, or has no lock entry; you edited it, so `ard init` leaves it alone and shows the diff); `missing` (in the starter, not in the repo; `ard init` adds it); `dropped` (in the lock but no longer in the starter; left in place, delete by hand); `binary_older` (not a per-file state: the running binary's version is older than the version in the lock, so no per-file check is made; upgrade ard).
   - **Severity.** `warning` for a `starter_updated` or `edited_and_starter_changed` file that is executable or read by an enabled role (`scan`, `aid`, `Dockerfile`, and any file in an enabled scanner or reviewer directory except `prompt.txt`, `config.yaml`, `*.md`); everything else drifted is a `notice`. See `executable()` and `Classify` in `internal/starterdrift/drift.go`.
   - **The lock.** `.ard/ard-init.lock` records the ard version and the sha256 of each starter file `ard init` wrote or found identical. "You edited it" = the file's hash differs from the lock's hash; "the starter changed" = it differs from the built-in starter. A hand-edited or invalid lock never fails the check: bad entries are ignored and the file counts as edited. Do not edit the lock. Version comparison uses `vMAJOR.MINOR.PATCH`; dev builds or an empty lock version are never "older".
   - **Where it is reported.** The `starter` row of `ard setup --check` (reads `origin/main`; status ok `no drift`, otherwise info, never changes the exit code) and the `starter:` line of `ard config check` (working tree, or `--ref`). Quote the summary strings: `ok`, `drift: N files (W warnings); run ard init --pr`, `binary older than .ard/ard-init.lock (vX); no drift check`. Also `ard serve` logs one `starter.drift` event per new config snapshot (counts per state, warnings, notices) and posts one status-issue comment per drift set when an update is proposed.
   - **Command center.** Short paragraph linking to [the command center](command-center.md#1-dashboard) and [keys](keys.md).
2. `docs/site/command-center.md`, expand the **Starter update** bullet (line 53) under "1 Dashboard", or split it into a short subsection. Describe: the notice `starter roles: N files behind (W warnings) — U to propose an update` in dim style; one `! scanners/cve: scan is behind the starter` line per warning in warning style; after a proposal `update proposed in PR #N` until a snapshot shows no drift; `ard binary is older than .ard/ard-init.lock; upgrade ard` in warning style (and `U` only shows that toast); `U` with no drift toasts `starter roles are up to date`; the key hint `starter update` appears in the dashboard focus hints only when drift exists. The dialog: default No, `y` confirms, any other key cancels, `enter` opens the diff of an edited file; a second request while one runs is refused. Results toasts: `opened PR #N: <url>`, `nothing to propose: only edited files differ`, and the existing-branch message (see step 4). Under `--dry-run`: `dry-run: would open the ard-init PR (see the ledger)`. State that merging the PR (by a human) clears the notice.
3. `docs/site/keys.md`: the table row for `starter_update` (line 102) already exists; extend its description if desired and add one short paragraph (for example under "See the effective keys" or after "Per-screen overrides") saying `starter_update` is dashboard-only, default `U`, remappable under `keyboard.dashboard`, and inert when there is no drift or the binary is older; link to the command center page. Check the table text is the same as `internal/keymap/keymap.go:104` (the docscheck test compares them).
4. `docs/site/troubleshooting.md`: add two sections, in the existing `## <symptom>` style:
   - `## ard-init branch already exists`: `ard init --pr` or `U` pushes nothing when `ard-init` is on the remote. With an open PR the message is `branch ard-init exists: open PR #N <url>`: merge or close that PR. With none: `branch ard-init exists with no open PR; merge or delete it`: delete the remote branch (or merge it), then repeat. Source: `existingBranch` in `internal/initcmd/upgrade.go`.
   - `## binary older than ard-init.lock`: `ard setup --check` / `ard config check` print `binary older than .ard/ard-init.lock (vX); no drift check` and the command center shows a warning. The repo was initialised by a newer ard; upgrade the binary (see [Upgrades](operations.md#upgrades)); do not downgrade the lock.
5. `docs/site/getting-started.md` line 53 (optional, one clause): link "Rerunning `ard init` after an upgrade" to the new Upgrades section.
6. Run `make docs-check` (needs mkdocs-material; if mkdocs is missing, at least run `go test ./internal/docscheck/...`, and say so in the PR). Fix any broken anchor (`mkdocs build --strict`) or docscheck failure.

### Network inputs

None.

### Test plan

- `make docs-check`: strict mkdocs build plus `go test ./internal/docscheck/...` (keys table vs `internal/keymap`, links, anchors). Expect pass.
- Manual: each quoted string in the docs appears verbatim in the code (`grep` the summary, toast and notice texts listed above).
- Edge: new headings produce anchors used by links (`operations.md#upgrades`, `command-center.md#1-dashboard`); the keys row text unchanged from the keymap description.
- Failure: if docscheck reports a drift in `keys.md`, align the row with `internal/keymap/keymap.go`.
- No code changes, so no Go tests added.

### Risk

Low. Docs only, no protected paths (`docs/site` is not under `.ard/` or `.github/`). Possible merge conflict in `docs/site/operations.md` with open issue #1269 (and earlier #1260/#1261 if still open): keep edits confined to the Upgrades section.

### Size

M. Files: `docs/site/operations.md`, `docs/site/command-center.md`, `docs/site/keys.md`, `docs/site/troubleshooting.md`, optionally `docs/site/getting-started.md`.
