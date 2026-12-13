package pool

import (
	"sort"
	"time"
)

// Stats is a point-in-time snapshot; the maps are fresh copies.
type Stats struct {
	Max, Held, Free int
	HeldBy          map[Class]int
	// WaitingBy counts live, ungranted demand across all loops.
	WaitingBy map[Class]int
	// OldestWait is now minus the earliest first-denied time in each class.
	OldestWait map[Class]time.Duration
	// RefusedBy lists recent limited and budget refusals per class. These
	// candidates reserve no demand, so they are not in WaitingBy.
	RefusedBy map[Class][]Refusal
	// WaitingRoles breaks WaitingBy down by role, sorted by class then role.
	WaitingRoles []RoleWait
}

// RoleWait is the live slot demand of one role.
type RoleWait struct {
	Class  Class
	Role   string
	Count  int
	Oldest time.Duration
	// Items are the waiting candidates in start order: priority, then oldest.
	Items []WaitItem
}

// WaitItem is one waiting candidate. Since is when it was first denied a
// slot, or when it became eligible when that is unknown.
type WaitItem struct {
	Number   int
	Since    time.Time
	Priority int
}

func waitItems(cs []Candidate, since map[int]time.Time) []WaitItem {
	sort.Slice(cs, func(i, j int) bool { return less(cs[i], cs[j]) })
	out := make([]WaitItem, 0, len(cs))
	for _, c := range cs {
		t := c.Since
		if f, ok := since[c.Number]; ok {
			t = f
		}
		out = append(out, WaitItem{Number: c.Number, Since: t, Priority: c.Priority})
	}
	return out
}

// Stats returns a snapshot of the pool.
func (p *Pool) Stats() Stats {
	p.mu.Lock()
	defer p.mu.Unlock()
	now := p.now()
	st := Stats{
		Max:        p.max,
		Held:       len(p.held),
		Free:       max(0, p.max-len(p.held)),
		HeldBy:     map[Class]int{},
		WaitingBy:  map[Class]int{},
		OldestWait: map[Class]time.Duration{},
		RefusedBy:  map[Class][]Refusal{},
	}
	st.WaitingRoles = p.waitingRolesLocked(now)
	for c, rs := range p.refusalsLocked(now) {
		st.RefusedBy[c] = rs
	}
	for _, s := range p.held {
		st.HeldBy[s.cand.Class]++
	}
	for c, n := range p.waitingLocked(now) {
		st.WaitingBy[c] = n.count
		st.OldestWait[c] = n.oldest
	}
	return st
}

// refusalTTL is how long a limited or budget refusal is reported after the
// candidate was last refused. Loops offer every tick, so a live refusal is
// refreshed well inside it.
const refusalTTL = 2 * time.Minute

// Refusal aggregates the live limited or budget refusals of one role. Such a
// candidate takes no slot and reserves no demand; this is for display only
// and never feeds a grant decision.
type Refusal struct {
	Role   string
	Reason Verdict // DeniedLimited, DeniedBudget or DeniedDisk
	Count  int     // distinct candidates refused
	Since  time.Time
	Items  []WaitItem // in start order
}

type refusalKey struct {
	cand    string
	verdict Verdict
}

type refusal struct {
	class        Class
	role         string
	cand         Candidate
	first, taken time.Time
}

// noteRefusalLocked records that c was refused for v at now.
func (p *Pool) noteRefusalLocked(c Candidate, v Verdict, now time.Time) {
	k := refusalKey{c.Key(), v}
	if r := p.refused[k]; r != nil {
		r.taken = now
		return
	}
	p.refused[k] = &refusal{class: c.Class, role: c.Role, cand: c, first: now, taken: now}
}

// refusalsLocked returns the live refusals per class, sorted by role then reason.
func (p *Pool) refusalsLocked(now time.Time) map[Class][]Refusal {
	type agg struct {
		class Class
		role  string
		v     Verdict
	}
	got := map[agg]*Refusal{}
	cands := map[agg][]Candidate{}
	firsts := map[agg]map[int]time.Time{}
	for k, r := range p.refused {
		if now.Sub(r.taken) >= refusalTTL {
			continue
		}
		a := agg{r.class, r.role, k.verdict}
		g := got[a]
		if g == nil {
			g = &Refusal{Role: r.role, Reason: k.verdict, Since: r.first}
			got[a] = g
		}
		g.Count++
		if r.first.Before(g.Since) {
			g.Since = r.first
		}
		cands[a] = append(cands[a], r.cand)
		if firsts[a] == nil {
			firsts[a] = map[int]time.Time{}
		}
		firsts[a][r.cand.Number] = r.first
	}
	out := map[Class][]Refusal{}
	for a, g := range got {
		g.Items = waitItems(cands[a], firsts[a])
		out[a.class] = append(out[a.class], *g)
	}
	for _, rs := range out {
		sort.Slice(rs, func(i, j int) bool {
			if rs[i].Role != rs[j].Role {
				return rs[i].Role < rs[j].Role
			}
			return rs[i].Reason < rs[j].Reason
		})
	}
	return out
}

// HeldInfo describes one held slot.
type HeldInfo struct {
	Key       string
	Candidate Candidate
	JobID     string
	GrantedAt time.Time
	Adopted   bool
}

// HeldSlots lists the held slots, sorted by grant time then key.
func (p *Pool) HeldSlots() []HeldInfo {
	p.mu.Lock()
	defer p.mu.Unlock()
	out := make([]HeldInfo, 0, len(p.held))
	for k, s := range p.held {
		out = append(out, HeldInfo{Key: k, Candidate: s.cand, JobID: s.jobID, GrantedAt: s.grantedAt, Adopted: s.adopted})
	}
	sort.Slice(out, func(i, j int) bool {
		if !out[i].GrantedAt.Equal(out[j].GrantedAt) {
			return out[i].GrantedAt.Before(out[j].GrantedAt)
		}
		return out[i].Key < out[j].Key
	})
	return out
}

func (p *Pool) waitingRolesLocked(now time.Time) []RoleWait {
	type rk struct {
		c    Class
		role string
	}
	got := map[rk]*RoleWait{}
	cands := map[rk][]Candidate{}
	firsts := map[rk]map[int]time.Time{}
	seen := map[string]bool{}
	for _, d := range p.demand {
		if !now.Before(d.expires) {
			continue
		}
		for k, c := range d.cands {
			g := got[rk{c.Class, c.Role}]
			if g == nil {
				g = &RoleWait{Class: c.Class, Role: c.Role}
				got[rk{c.Class, c.Role}] = g
			}
			g.Count++
			if t, ok := p.firstDenied[k]; ok {
				g.Oldest = max(g.Oldest, now.Sub(t))
				if firsts[rk{c.Class, c.Role}] == nil {
					firsts[rk{c.Class, c.Role}] = map[int]time.Time{}
				}
				firsts[rk{c.Class, c.Role}][c.Number] = t
			}
			if !seen[k] {
				seen[k] = true
				cands[rk{c.Class, c.Role}] = append(cands[rk{c.Class, c.Role}], c)
			}
		}
	}
	out := make([]RoleWait, 0, len(got))
	for k, g := range got {
		g.Items = waitItems(cands[k], firsts[k])
		out = append(out, *g)
	}
	sort.Slice(out, func(i, j int) bool {
		if out[i].Class != out[j].Class {
			return out[i].Class < out[j].Class
		}
		return out[i].Role < out[j].Role
	})
	return out
}
