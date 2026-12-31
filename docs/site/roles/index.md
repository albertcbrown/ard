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
- `role` is the role's name; `attempt` is a number; `next` is an optional list of roles to run next;
- `status` is `done`, `needs-human`, `blocked` or `needs-network`. Only a [worker](workers.md#network) may use `needs-network`, and it must then list what it needs under `network:`. A reviewer's status is `done`, and its result is a `verdict` (see [Reviewers](reviewers.md#verdict-and-findings)).

Some keys belong to one kind of role, and a role file that uses one elsewhere fails the job:

- reviewers: `verdict` and `findings`;
- workers: `fetched` and `network` (see [Workers](workers.md#network));
- the triage engineer: `inputs` and `blocked_by`;
- the triage lead: `worker`.

Anything else in the frontmatter fails the job. The body, after the closing `---`, becomes the comment the controller posts.

## The write allowlist

An agent cannot push or edit GitHub. The controller commits a role's output only if every changed path is allowed:

- every role may write its own role file;
- a triage role may also write its own `## <section>` of `plan.md` (the heading named by its `plan_section`); the starter `lead` and `engineer` may also write the shared `## Tests` section; the designer may also write under `.ard/<issue#>/design/`;
- a worker may change code in its worktree, but never `.github/`, `.ard/` (other than its report), secret-shaped files, symlinks, binaries or files over 1 MiB, and never more changed lines than `diff_max_lines`.

Any other change is rejected and the job ends `needs-human`. Nobody may change `issue.md`, another role's file or delete `plan.md`.
