package mirror

import (
	"testing"
	"time"
)

func TestStaleness(t *testing.T) {
	now := t0
	m := New(nil)
	s := NewStaleness(m, t0, func() time.Time { return now })
	iv := 30 * time.Second

	now = t0.Add(89 * time.Second) // start grace
	if st, ch := s.Check(iv); st || ch {
		t.Fatalf("89s: stale=%v changed=%v", st, ch)
	}
	now = t0.Add(91 * time.Second)
	if st, ch := s.Check(iv); !st || !ch {
		t.Fatalf("91s: stale=%v changed=%v", st, ch)
	}
	if st, ch := s.Check(iv); !st || ch { // transition reported once
		t.Fatalf("repeat: stale=%v changed=%v", st, ch)
	}
	m.MarkPoll(now)
	if st, ch := s.Check(iv); st || !ch {
		t.Fatalf("after poll: stale=%v changed=%v", st, ch)
	}
	now = now.Add(89 * time.Second)
	if st, _ := s.Check(iv); st {
		t.Fatal("89s after poll must be fresh")
	}
	now = now.Add(2 * time.Second)
	if st, _ := s.Check(iv); !st {
		t.Fatal("91s after poll must be stale")
	}
	if st, _ := s.Check(0); st {
		t.Fatal("unknown interval is never stale")
	}
}
