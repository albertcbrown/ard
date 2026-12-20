# Plan for #1261

## Implementation

### Steps
Docs-only edits under `docs/site/`; the build is unaffected after each step. Check each line against the cited code before editing.

1. `docs/site/configuration.md`, three edits:
   - Line 5: replace "No loop interval may be under `1m`." with a statement that loop intervals have a `1m` minimum except `intervals.mirror` (minimum `5s`, `internal/config/defaults.go`).
   - Line 111: replace "build and deploy files" with the starter's real entries: `.ard/PRODUCT.md`, `.ard/VISION.md`, `.ard/TECH_STACK.md` and the `.golangci.*` files (list in `internal/roles/config.yaml:20-45`; match it exactly).
   - Line 152 (`network` row): default `true`; `false` is enforced for the worker test step under Docker (`internal/config/types.go:178`). Keep wording consistent with `roles/workers.md:15,30` and `security.md:14`.
2. `docs/site/getting-started.md`:
   - Line 59: add the `workflow` and `ARD_BOT_LOGIN` rows to the list of `ard setup` rows (`internal/setupcmd/workflow.go`, `botlogin.go`), and say labels are created only when every policy check is green (`setup.go:90`, `:123`).
   - Line 97: "one triage interval (1 minute by default)". The lead's 15m is its timeout, not the interval.
3. `docs/site/index.md:46`: replace the example `ard:triage:lead:requested` with a label that exists, such as `ard:triage:lead:running` or `ard:triage:lead:done`. Add that the lead's request label is `ard:pending` and request labels carry no state suffix (`internal/labels/labels.go:34`, `:106-116`).
4. `docs/site/labels.md` (lines 7-33): add a note or row that a custom `intake.label` is also created by `ard labels sync` and `ard setup` (`internal/labels/catalogue.go:106-111`).
5. `docs/site/command-center.md`:
   - Line 65: `v` cycles transcript, parsed and raw views (`internal/keymap/keymap.go:117`; match `keys.md:113`).
   - Dashboard section (lines 44-51): add a bullet for `]` / `[`, which raise or lower today's spend cap by $10 (`keymap.go:101-102`). Note that in the Master-detail view the same keys switch tab.
6. `docs/site/troubleshooting.md`: line 45 "Schedule view" becomes "Timeline view (4)"; lines 7-9 say `ard serve` and `ard config check` refuse to start with "git X is too old: ard needs git 2.47.0 or newer" (`internal/gitx/version.go:66-73`).
7. `docs/site/kubernetes.md:93`: remove the "tracked in #54" reference (closed); keep the limit list.
8. Run `make docs-check` (mkdocs strict build + `go test ./internal/docscheck/...`). Fix any broken anchors or links.

### Network inputs
None.

### Test plan
- No new code tests. `make docs-check` must pass (strict mkdocs build and docscheck).
- Manual: re-grep each corrected claim against the cited code symbol. Confirm no stale text remains: `grep -rn "ard:triage:lead:requested\|Schedule view\|tracked in #54" docs/site`.
- Edge case: keep the existing heading anchors, since other pages link to them.

### Risk
Low. Prose only, with no code, no protected paths and no public interfaces. A merge conflict is possible with open #1256 (configuration.md, kubernetes.md), #1262 (configuration.md) and #1254 (command-center.md); whichever merges second rebases.

### Size
S to M (about 40 to 70 changed lines). Files: docs/site/configuration.md, getting-started.md, index.md, labels.md, command-center.md, troubleshooting.md, kubernetes.md.
