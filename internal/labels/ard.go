package labels

import "strings"

// HasArd reports whether any label starts with "ard:", case-insensitively.
// It is the one rule for "this issue is ard's".
func HasArd(ls []string) bool {
	for _, l := range ls {
		if len(l) >= len(Prefix) && strings.EqualFold(l[:len(Prefix)], Prefix) {
			return true
		}
	}
	return false
}

// Workable reports whether ard can pick the issue up, from labels alone: none
// of ard:hold, ard:needs-human, ard:executor:failed, and ard:pending or a role
// request label whose running and done labels are absent. A worker request
// also needs ard:approved when requireApproval is set. An issue with a job
// running counts as workable. It does not repeat the intake admission re-check.
func Workable(ls []string, requireApproval, running bool) bool {
	has := func(name string) bool {
		for _, l := range ls {
			if strings.EqualFold(l, name) {
				return true
			}
		}
		return false
	}
	if has(Hold) || has(NeedsHuman) || has(ExecutorFailed) {
		return false
	}
	if running || has(Pending) {
		return true
	}
	for _, l := range ls {
		p, ok := Parse(l)
		if !ok || p.Kind != KindRole || p.State != StateRequest {
			continue
		}
		if has(Running(p.Stage, p.Role)) || has(Done(p.Stage, p.Role)) {
			continue
		}
		if p.Stage == StageWorker && requireApproval && !has(Approved) {
			continue
		}
		return true
	}
	return false
}
