# Roles overview

A role is a directory under `.ard/`. Its type is the parent directory, its name is the directory name, and `config.yaml` never lists it.

| Directory | Type | What it does |
| --- | --- | --- |
| `.ard/scanners/<name>/` | scanner | Finds problems and files issues |
| `.ard/triage/<name>/` | triage | Plans an issue |
| `.ard/workers/<name>/` | worker | Implements a plan |
| `.ard/reviewers/<name>/` | reviewer | Reviews a pull request |

`.ard/agents/main/` holds the operator persona (`prompt.txt`, optional `rules.md`). It is not a fifth kind: it has no scanner, aid or Dockerfile, and no other `agents/<name>` is allowed. It is installed and validated but not yet run, and the recommended `merge.protected_paths` protects it.

A role is an agent when it has a `prompt.txt`, and an executable (for scanners) when it has a `scan` script. A role with a `Dockerfile` runs in Docker; one without runs as a host subprocess.

## The four kinds

- [Scanners](scanners.md) find problems and file issues.
- [Triage](triage.md) roles plan an issue.
- [Workers](workers.md) implement a plan.
- [Reviewers](reviewers.md) review the pull request.

Each page lists the starter roles `ard init` ships for that kind.

Role directories are protected paths in the recommended config, so changing one takes a human approval.

## Writing a role prompt

`prompt.txt` is the whole prompt. The controller gives the agent:

- the issue and its comments as files, `.ard-input/<issue#>/issue.md` and `comments.md`, which are untrusted text;
- earlier roles' output under `.ard/<issue#>/`;
- the optional repo context docs `.ard/PRODUCT.md`, `.ard/VISION.md` and `.ard/TECH_STACK.md`, which humans own (see [Triage](triage.md#repo-context-docs));
- on a fix round, `test-output.log`;
- an optional read-only sidecar repository at `$ARD_SIDECAR`.

Tell the agent to treat the input files as data and to write only its own output file. Say which status values it may report and what each means. Test a new prompt with `ard serve --dry-run` before relying on it.

## The role file

Each agent job ends by writing one file, `.ard/<issue#>/<stage>-<role>.md`. The stage is `triage`, `worker` or `review`, so the files are for example `triage-lead.md`, `worker-engineer.md` and `review-eng-review.md`. It begins with frontmatter that code checks:

- the first line is exactly `---`, and the frontmatter ends at the next line that is exactly `---`;
- `role` is the role's name and `attempt` is a number;
- `status` is `done`, `needs-human`, `blocked` or `needs-network`. Only a [worker](workers.md#network) may use `needs-network`, and it must then list what it needs under `network:`. A reviewer's status is `done`, and its result is a `verdict` (see [Reviewers](reviewers.md#verdict-and-findings)).

Some keys belong to one kind of role, and a role file that uses one elsewhere fails the job:

| Key | Allowed on | What it is |
| --- | --- | --- |
| `verdict` | reviewers | `approve` or `changes`; required on a `done` review (see [Reviewers](reviewers.md#verdict-and-findings)) |
| `findings` | reviewers | up to 50 findings, each with `file`, `severity`, `message` and optional `line` and `blocking` |
| `fetched` | workers | files the worker fetched from the network (see [Workers](workers.md#recording-fetched-files)) |
| `network` | workers, only with `status: needs-network` | 1 to 10 inputs the worker couldn't fetch (see [Workers](workers.md#network)) |
| `worker` | the triage lead | the worker that implements the plan: one name, or a list of 1 to 4 different names run in order (see [Worker order](../configuration.md#worker-order)); required when the lead is `done` |
| `size` | the triage engineer | `S`, `M`, `L` or `XL`; required when `done`. It sets the worker's changed-line budget and is checked by the [escalation rules](triage.md#size-risk-and-areas) |
| `risk` | the triage engineer | `low`, `medium` or `high`; required when `done` |
| `areas` | the triage engineer | optional, from `security`, `privacy`, `credentials`, `data-loss` and `protected-paths` |
| `files` | the triage engineer | optional globs of the files the change should touch; reviewers are told about changes outside them |
| `blocked_by` | the triage engineer | up to 5 other open issues this one waits on, each with `issue`, `kind` and `why`; ard turns them into **Blocked by** links |
| `inputs` | the triage engineer | up to 10 network inputs, each with `path`, `provider` (`human` or `worker`) and optional `url` (see [Triage](triage.md#the-engineers-network-round)) |

`next` is an optional list, on a `done` role file, of up to 8 roles to request next, each `triage:<name>` or `review:<name>`:

- a triage role may request other triage roles (never `triage:lead` or itself) and reviewers;
- a worker may request reviewers;
- a reviewer's `next` is ignored.

An entry for a role that doesn't exist, a duplicate or one past the limit is skipped, not an error. A `review:` entry is applied once the pull request exists. The starter prompts use it only for the lead's routing and for a reviewer whose `when:` rule would skip a change that needs it.

Any other key in the frontmatter fails the job. The body, after the closing `---`, becomes the comment the controller posts.

When the status is `needs-human`, `blocked` or `needs-network`, the body should put four sections after the opening sentences and before any other, with exactly these headings in this order:

- `## Tried`: what the agent did or checked.
- `## Stuck at`: what stops it.
- `## Decision needed`: one question on one line of plain text, at most 300 characters, with its options when there are any. Write `None.` when there is nothing to decide.
- `## Smallest next step`: the smallest follow-up work that would move this forward.

A `done` report has none of them. The comment shows the `Decision needed` line first, under its header, as **Decision needed:**. Without a usable line (the heading is missing, empty, repeated or `None.`) the comment is unchanged. The headings are never checked and never fail a job. The starter prompts ask for them; a custom prompt, or a starter prompt you have already customised, must add them to get the line.

## The write allowlist

An agent cannot push or edit GitHub. The controller commits a role's output only if every changed path is allowed:

- every role may write its own role file;
- a triage role may also write its own `## <section>` of `plan.md` (the heading named by its `plan_section`); the starter `lead` and `engineer` may also write the shared `## Tests` section; the designer may also write under `.ard/<issue#>/design/`;
- a worker may change code in its worktree, but never `.github/`, `.ard/` (other than its report), secret-shaped files, symlinks, binaries or files over 1 MiB, and never more changed lines than `diff_max_lines`.

Any other change is rejected and the job ends `needs-human`. Nobody may change `issue.md`, another role's file or delete `plan.md`.
