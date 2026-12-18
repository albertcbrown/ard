# Plan for #1141

## Implementation

### Steps
1. `internal/config/render.go` line 187: replace `sidecarYAML{Repo: sc.Repo, Ref: sc.Ref}` with `sidecarYAML(sc)`. Fixes staticcheck S1016. Conversion is legal because the field names and types match (struct tags are ignored in conversions).
2. `internal/config/render.go` line 190: replace `&sidecarYAML{Repo: r.RolesRepo.Repo, Ref: r.RolesRepo.Ref}` with `y := sidecarYAML(*r.RolesRepo); out.RolesRepo = &y`, for consistency (same pattern; S1016 may flag it too).
3. Add a short comment above `type sidecarYAML` (line 95) saying its fields must stay identical to `Sidecar` in `internal/config/types.go`, because render.go converts between them. If the sets diverge, the compiler fails, which is the intended guard.

### Network inputs
None.

### Test plan
- Existing render/round-trip tests in `internal/config` (render_test.go or equivalent): rendered YAML for sidecars and roles_repo is unchanged. Run `go test ./internal/config/...`, then `make lint test`.
- Edge: nil `RolesRepo` stays omitted; empty `Ref` on roles_repo renders as before.
- No new tests needed (pure refactor); if no existing test covers a sidecar render, add one table case with a sidecar and a roles_repo.

### Risk
Low. No behaviour change. The conversion couples `Sidecar` and `sidecarYAML` field sets, but the compiler enforces it. No protected paths touched.

### Size
S. Files: internal/config/render.go.
