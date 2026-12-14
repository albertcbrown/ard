# Plan for #958

## Implementation

### Steps
All edits are in `docs/runbooks/onboard-repo.md`. No code, no `mkdocs.yml` change (the runbook is under `docs/runbooks/`, which is not in the nav; the page is already linked from `docs/proposal.md` lines 462 and 639).

1. Lines 57-61 (section 5): add `tokens_per_day` to the list of per-serve limits (`max_pods`, `budget_usd_per_day`, `tokens_per_day`, `max_budget_usd`). Reason: it is a real key (`internal/config/keys.go`, `internal/config/defaults.go`, `Resolved.TokensPerDay`).
2. Lines 75-78 (the "Token caps" paragraph): replace the false "no token-cap setting" statement. Describe, from the code: `tokens_per_day` in `.ard/config.yaml` is an optional per-role daily default (accepts `40M`, `1.5M`, `500k` or a plain integer, must be greater than 0); a role may set its own under `overrides:` (`internal/config/load.go`, `RoleTokensPerDay`); unset means no token cap; it is enforced at the claim gate (`internal/budget/tokens.go`, `Gate.tokenDenied`) alongside the dollar caps, and like them applies to this `ard serve` alone. Show a small example, and say to divide the subscription's token allowance across the serves' roles. Keep the last sentence about each serve recording a usage limit on its own, after confirming it against `docs/proposal.md` (usage-limit stop, around line 95). Reason: the audit is right here; the proposal line 489 and `internal/config/tokens_test.go` agree. Wording must match #948's description in `configuration.md`; #948 has merged: copy the `tokens_per_day` row in `docs/site/configuration.md` (line 16): enforced at claim, refused when tokens used today reach the cap or the room left is below the role's largest recorded job, running jobs reserve nothing, the count clears at local midnight, and a job reporting no tokens is not counted.
3. Lines 99-102 (the "#54" caveat): the Kubernetes executor is merged (`internal/executor/kube/`, wired in `internal/servecmd/serve.go`; proposal line 657 is ticked). Remove "need #54; until it lands, run the cluster instance in dry-run only". Do not invent cluster instructions beyond what `docs/proposal.md` (Kubernetes-executor details) states. If the worker cannot confirm live agent jobs work in the cluster from the proposal (it mentions the dry-run soak and `--loops scanners,stale,reaper` on spark, line 318), say that Gate 1 soak runs there and keep the claim to what the proposal states, and note it in the PR.
4. Line 9: "after #302" for a fine-grained PAT is also stale if `ARD_GITHUB_TOKEN` is implemented (the runbook itself documents it in sections 1 and 6). Grep for `ARD_GITHUB_TOKEN` in `internal/`; if present, drop "after #302".
5. Lines 104-110 (section 7): `roles_repo` is implemented (`internal/config/source.go`, `internal/configsrc/configsrc.go`; #59 merged as commit 37ec441). Remove "tracked in #59; use this only where it is available". Keep "pin a full commit SHA" only if the code enforces it (check validation in `internal/config/source.go`); otherwise say what the code accepts.
6. In the PR description, say that the audit was right on the token cap, and list for each of the other caveats what the code showed.

### Network inputs
None.

### Test plan
- Docs only; no automated test. Run `make lint test` to confirm nothing else moved (`make test`).
- Manual: every key named in the edited text exists in `internal/config/keys.go`; the example values parse (`tokens_per_day: 40M`, `500k` per `internal/config/tokens_test.go`); no remaining mention of "#54", "#59" or "#302" as pending in the runbook (`grep -n '#54\|#59\|#302' docs/runbooks/onboard-repo.md`).
- If mkdocs is available, `mkdocs build --strict` is unaffected because the file is outside the nav.

### Risk
Low. Docs only, no protected paths touched. The only risk is claiming more than the code shows about live cluster jobs; step 3 limits the text to what the proposal states.

### Size
S. Files touched: `docs/runbooks/onboard-repo.md`.
