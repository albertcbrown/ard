package snapshot

import (
	"testing"
	"time"
)

func TestRelatedCacheTTL(t *testing.T) {
	c := NewRelatedCache()
	t0 := time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC)
	c.Put(1, Related{PR: 7}, t0)
	if r, ok := c.Get(1, t0.Add(relatedTTL-time.Second)); !ok || r.PR != 7 {
		t.Fatalf("hit = %v %+v", ok, r)
	}
	if _, ok := c.Get(1, t0.Add(relatedTTL)); ok {
		t.Fatal("expired entry returned")
	}
	if _, ok := c.Get(2, t0); ok {
		t.Fatal("unknown entry returned")
	}
}

func TestRelatedCacheCap(t *testing.T) {
	c := NewRelatedCache()
	t0 := time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC)
	for i := 1; i <= relatedCap+5; i++ {
		c.Put(i, Related{}, t0.Add(time.Duration(i)*time.Second))
	}
	now := t0.Add(time.Minute)
	if _, ok := c.Get(1, now); ok {
		t.Fatal("oldest kept")
	}
	if _, ok := c.Get(relatedCap+5, now); !ok {
		t.Fatal("newest dropped")
	}
	if len(c.m) != relatedCap {
		t.Fatalf("len = %d", len(c.m))
	}
}

func TestSortRelatedOpenFirst(t *testing.T) {
	rs := []RelatedIssue{{Number: 1, State: "closed"}, {Number: 9, State: "open"}, {Number: 3, State: "open"}}
	SortRelated(rs)
	if rs[0].Number != 3 || rs[1].Number != 9 || rs[2].Number != 1 {
		t.Fatalf("order = %+v", rs)
	}
}
