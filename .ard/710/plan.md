# Plan for #710

## Implementation

### Steps
1. `internal/reviewfix/loop.go`, `mergeIncludes` (about line 389): change the signature to `mergeIncludes(ctx, base, head string, issue int) (bool, error)` and update the one caller (about line 343, pass `n`). Keep `base == head` returning false. Reason: the head may be a close-out commit on top of the merge.
2. Same function: walk the first-parent path from `head` back toward `base` using the existing `Git.Parents` (no new git method needed). At each commit `cur`: if `cur == base` stop with no merge; if it has 2+ parents and `IsAncestor(base, cur)`, it is a candidate; otherwise continue with `ps[0]`; no parents means no merge. Cap the walk (new const, e.g. 64 steps) and return false at the cap, so a long history cannot loop.
3. For the candidate merge `m`: fetch main into `mainCheckRef` as today and require `IsAncestor(ps[1], mainCheckRef)`. If it fails, keep walking (a non-main merge does not resolve the conflict). Fetch once, lazily, and keep the existing "fetch main:" error wrap.
4. When `m != head`, require that the commits after the merge touch only `.ard/<issue>/`: `CodeChanged(ctx, d.RepoDir, m, head, fmt.Sprintf(".ard/%d/", issue))` (existing Git method) must return no paths. If it returns any, return false (a later code commit is not covered by the merge alone; see Open issues in the role file).
5. Update the doc comment of `mergeIncludes` to describe the first-parent search and the .ard/<n>/ rule.
6. Tests: see Test plan. The `stubGit` in `internal/reviewfix/harness_test.go` returns a fixed `parents` and `ancestor`; extend it (test-only) with an optional per-rev parents map (e.g. new field `parentsOf map[string][]string`, used when set) so a multi-commit walk can be expressed.

### Network inputs
None.

### Test plan
Test command: `make lint test` (focused: `go test ./internal/reviewfix/...`).
- `TestMergeIncludesSecondParentOnMain` in `internal/reviewfix/loop_test.go`: update calls for the new `issue` argument; existing cases unchanged.
- New case "merge then .ard/<n>/-only commit": head `c` (parent `m`), `m` has parents `{h1, x2}`, `changed` empty; want true.
- New case "merge then code commit": same graph, `changed = ["internal/x.go"]`; want false.
- New case "no merge": chain `c -> b -> h1`, all one parent; want false.
- New case "merge whose second parent is not on main, then close-out commit": want false.
- New case "merge not descended from base": want false.
- Landing-level: in `conflictLanding` style, a head that is a close-out commit on top of a merge gives phases `requested,applied`; the existing "plain commit on top" case still gives `requested,capped`.
- Failure: fetch error and Parents/CodeChanged errors are returned wrapped.

### Risk
Low. Internal to the review fix loop, no public interface, migration or concurrency change. No protected paths touched. The change relaxes a cap condition, so the tests must pin the "no merge" and "code after merge" cases.

### Size
S to M: about 60 to 100 changed lines. Files: `internal/reviewfix/loop.go`, `internal/reviewfix/loop_test.go`, `internal/reviewfix/harness_test.go`.
