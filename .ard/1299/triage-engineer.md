---
role: engineer
status: done
attempt: 1
---
Adds an `approval:` policy to the configuration and has the triage gate auto-approve plans within the size, risk and area limits. It records the decision as a gate event, which the worker admission check accepts, and keeps the `require_approval` alias. Size L, risk medium because it changes the approval gate.

## Open issues
- The gate needs size, risk and touched paths. The plan adds new optional engineer-only keys to the role file, stored in the close-out record, and treats missing values as "needs a human".
- The live engineer prompt under `.ard/triage/` is protected, so a maintainer must copy the starter prompt change in a separate pull request. Until then `auto` mode holds every plan.
- Some details need checking during the work: the exact store query for the gate event, and the protected-path matcher to reuse.
- The lead noted a conflict with `.ard/VISION.md` (widen on evidence); a maintainer should confirm that widening is wanted now.
