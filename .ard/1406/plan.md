# Plan for #1406

## Design

### Approach

Reuse the existing per-role `ard:worker:<role>[:running|:done]` labels. No new label names. A hand-off is one worker close-out adding `:done` for itself and the request label for the next role.

**Sequence** (one pure function, new, `config.Resolved.WorkerSequence`):
- New config key `workers.order`: a list of unique, discovered worker role names. An unknown or repeated name is a load error. Unset or empty means today's behaviour.
- Lead `worker:` as a YAML list (1 to 4 unique names) is the exact sequence and overrides `workers.order`.
- Lead `worker:` as a string `x` (today's form): if `x` is the last name in `workers.order`, the sequence is the whole order; otherwise it is `[x]`. So `[engineer]` is how a lead runs the engineer alone.
- If any name in a lead list is not a worker role, drop the whole list (`Skip` "no such role"), so the gate ends needs-human.

**Which sequence a claim uses:** the worker loop resolves it at claim time from `closeout.LeadWorker` and the current config. If the claimed role is not in the lead's sequence (a maintainer added the label), the sequence is `[role]`. With no lead record, use `workers.order` if it holds the role, else `[role]`. No new state.

**One branch:** every stage uses `worker/<last-role>-<n>-<slug>`, the branch of the sequence's last role (call it the owner). Pass the owner to `resolveBranch`. Review-fix, conflict rounds, PR watch and the merger read the role from the branch name, so they keep targeting the final role unchanged. Routing fixes to an earlier role is stage 4.

**One PR:** only the last role opens it. A non-final stage:
- runs the agent, diff guard and push as now;
- skips the role's `tests` and fix loop (its tests may be meant to fail; the gates are stage 3);
- never opens a PR, including on the `finishWithPR` paths after a push;
- closes out with new `WorkerResult.Next` set to the next role.

**Close-out** (`buildWorker`): when `Next` is set and there is no `Hold`:
- do not require a PR;
- `Clear` the next role's `:done` on the issue, then `Requests` `ard:worker:<next>`;
- `Terminal` is this role's `:done`; `Remove` is `:running`;
- request no reviewers; record any `review:` entries in the role file's `next:` as `Skipped`;
- if `Next` is no longer a worker role, end needs-human.

The close-out comment says which worker is next and has no Tests or PR line. The `doc.go` rule "never `:done` without a PR" gets this one exception.

**Ordering safety:** the worker loop must treat an issue with an open worker close-out as busy (today it does so only for triage), so the next stage cannot start from a half-closed one.

**Next stage inputs:** `triageInputs` also lists earlier `worker-*.md` role files and logs, as untrusted. The current role's own file is still scrubbed.

**Gate:** `decideFanIn` takes the sequence. It reports `worker-gone` for any missing name and, on `fReady`, requests only the first. The approval comment names the whole sequence. `regateAfterTriage` names the first role. `gateInputs` applies its `network: false` check to every role in the sequence. One `ard:approved` covers all stages.

**Unchanged:** a `needs-network` result in a later stage ends needs-human, because `NetworkRound` already refuses once the branch exists. Starter prompts are stage 5.

### Affected modules

- `internal/config`: `raw.go` (new `workers:` mapping with `order`, unknown subkeys rejected), `load.go` (validate), `types.go` (`Resolved.WorkerOrder`, new; `WorkerSequence`, new), `render.go`.
- `internal/closeout`:
  - `rolefile.go`: `rawFront.Worker` and `checkTypes` accept a string or a list of strings; new `RoleFile.WorkerList`; still `triage:lead` only.
  - `plan.go`: new `Plan.WorkerList` (`json:",omitempty"`), validated in `Build`.
  - `closeout.go`: `LeadWorker` returns the names and whether they were a list; old records with only `Plan.Worker` still read.
  - `worker.go`: `WorkerResult.Next` (new), `buildWorker`, `workerLines`.
  - `comment.go`, `doc.go`.
- `internal/worker`: `run.go` (`run` resolves the sequence; `exec`, `finishWithPR`, `finish`, `triageInputs`), `candidates.go` (open worker close-outs count as busy), `loop.go` (`Store` gains `CloseoutsOf`), `doc.go`.
- `internal/triage`: `fanin.go` (`fanInInput`, `decideFanIn`, `gateIssue`, `gateReady`, `askApproval`, `regateAfterTriage`), `inputs.go`.
- Tests beside each, on the GitHub fake: config resolution table; scalar and list parsing; a two-stage run giving one branch and one PR; a hold in stage one opening no PR; a review-fix round claiming only the final role.
- Docs: `docs/proposal.md` (label table and the text around it, role-file frontmatter, gate and worker sections, config reference), `docs/site/labels.md`, `docs/site/configuration.md`.
- Do not edit `.ard/config.yaml`.

### ADR

ADR needed: no, because this extends the recorded label and close-out design and reverses nothing; `docs/proposal.md` records it.
## UX

No new commands, flags, keys or label names. With no `workers.order` and a lead that names one worker as text, every label and message stays as it is today.

### Flows

**Set the order** (`.ard/config.yaml`, by a maintainer):

```yaml
workers:
  order: [test-engineer, engineer]
```

`ard config check` lists `workers.order` in the effective config when it is set.

**Two-stage issue**, as labels on the issue:

| Moment | Labels added or removed |
| --- | --- |
| Gate starts | `+ard:worker:test-engineer` (first role only) |
| Stage 1 claimed | `+ard:worker:test-engineer:running` |
| Stage 1 closes | `+ard:worker:test-engineer:done`, `+ard:worker:engineer`, `-…test-engineer:running`; no PR |
| Stage 2 claimed | `+ard:worker:engineer:running` |
| Stage 2 closes | `+ard:worker:engineer:done`, `-…engineer:running`; draft PR, `ard:review:*` on the PR |

- One `ard:approved` covers every stage. Nothing to click between stages.
- A stage that ends needs-human or failed hands off nothing. It is cleared or retried as today.
- A maintainer who adds `ard:worker:<role>` by hand for a role in the sequence starts there; earlier roles are skipped. For a role outside it, only that role runs.

**Command center**
- Status words, columns, keys and the approve key are unchanged. `QueueItem.Role` stays the first role.
- Fix needed in `internal/ui/dashboard.go` `idleReason`: between stages the issue has `:done` for one worker and a request for the next, and today's ranking would show it as done (`+`, `worker:test-engineer:done`). A requested worker role with no `:done` or `:running` of its own must outrank another worker role's `:done`. The row then shows `worker:engineer` with the idle mark `-`. Review labels still outrank both. Add a test for this case.

**Docs site** (beyond the Design's list)
- `docs/site/configuration.md`: a `## Worker order` section with the key, the example above, and the three lead forms: list = exact sequence; one name that is last in the order = the whole order; `[name]` = that worker alone.
- `docs/site/labels.md`: under "Moving an issue on", a short "Hand-off between workers" part with the table and the hand-added label rule above.

### Messages

`<role>`, `<next>` are role names. Text for a single-worker sequence is unchanged everywhere.

**Stage close-out comment** (non-final). Header and summary as today, then:

```
**ard · worker:test-engineer · done**

<summary>

Requested next: `ard:worker:engineer`
Handed off to the `engineer` worker, which continues on the same branch. No pull request is open yet, and this stage ran no tests.
Output: …
```

No `PR:` or `Tests:` line. The `Large change`, `Scope:` and `Files outside the plan:` lines still appear when set. The final stage's comment is as today.

- Skipped `review:` entry of a non-final stage: `` `review:<name>` (not the last worker) ``
- Next role gone, needs-human reason: `next worker <next> is not a worker role`

**Approval comment** (`askApproval`), two or more workers:

> Triage is complete; the plan is in `.ard/<n>/plan.md`. A maintainer adds `ard:approved` to start the `test-engineer` worker, then the `engineer` worker. One approval covers both. An approval given before triage finished does not count: remove and re-add the label.

For three or four: "to start the `a`, `b` and `c` workers, in that order. One approval covers all of them."

**Gate, worker without network** (`rWorkerNoNet`), two or more workers; name the offending role, keep the existing options sentence after it:

> The plan has an input a worker must fetch, but the `<role>` worker role has `network: false`, so ard will not start any of the chosen workers.

`worker-gone` and re-gate comments keep their text; they name the missing role and the first role respectively.

**Lead role file**
- Unknown name in a list, in the close-out comment, one entry per unknown name: `` `worker:<name>` (no such role) ``
- Wrong type (not text or a list of text): `field worker: wrong type` (as today)
- Empty, over 4, or repeated: `field worker: a list needs 1 to 4 different names`

**Config load errors** (`File: Key: Msg`):

| Key | Msg |
| --- | --- |
| `workers.order[<i>]` | `unknown worker role "<name>" (no .ard/workers/<name>/ directory)` |
| `workers.order[<i>]` | `"<name>" is listed twice` |
| `workers.<subkey>` | `unknown key (want order)` |

### Design files

none
## Docs

Describe only what this stage ships. Do not describe a `test-engineer` starter role, red or green gates, a test-file edit guard or review routing to an earlier role as existing. `test-engineer` in examples is a role the maintainer creates under `.ard/workers/`. Message wording is as in `## UX`.

### Docs to change

- `docs/proposal.md`:
  - "Label state machine": `ard:worker:<role>` is set by the triage gate (first role) and by an earlier worker's close-out (next role). A non-final worker's `:done` hands off to the next worker's request label. Add the two-stage label table from `## UX`.
  - "The .ard/ contract": `worker:` in the lead's role file is one name, or a list of 1 to 4 different names. Show both forms. Worker inputs include earlier workers' role files and logs, as untrusted input.
  - "Triage loop": the lead routing and fan-in gate paragraphs state how the sequence is chosen (rules as in the `configuration.md` bullet below), that the gate requests only the first role, that one `ard:approved` covers all, that every role must exist, and that the `network: false` check applies to every role in the sequence.
  - "Worker loop":
    - Step 1: the loop never adds its own request label, but a close-out adds the next role's. An open worker close-out keeps the issue busy.
    - Step 2: all stages share `worker/<last-role>-<issue#>-<slug>`.
    - Steps 7 to 9: a non-final stage runs no tests or fix loop, opens no PR (even after a push), requests no reviewers, records its `review:` entries as skipped, and ends `:done` while requesting the next role. This is the one exception to "never `:done` without a PR". A hold, needs-human or failure hands off nothing. A next role that no longer exists ends `needs-human`.
    - `needs-network` after an earlier stage has pushed ends `needs-human`.
  - The "Review feedback loops back here" paragraph: fix and conflict rounds go to the last worker, the one named in the branch.
  - "Configuration": add a commented `workers: { order: [...] }` line to the YAML example. State that unset or empty means one worker as before, and that an unknown or repeated name is a load error.
- `docs/site/configuration.md`: new `## Worker order` section.
  - A table row whose first cell is `` `workers.order` `` (default: unset). `internal/docscheck` requires it once the key is in `config.Keys()` (`internal/config/keys.go`, add it there).
  - The YAML example `order: [test-engineer, engineer]` and the load errors (unknown role, repeated name, unknown key under `workers`).
  - The lead forms as a bullet list, not a table, because docscheck reads backticked first cells as config keys:
    - A list is the exact sequence and overrides `workers.order`.
    - One name as text that is last in the order runs the whole order.
    - Any other single name runs alone.
    - `[name]` always runs that worker alone.
  - In "Overrides", the `tests`, `max_test_fixes` and `reviewers` rows say they apply only to the last worker of a sequence.
- `docs/site/labels.md`: under "Moving an issue on", a "Hand-off between workers" part with the label table from `## UX`. One approval covers all stages. A stage that stops hands off nothing and is cleared or retried as usual. Adding `ard:worker:<role>` by hand for a role in the sequence skips the earlier workers. For a role outside the sequence, only that role runs.
- `docs/site/roles/workers.md`:
  - "What it does" and "Inputs and outputs": several workers can run in order on one branch. Only the last runs tests and opens the draft PR, and an earlier worker's tests are neither run nor checked. Later workers read earlier workers' reports and logs. Review fix rounds go to the last worker.
  - "Network": `needs-network` from a later stage, after an earlier one pushed, ends `needs-human`.
  - "Labels": a worker's close-out can request the next worker. Link to the hand-off part of `labels.md`.
- `docs/site/roles/triage.md`: under "Labels", `ard:worker:<role>` is set for the first worker of the sequence, with a link to "Worker order".
- `docs/site/roles/index.md`: under "The role file", the lead's `worker` is one name or a list of 1 to 4 different names, with a link to "Worker order".

### Docs not changed

- `README.md`, `docs/site/index.md`, `docs/site/getting-started.md`: the default single-worker flow they describe is unchanged.
- `docs/site/command-center.md` and its subpages: the idle-mark fix in `## UX` adds no status, mark, key or column.
- `docs/site/operations.md`, `docs/site/troubleshooting.md`: no new failure reason or command. The new errors name the key or role themselves.
- `docs/layout.md`: no package is added or changes purpose.
- `CLAUDE.md`, `.ard/PRODUCT.md`, `.ard/config.yaml` and role prompts: human-owned or protected, and starter prompts belong to stage 5.
## Implementation

### Steps

Each step leaves `make lint test` green; new fields are unused until the step that reads them.

1. `internal/config/raw.go`, `types.go`, `load.go`, `keys.go`, `render.go`: add a `workers:` mapping with `order` (list of strings), rejecting other subkeys (`workers.<subkey>: unknown key (want order)`). Add `Resolved.WorkerOrder []string` (new). Validate each name against the discovered worker roles (unknown: `unknown worker role "<name>" (no .ard/workers/<name>/ directory)`; repeat: `"<name>" is listed twice`). Add `workers.order` to `config.Keys()` and render it in `WriteYAML` only when set. Add `func (r *Resolved) WorkerSequence(lead []string, leadList bool, claimed string) []string` (new, pure) implementing the Design rules: list = exact sequence; text that is last in the order = whole order; else `[x]`; claimed role not in the lead sequence = `[claimed]`; no lead record = the order if it holds the claimed role, else `[claimed]`.
2. `internal/closeout/rolefile.go`, `plan.go`, `closeout.go`: `rawFront.Worker` and `checkTypes` accept a string or a list; new `RoleFile.WorkerList` (lead only); a list must have 1 to 4 different names (`field worker: a list needs 1 to 4 different names`); unknown names are dropped as a whole with `` `worker:<name>` (no such role) ``. Add `Plan.WorkerList` (`json:",omitempty"`), validate in `Build`, and make `LeadWorker` return the names and whether they were a list; old records with only `Plan.Worker` still decode.
3. `internal/closeout/worker.go`, `comment.go`, `doc.go`: add `WorkerResult.Next string` (new). In `buildWorker`, when `Next` is set and there is no `Hold`: no PR required; `Clear` the next role's `:done`, `Requests` `ard:worker:<next>`, `Terminal` this role's `:done`, `Remove` `:running`; no reviewers; `review:` entries of `next:` recorded as Skipped with `(not the last worker)`; if `Next` is no longer a worker role, end needs-human (`next worker <next> is not a worker role`). `workerLines` prints the "Handed off to the `<next>` worker..." line instead of Tests/PR. Document the one exception to "never `:done` without a PR".
4. `internal/worker/loop.go`, `candidates.go`: `Store` gains `CloseoutsOf`; an issue with an open worker close-out is busy (as for triage today).
5. `internal/worker/run.go`: in `run`, resolve the sequence with `cfg.WorkerSequence` from `closeout.LeadWorker`; compute owner = last role and pass it to `resolveBranch`. For a non-final stage, `exec`/`testLoop` skip tests and the fix loop, `finishWithPR` and `finish` never call `openPR` (also after a push), and the result sets `Next`. `triageInputs` also lists earlier `worker-*.md` role files and logs as untrusted; the current role's own file is still scrubbed. Update `internal/worker/doc.go`.
6. `internal/triage/fanin.go`, `inputs.go`: `fanInInput` carries the sequence; `decideFanIn` reports `worker-gone` for any missing name and, on `fReady`, requests only the first; `askApproval` names the whole sequence (wording in `## UX`); `regateAfterTriage` names the first role; `gateInputs` applies the `network: false` check to every role (`rWorkerNoNet` names the offender).
7. `internal/ui/dashboard.go` `idleReason`: a requested worker role with no `:done` or `:running` of its own outranks another worker role's `:done`; review labels still outrank both.
8. Docs, as listed in `## Docs`: `docs/proposal.md`, `docs/site/configuration.md` (new `## Worker order`, table row `workers.order`), `docs/site/labels.md`, `docs/site/roles/workers.md`, `triage.md`, `index.md`. Run `internal/docscheck` via `make test`. Do not edit `.ard/config.yaml`, `CLAUDE.md` or role prompts.

### Network inputs

None.

### Test plan

Command: `make lint test`. Table-driven, GitHub fake, no network.

- `internal/config` (`load_test.go`, new `workers_test.go`): order loads; unknown role, repeated name and unknown subkey each fail with the messages above; unset or empty gives nil. `WorkerSequence` table: list overrides order; text last in order gives whole order; text not last gives `[x]`; `[x]` alone; claimed role outside sequence; no lead record with and without the role in the order. `keys_test.go` lists `workers.order`; docscheck passes.
- `internal/closeout` (`rolefile_test.go`, `plan_test.go`, `closeout_test.go`, `worker_test.go`): string and list parse; wrong type; empty, 5 names, repeated names fail; unknown name drops the list; old record with only `Plan.Worker` reads; `Next` close-out gives the right Requests/Clear/Terminal/Remove, no PR, no Tests line; `Next` plus `Hold` hands off nothing; vanished next role is needs-human.
- `internal/worker`: two-stage run with `[test-engineer, engineer]` uses one branch and opens exactly one PR, after stage 2; a hold in stage 1 opens no PR and requests nothing; stage 1 push then `finishWithPR` path opens no PR; open worker close-out keeps an issue out of candidates; a review-fix round claims only the final role; `needs-network` in stage 2 ends needs-human; single-worker flow unchanged (regression).
- `internal/triage`: gate requests only the first role; `worker-gone` for a missing later role; `network: false` on a later role blocks; approval text for two and three roles.
- `internal/ui` (`dashboard_test.go`): `:done` for one worker plus a request for another shows `worker:engineer` idle `-`; review labels still outrank.
- Edge: no `workers.order` and a scalar lead gives byte-identical labels and comments to today.

### Risk

Medium. It changes the label state machine and the controller's worker close-out (`internal/closeout`, `internal/worker`), the lead's role-file contract and the gate; a wrong hand-off could leave an issue stuck or open a PR early. No migration, no security-sensitive or protected-path edits (`docs/` and `internal/` only; `.ard/config.yaml` untouched). Concurrency: the busy check on open close-outs is what prevents the next stage starting early. Expect merge overlap with #1405, #1407 and #1408.

### Size

L (roughly 1,500 to 2,500 changed lines with tests and docs). Files: `internal/config/{raw,load,types,keys,render}.go` and tests; `internal/closeout/{rolefile,plan,closeout,worker,comment,doc}.go` and tests; `internal/worker/{run,candidates,loop,doc}.go` and tests; `internal/triage/{fanin,inputs}.go` and tests; `internal/ui/dashboard.go` and test; `docs/proposal.md`; `docs/site/{configuration,labels}.md`; `docs/site/roles/{workers,triage,index}.md`.
## Requirements

### Requirements

A maintainer can have several worker roles run one after another on one issue, on one branch, ending in one pull request. This stage ships the order and the hand-off only.

- The maintainer sets a default order with `workers.order` in `.ard/config.yaml`.
- The lead can choose the workers for one issue with a `worker:` list, which overrides that order. A single name as text runs the whole order when it is the last name in it, and otherwise runs alone.
- Each worker hands off to the next through the existing `ard:worker:<role>` labels, with no maintainer action between stages.
- A repository that sets no order, with a lead that names one worker, behaves as it does today.
- `docs/proposal.md` (including the label table) and the docs site describe what this stage ships.

Label, message and error wording follows `## UX`; sequence rules follow `## Design`.

### Acceptance criteria

1. With `workers.order` unset or empty and a lead that names one worker as text, the labels, comments, branch and pull request are the same as today.
2. `workers.order` naming an unknown role, repeating a name, or an unknown key under `workers` is a config load error that names the offending entry. A set order appears in `ard config check`.
3. A lead `worker:` list of 1 to 4 different known roles is run exactly, in that order, whatever `workers.order` says. An empty, longer or repeating list is rejected. A list with an unknown name starts no worker and the issue ends needs-human.
4. With an order of two roles, a lead naming the last one as text runs both. A lead naming the first as text, or `[<last>]`, runs only that role.
5. The triage gate requests only the first worker, and the approval comment names every worker in order. One `ard:approved` covers all of them.
6. The gate starts no worker when any role in the sequence is missing, or when an input must be fetched and any role in the sequence has `network: false`.
7. When a non-last worker succeeds, the issue gets that role's `:done`, loses its `:running` and gains the next role's request label. No pull request is opened and no reviews are requested. The comment names the next worker and says no tests ran.
8. A two-worker run uses one branch, named for the last worker, and opens exactly one draft pull request, after the last worker. That worker starts from the earlier commits and receives the earlier workers' reports and logs as untrusted input.
9. A stage that ends held, needs-human or failed requests no next worker and opens no pull request. Retrying it reruns that stage.
10. The next worker is not claimed while the previous worker's close-out is still being applied.
11. Review fix and conflict rounds are claimed only by the last worker.
12. A maintainer who adds a later role's request label by hand starts the sequence there. A label for a role outside the sequence runs only that role.
13. Between stages, the command center shows the issue as idle and waiting on the next worker, not as done.
14. `make lint test` passes with this stage alone, without the other test-first stages.

### Out of scope

- A `test-engineer` starter role or any role prompt change (stage 5).
- The `## Tests` plan section and docs-only routing (stage 1).
- Red or green test gates and the test-file edit guard (stage 3). Earlier stages run no tests.
- Routing review fixes to an earlier worker (stage 4).
- New label names, commands or command center keys.
- Editing `.ard/config.yaml`, role directories, `.github/` or the context docs.
