---
role: engineer
status: done
attempt: 1
---
Checks the `fmt.Sscanf` error in `blockerRow` in internal/ui/related.go and leaves Number at zero when the name does not parse, keeping today's behaviour. It adds table cases to `TestBlockerRow` for unparseable names. Size S, risk low.

## Open issues
None.
