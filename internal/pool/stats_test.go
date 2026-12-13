package pool

import (
	"testing"
	"time"
)

func TestWaitingItemsOrder(t *testing.T) {
	p, _ := newPool(1, Held{Candidate: cand(ClassWorker, "other", 1, 0)})
	a, b, c := cand(ClassWorker, "r", 10, 5), cand(ClassWorker, "r", 11, 1), cand(ClassWorker, "r", 12, 9)
	c.Priority = 1
	a.Priority, b.Priority = 2, 2
	p.Offer("l", time.Hour, []Candidate{a, b, c})
	st := p.Stats()
	if len(st.WaitingRoles) != 1 {
		t.Fatalf("roles = %+v", st.WaitingRoles)
	}
	var got []int
	for _, it := range st.WaitingRoles[0].Items {
		got = append(got, it.Number)
	}
	if len(got) != 3 || got[0] != 12 || got[1] != 11 || got[2] != 10 {
		t.Errorf("order = %v, want [12 11 10]", got)
	}
	if st.WaitingRoles[0].Count != 3 {
		t.Errorf("count = %d", st.WaitingRoles[0].Count)
	}
}
