package labels

import "slices"

// TriageWaiting reports whether an ard:waiting issue is waiting because a
// triage role ended blocked: a triage request label (ard:pending counts as
// the lead's) has no matching :done. Any other ard:waiting issue is waiting
// at the worker start.
func TriageWaiting(ls []string) bool {
	return len(OutstandingTriage(ls)) > 0 && slices.Contains(ls, Waiting)
}

// OutstandingTriage lists the triage roles that are requested and not done,
// in label order ("lead" for ard:pending), without duplicates.
func OutstandingTriage(ls []string) []string {
	var out []string
	add := func(r string) {
		if !slices.Contains(out, r) && !slices.Contains(ls, Done(StageTriage, r)) {
			out = append(out, r)
		}
	}
	for _, l := range ls {
		if l == Pending {
			add("lead")
			continue
		}
		if p, ok := Parse(l); ok && p.Kind == KindRole && p.Stage == StageTriage && p.State == StateRequest {
			add(p.Role)
		}
	}
	return out
}
