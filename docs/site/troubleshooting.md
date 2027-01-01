# Troubleshooting

## Pushes are rejected with GH013

The ruleset on `main` is rejecting ard's commit. Add the GitHub App to the ruleset's bypass list (see [Getting started](getting-started.md)).

## ard complains that git is too old

ard needs git 2.47.0 or newer. `ard serve` and `ard config check` refuse to start with "git X is too old: ard needs git 2.47.0 or newer". Upgrade git and restart.

## An issue has `ard:executor:failed`

A job died or ran over time. Check the cause in the issue comment and the log under `.ard/<issue#>/logs/`, fix what it names (see [Operations](operations.md)) and remove the label to retry.

## An issue has `ard:needs-human`

An agent or a gate stopped (all labels are in [Labels and issue states](labels.md)). Read the last comment. Common reasons: no plan on `main`, an invalid or incomplete `## Tests` section (see [Tests section](roles/triage.md#tests-section)), a change over `diff_max_lines` or over twice the size budget of its plan (`over_plan_budget`; see `size_budget` in [Configuration](configuration.md)), or a write outside the allowlist. Fix it, then remove the label.

## An issue has `ard:tests:failed`

The worker could not get `tests` green within `max_test_fixes` rounds. Read the pull request's test output, fix by hand or adjust the plan, and remove the label.

## Nothing happens to my issue

- With the default `label` intake mode, an issue must carry `ard:pending`.
- Check `ard config check` and that `paused` is not true.
- Check for `ard:hold` or `ard:pause`.
- With `require_approval` on, a worker waits for `ard:approved`.
- Run `ard serve --dry-run` and read the log lines.

## The configuration is rejected

`ard config check` names the file and key. Common causes are an unknown key, a duration written in days, or an `intake.label` that is one of ard's own labels.

## A role is skipped: agent_image_required

A role whose Dockerfile builds on `AGENT_IMAGE` (the starter `security-review` does) needs an agent image on the `local` executor. With `ARD_AGENT_IMAGE` unset, `ard config check` fails:

```
.ard/reviewers/security-review/Dockerfile: needs an agent image (FROM uses AGENT_IMAGE), but ARD_AGENT_IMAGE is not set; set it, or remove .ard/reviewers/security-review/
```

`ard serve` keeps running but skips the role: it logs `role.skipped ... reason=agent_image_required` once, and the command center shows `! security-review skipped: needs ARD_AGENT_IMAGE`. A skipped reviewer means pull requests get no review from it.

Fix: set `ARD_AGENT_IMAGE` for `ard serve` and `ard config check` and restart serve, or remove the role directory. A pull request that already has `ard:executor:failed` needs the label removed to retry.

If the build fails with `base name (${AGENT_IMAGE}) should not be blank` while the variable is set, the Dockerfile declares `ARG AGENT_IMAGE` after the first `FROM`. Take the starter update (`U`, or `ard init --pr`; an edited file needs `--replace`), or move the `ARG` above the first `FROM`.

## Labels are missing or stale

Run `ard setup`. It creates and updates labels and reports stale ones, but never deletes them.

## An issue has `ard:waiting`

The issue has an open blocker in GitHub's native Blocked by field. ard adds the label and posts one comment naming the blockers (see [Blocked by](labels.md#blocked-by)). Close or unlink the blocker. The approvals watch (`intervals.approvals`, every minute) removes the label and plans the issue again. The new plan needs a fresh `ard:approved`. A blocker closed as not planned or as a duplicate, or a blocking cycle, gives `ard:needs-human` instead.

## A card says `pending · budget` or `pending · limit`

The work is ready, but the daily budget or a usage limit is holding it. Wait for the window or the budget to reset. The Timeline view (`4`) shows both, and the header shows `limited`. Or raise the cap in the config. A plain `pending 1st` is only a place in line. See [Command center](command-center.md).

## ard serve started paused

When the config on `origin/main` cannot load, `ard serve` starts paused and posts a comment on the status issue with the error in a code block. A failed fetch of `origin/main` pauses it too. Serve tries again every tick and resumes by itself once the config loads. Fix the config on `main` and run `ard config check`. See [Operations](operations.md).

## another ard serve holds the leader lock

The full message is `another ard serve holds the leader lock: pid=<n> host=<h> started=<time>`, or `holder unknown (<path>)`. Only one `ard serve` may run per repository on a host. The lock is a file lock at `~/.ard/locks/<owner>/<repo>.lock`. A `--dry-run` serve takes the same lock as a live one, so it blocks a live serve. The lock goes away with its process, so there is no stale lock to delete. Stop the process the message names. On Kubernetes, run a single pod.

## could not open the browser: <url>

The command center could not start a browser. Copy the URL from the message and open it yourself. See [Issue and job pages](command-center/issue-and-job-pages.md).

## A log shows `no redacted copy yet` or `withheld: not redacted`

Neither is a fault. `no redacted copy yet` appears on a job page: the log is shown only after close-out commits its redacted copy. `withheld: not redacted` appears on a scanner page: the log exists but is not marked redacted. A log that fails the secret scan, in either the raw `.jsonl` or the rendered `.log`, stays withheld: neither file is committed. See [Security](security.md) and [Issue and job pages](command-center/issue-and-job-pages.md).

## ard-init branch already exists

`ard init --pr` and the `U` key push nothing when `ard-init` is already on the remote. With an open pull request the message is `branch ard-init exists: open PR #N <url>`: merge or close that pull request. With none it is `branch ard-init exists with no open PR; merge or delete it`: delete the remote branch (or merge it), then repeat.

## binary older than ard-init.lock

`ard setup --check` and `ard config check` print `binary older than .ard/ard-init.lock (vX); no drift check`, and the command center shows a warning. A newer ard initialised this repository. Upgrade the binary (see [Upgrades](operations.md#upgrades)); do not downgrade the lock.

## A log shows `scanner.failing`

A scanner's last two or more runs ended in `outcome=error`, for example because its image does not build. The log line carries the failure count and the first line of the error; the dashboard shows a warning and the scanner's page shows the details. `scanner.recovered` is logged when it next succeeds. No GitHub issue is opened. Fix the role (try `make roles-build` for image build errors) and the next run clears it.

## A keyboard config error

`ard serve` and `ard config check` fail on an invalid key map, and name the key:

- `keyboard.<screen>.<action>: unknown action`: the action name is wrong. [Keys](keys.md) lists them.
- `keyboard.<screen>: key "<key>" is bound to both <action> and <action>`: give one of the actions another key.
- `.ard/config.local.yaml` may contain only `keyboard:`. Any other top-level key is an error naming the file.

Edit the named key and run `ard config check` again.

## A worker run failed on a malformed `fetched:` entry

When a network item needs files, the worker lists them under `fetched:` in its report. Each entry needs an https URL, a valid date and status, an optional 64-hex `sha256`, a `verified_by` of `none` or an https URL, and a clean `path`. At most 50 are allowed. A malformed entry, or one whose `path` is not a landed file, gets one automatic retry in the same job. If it fails again, or the given `sha256` differs from the landed file, the job ends with the cause `no_process`. Read the cause in the issue comment and under `.ard/<issue#>/logs/`. You cannot fix the agent's file. Remove the failure label to retry, or correct the plan's network inputs first.
