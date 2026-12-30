---
role: architect
status: done
attempt: 1
---
Adds `.ard/agents/main/` as a persona tree that is loaded, validated and shipped in the starter, without making it a new role kind. The section fixes the loading rules, the allowed override keys, the starter content and the affected modules, and says no ADR is needed. The worker diff guard already rejects this path, so it only needs a test.

## Open issues
- The design for the parent issue 1388 says the operator has no `overrides` entry, while this issue asks for `agents/main` to parse. The section follows this issue and allows only model, timeout and the two budget keys. Whoever plans 1396 needs to say how these relate to the proposed `operator` config block.
- The text of issue 1383 was not among the inputs, so the persona is specified from the parent design. A maintainer should check the starter prompt against 1383 in review.
- After merge, a maintainer adds `.ard/agents/main/` to this repository and `.ard/agents/` to its protected paths. Until the second is done, a change to the persona can merge without the protected-path gate. Existing repositories need the same step.
- Upgrade ard before adding an `agents/main` override, because an older binary rejects the key and fails to load the config.
