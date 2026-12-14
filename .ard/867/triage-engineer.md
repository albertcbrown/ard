---
role: engineer
status: done
attempt: 1
---
Plans moving the global, dashboard and calm key handlers in internal/ui onto actions from the internal/keymap registry, with the loaded map passed from serve into the UI model. It adds remap tests and keeps all goldens unchanged. Size M to L, risk medium.

## Open issues
- The registry is in internal/keymap, not internal/ui/keymap.go; the plan uses the real location.
- The merged config is not yet passed to the UI: the plan wires `Resolved.Keyboard` through `runWithUI`, which changes that function's signature and its test fakes.
- The #795 rule that `enter` cancels y/N prompts differs from today's quit and unpause prompts, which accept `enter`. Existing tests will need updating; a maintainer may want to confirm.
- keys.go is shared with #868, #869 and #870; arms for other screens are left on literals for those issues.
- header.go appears to have no key handlers, so it may stay untouched.
