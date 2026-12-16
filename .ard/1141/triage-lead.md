---
role: lead
status: done
attempt: 1
next: [triage:engineer]
worker: engineer
---
The lint scanner reported a staticcheck S1016 simplification in the config renderer, where a sidecar is copied into its YAML form field by field. This is a one-line change in one file with no behaviour change, so only the engineer needs to plan it.

## Routing
- triage:engineer: confirm the type conversion (or a justified suppression) in internal/config/render.go, and that the render tests and lint pass.
- worker engineer: one-line code change in internal/config.

## Open issues
- The conversion only compiles while Sidecar and sidecarYAML keep identical field sets, so it ties the two types together. The engineer should decide whether that is acceptable. The roles_repo line next to it uses the same pattern, and the engineer may change it to match.
