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
