# Plan for #946

## Implementation

### Steps

1. Create `docs/site/labels.md` (new), titled "Labels and issue states", in the house style of `docs/site/command-center.md` and `docs/site/keys.md` (operator voice, short sections, tables). Sections:
   - **The label catalogue.** Take the static labels from `labels.Static()` in `internal/labels/labels.go` (fourteen: `ard:pending`, `ard:executor:failed`, `ard:needs-human`, `ard:needs-approval`, `ard:hold`, `ard:approved`, `ard:tests:failed`, `ard:keep`, `ard:pause`, `ard:waiting`, `ard:p0`..`ard:p3`), plus the grammar labels `ard:<stage>:<role>[:running|done]`, `ard:review:<role>:changes` and `ard:scanner:<name>`. For "set by" and "meaning" use the label table in `docs/proposal.md` (around lines 60-87). Priority: set by humans only, unlabelled counts as P2, several count as the highest (`labels.Priority`).
   - **Blocked by.** From `docs/proposal.md` ("Dependencies" ~line 293 and "Suggested dependencies (#757)" ~line 295): triage plans as usual, only the worker start waits; an open blocker gives `ard:waiting` plus one comment; the approvals watch (`intervals.approvals`, default 1m) removes `ard:waiting` and re-plans when every blocker closes as completed, and the new plan needs a fresh `ard:approved`; a blocker closed as not planned or duplicate, or a cycle, gives `ard:needs-human`; ard also adds links itself (suggested by the triage engineer or derived from overlapping plans), comments, and does not re-add a link a human removed. Confirm #756 and #757 are merged (`internal/deps` exists on main; yes at planning time) before writing.
   - **Status words.** Use `issueStatus` in `internal/snapshot/issuelist.go` for the mapping, in its precedence order: `running` (a job runs now), `failed` (`ard:executor:failed` or latest job failed), `needs-you` (`ard:needs-human`, `ard:needs-approval`, or awaiting approval), `held` (`ard:hold`), `waiting` (`ard:waiting`), `pending` (`ard:pending`), `-`; closed issues show `done` (closed as completed and ard worked on it) or `closed` (`closedStatus`). Note the audit's list is in the order of `docs/site/command-center.md` line 79, but precedence is the order above. Row marks exist: `Mark` in `internal/ui/masterdetail.go` line 42 (`!` `?` `~` `●` `+`, with ASCII fallbacks); find where each is assigned (grep `Mark:` in `internal/ui`) and document each with its meaning. Find the row marks in `internal/ui` (grep the issue list and the needs-you/Calm views for the glyphs) and document only marks that exist; if there are none in the issue list, say nothing about them and note it in the PR.
   - **Moving an issue on.** Approve (`a`, adds `ard:approved`; counts only when added by an allowed actor after triage finished), retry (`t`, or remove `ard:executor:failed`), clear `ard:needs-human` (`h` toggles), hold (`H`, `ard:hold`; remove to release). Take key names and defaults from `docs/site/keys.md` (actions `approve`, `retry`, `needs_human`, `hold`) and link to it. Also say it can be done in the GitHub UI by editing labels. Verify each action's exact behaviour in `internal/servecmd/controls.go` before writing.
2. `mkdocs.yml`: add `- Labels and issue states: labels.md` to `nav:`, after the "Operations" group (or inside it, next to `operations.md`; match whichever reads best), keeping indentation.
3. Add links to the new page from pages that mention these topics: `docs/site/command-center.md` (line 79, the status words), `docs/site/keys.md` (acting-on-an-issue keys), `docs/site/operations.md`, `docs/site/troubleshooting.md` and `docs/site/roles/workers.md` where they mention `ard:needs-human`, `ard:executor:failed` or `ard:waiting`. Link with relative paths, one link per page is enough.
4. Run the docs checks: `make test` (includes `internal/docscheck`, which may check docs against the code) and, if available, `mkdocs build --strict` for broken links. Fix findings.
5. In the PR description list where the audit disagreed with the code (for example the status-word order, any mark that does not exist).

Constraints: docs and `mkdocs.yml` only; do not document unmerged features (`ard config keys`, #872). Do not edit `docs/proposal.md`. Conflicts to watch: #971 (open) edits `docs/site/configuration.md`, UI and snapshot code, and #952 edits `docs/site/operations.md` and `mkdocs.yml`; re-read both files on rebase, and keep step 3 edits to `operations.md` and `mkdocs.yml` to one line each to limit conflicts.

### Network inputs

None.

### Test plan

- `make test` passes, including docs-related tests in `internal/docscheck` (file: that package).
- Every label named in `docs/site/labels.md` is found in `labels.Static()` or the grammar (manual check: grep each `ard:` name against `internal/labels/labels.go`).
- Every status word on the page equals a `Status*` constant in `internal/snapshot/issuelist.go`.
- `mkdocs build --strict` (if installed; `docs/site/requirements.txt`) shows no broken links and the page is in the nav.
- Failure case: a link to a page that does not exist, or a nav entry with a wrong path, must fail the strict build.

### Risk

Low. Docs and nav only, no code, no migrations. `mkdocs.yml` is not under `merge.protected_paths` as far as the plan could tell (check `.ard/config.yaml` before the PR). The main risk is stating something the code does not do, which step 1 guards against by verifying each claim; a textual conflict with #952 or #971 is possible.

### Size

M (about 120-200 lines added): `docs/site/labels.md` (new), `mkdocs.yml`, `docs/site/command-center.md`, `docs/site/keys.md`, `docs/site/operations.md`, `docs/site/troubleshooting.md`, `docs/site/roles/workers.md`.
