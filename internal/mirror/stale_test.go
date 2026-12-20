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

func TestStaleAfter(t *testing.T) {
	for _, c := range []struct{ in, want time.Duration }{
		{30 * time.Second, 90 * time.Second},
		{10 * time.Second, 30 * time.Second},
		{0, 0},
	} {
		if got := StaleAfter(c.in); got != c.want {
			t.Errorf("StaleAfter(%v)=%v want %v", c.in, got, c.want)
		}
	}
}

func TestStalenessLastPoll(t *testing.T) {
	m := New(nil)
	s := NewStaleness(m, t0, func() time.Time { return t0 })
	if got := s.LastPoll(); !got.Equal(t0) {
		t.Fatalf("no poll: %v", got)
	}
	m.MarkPoll(t0.Add(-time.Hour))
	if got := s.LastPoll(); !got.Equal(t0) {
		t.Fatalf("poll before start: %v", got)
	}
	m.MarkPoll(t0.Add(time.Minute))
	if got := s.LastPoll(); !got.Equal(t0.Add(time.Minute)) {
		t.Fatalf("poll after start: %v", got)
	}
}
