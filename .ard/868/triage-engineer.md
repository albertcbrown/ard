---
role: engineer
status: done
attempt: 1
---
Moves the agents view, master-detail and log-tab key handlers onto actions from the keymap registry. It adds a `WithKeyMap` wiring point on the UI model and remap tests. Size M, risk medium.

## Open issues
- internal/ui does not use the keymap yet. The plan adds `WithKeyMap` and the lookup helper here. If #867, #869 or #870 lands first, the worker should reuse its wiring instead of adding a second copy.
- Most of the `case "<key>"` arms for views 3 and 4 live in `handleKey` in keys.go, not in masterdetail.go (which has none). The plan covers only the view 2, 3 and 4 arms there and leaves the rest to the sibling issues, so keys.go will conflict if they run at the same time.
- The shared y/N prompt branches are left unchanged in this stage.
