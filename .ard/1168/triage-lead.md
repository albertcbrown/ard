---
role: lead
status: done
attempt: 1
next: [triage:engineer]
worker: engineer
---
The missing-tests scanner reports that the exported NewKeyMapAll in the keymap package has no test that calls it by name, though other tests already run all of its statements. The fix is a unit test in the existing keymap_test.go with no change to production code, so only the engineer needs to plan it.

## Routing
- triage:engineer: list the cases to cover (valid overrides, an override that fails while building the map, overrides that fail validation with several errors) and the test command.
- worker engineer: add the test to internal/keymap/keymap_test.go.

## Open issues
None.
