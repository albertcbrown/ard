# Plan for #1230

## Implementation

### Steps

1. `internal/closeout/worker.go`: add `MainTip string \`json:",omitempty"\`` to `WorkerResult` (new field). It is the main tip a conflict round merged ("" otherwise). `WorkerResult` is persisted inside the close-out `Record`, so `Resume` sees the same tip. Add it to the older-records-decode-as-zero note in `internal/closeout/closeout.go` (the comment near `RecordVersion`, line ~25); no version bump (additive, omitempty).
2. `internal/worker/run.go`, `(*job).finish` (line ~1096): in the `if w != nil` block also set `w.MainTip = jb.mainTip`. `jb.mainTip` is already set from `cround.mainTip` for both the agent round (line ~193) and the clean-merge round (~197); it comes only from the controller's own fetch, never from agent text.
3. `internal/closeout/prepare.go`, `collect`: after `d.Changed(ctx, j.Worktree, j.BaseSHA, dir)`, when `j.Worker != nil && j.Worker.MainTip != ""` (validate with `gitref.IsSHA` / the repo's existing SHA check; otherwise ignore it), drop a change whose content equals its content at the main tip:
   - non-deleted: `d.BaseFile(ctx, j.Worktree, tip, c.Path, maxFileBytes)` returns `ok` and bytes equal to the worktree file (read as `collect` already does, after the regular-file and size checks);
   - deleted: `BaseFile` returns `ok == false`.
   A `BaseFile` error is returned wrapped (fail closed), except a context error. Skipped paths are not candidates, so `checkWrites` never sees them. Count them and log `d.log().Info("closeout.main_paths_skipped", "job", j.ID, "count", n)` once when n > 0. Everything else (a path that differs from main, including a real edit to plan.md, costs, logs) stays a candidate and is judged exactly as today by `checkWrites` in `internal/closeout/allow.go` (plan.md keeps `checkPlan` against `j.BaseSHA`). No change to `allow.go` is needed. Note the guard only lists paths under `.ard/<n>/` (the `dir` pathspec), so "another protected path" in the issue means other role-owned files under that directory (e.g. another role's `<stage>-<role>.md`, `design/`).
   - Role file: the skip must not hide the role file. If the role file equals main's, `collect` would drop it and `Prepare` falls to `rewritten`, which requires it to be in `j.Scrubbed`; that is unchanged behaviour, but do not skip `rolePath` (pass `rolePath` into the filter or exclude it), so the worker's own role file is always judged as today.
4. `docs/proposal.md`: in the conflict-round paragraph (line ~384, "In it the controller fetches `main` itself…") add one or two sentences: in a conflict round close-out's write guard still lists changes against the job's base, but drops a path under `.ard/<n>/` whose content equals its content at the merged main tip (recorded on the worker result as `MainTip`); a path that differs from main is judged as in any round; logged as `closeout.main_paths_skipped`. Also mention it where the write guard is described if a separate paragraph exists (grep "allowlist"/"write not allowed"). Issues 1226, 1228 and 1229 also edit this file, so expect a textual merge conflict; keep the edit to those sentences.
5. Tests (see Test plan).

### Network inputs

None.

### Test plan

Command: `go test ./internal/closeout ./internal/worker` then `make lint test`.

`internal/closeout` (new table test, e.g. `TestPrepareConflictRoundMainPaths` in `prepare_allow_test.go`, using the existing fake `Deps.Changed` / `BaseFile` helpers there; the fake `BaseFile` must answer by rev so BaseSHA and tip differ):
- conflict round, worktree has `.ard/<n>/costs/x.json`, `.ard/<n>/logs`-free `plan.md`, and another role's file, all equal to main tip, plus the worker's own role file: outcome done; `closeout.main_paths_skipped` logged with count; no `write_denied`.
- same job, one of those files (plan.md, then a costs file) differs from both base and main tip: denied with "not writable" (costs) / the `checkPlan` reason (plan.md); skipped count excludes it.
- deleted path that is absent at main tip: skipped; deleted path present at main tip: denied.
- non-conflict job (`Worker.MainTip == ""`) with the same files: denied exactly as before.
- malformed `MainTip` (not a SHA): ignored, files denied.
- `BaseFile` error at tip: Prepare returns an error (fail closed).
- Resume: a record stored with `MainTip` and resumed gives the same result (extend an existing resume test or assert JSON round trip of `WorkerResult`).

`internal/worker` (extend `conflict_round_test.go` / `execjob_test.go` using `conflictSetup`): after main edits `.ard/<n>/plan.md` and an `.ard/<n>/costs/*.json` while the PR branch is open, a conflict round with a fake agent that resolves the conflict and writes only its role file ends `done` and the `FinishOptions.Worker.MainTip` equals the fetched tip; a variant where the fake agent also edits `.ard/<n>/plan.md` stays `needs-human`.

Edge cases: main edited a file and the worker kept main's version; main unchanged since base (nothing skipped, no log); more than `maxFiles` main-only paths no longer trips the "changed files, max" limit (add a case).

### Risk

Medium. Security-relevant: it relaxes the guard that decides what a worker may write, so a bug could let a worker write a protected path. Mitigations: the tip comes only from the controller's own fetch, a path is skipped only on byte equality with main (a real write that differs is still judged), and read errors fail closed. No protected path (`merge.protected_paths`), migration or concurrency change; the record gets one additive optional field.

### Size

M (about 150 to 250 changed lines including tests). Files: `internal/closeout/worker.go`, `internal/closeout/closeout.go` (comment), `internal/closeout/prepare.go`, `internal/closeout/prepare_allow_test.go`, `internal/worker/run.go`, `internal/worker/conflict_round_test.go` (or `execjob_test.go`), `docs/proposal.md`.
