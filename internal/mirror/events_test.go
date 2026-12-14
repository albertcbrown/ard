package mirror

import (
	"reflect"
	"testing"
	"time"

	"github.com/albertcbrown/ard/internal/github"
)

func loadedMirror(t *testing.T) (*Mirror, *[]Event) {
	t.Helper()
	m := New(func() time.Time { return t0 })
	m.Apply([]github.Issue{{Number: 1, State: github.StateOpen, Labels: []string{"ard:waiting", "ard:needs-human"}, UpdatedAt: t0}}, t0)
	m.MarkLoaded()
	var got []Event
	m.Subscribe(func(e Event) { got = append(got, e) })
	return m, &got
}

func TestEventsLabelsAddedRemoved(t *testing.T) {
	m, got := loadedMirror(t)
	m.Apply([]github.Issue{{Number: 1, State: github.StateOpen, Labels: []string{"ard:waiting", "ard:approved"}, UpdatedAt: t0.Add(time.Minute)}}, t0)
	want := []Event{{Number: 1, Kind: KindLabels, Added: []string{"ard:approved"}, Removed: []string{"ard:needs-human"}}}
	if !reflect.DeepEqual(*got, want) {
		t.Fatalf("events = %+v, want %+v", *got, want)
	}
}

func TestEventsWriteThroughThenPollNoDuplicate(t *testing.T) {
	m, got := loadedMirror(t)
	m.AddLabels(1, "ard:approved")
	if len(*got) != 1 || (*got)[0].Added[0] != "ard:approved" {
		t.Fatalf("events = %+v", *got)
	}
	m.Apply([]github.Issue{{Number: 1, State: github.StateOpen, Labels: []string{"ard:waiting", "ard:needs-human", "ard:approved"}, UpdatedAt: t0.Add(time.Minute)}}, t0)
	if len(*got) != 1 {
		t.Fatalf("poll repeated the event: %+v", *got)
	}
}

func TestEventsStateClosed(t *testing.T) {
	m, got := loadedMirror(t)
	m.SetState(1, "closed", "completed", time.Time{})
	if len(*got) != 1 || (*got)[0].Kind != KindState || (*got)[0].State != "closed" || (*got)[0].Reason != "completed" {
		t.Fatalf("events = %+v", *got)
	}
}

func TestEventsBlocker(t *testing.T) {
	m, got := loadedMirror(t)
	m.AddBlocker(1, Edge{Number: 2})
	m.AddBlocker(1, Edge{Number: 2}) // same edge: nothing
	if len(*got) != 1 || (*got)[0].Kind != KindBlocker {
		t.Fatalf("events = %+v", *got)
	}
}

func TestEventsNoneBeforeLoaded(t *testing.T) {
	m := New(nil)
	n := 0
	m.Subscribe(func(Event) { n++ })
	m.Apply([]github.Issue{{Number: 1, State: github.StateOpen, UpdatedAt: t0}}, t0)
	m.AddLabels(1, "x")
	if n != 0 {
		t.Fatalf("%d events before load", n)
	}
}

func TestEventsNoChange(t *testing.T) {
	m, got := loadedMirror(t)
	m.AddLabels(1, "ard:waiting")
	m.RemoveLabel(1, "absent")
	m.SetState(1, "open", "", time.Time{})
	m.SetBlockers(1, nil)
	if len(*got) != 0 {
		t.Fatalf("events = %+v", *got)
	}
}

func TestEventsNewItem(t *testing.T) {
	m, got := loadedMirror(t)
	m.Apply([]github.Issue{{Number: 2, State: github.StateOpen, Labels: []string{"ard:approved"}, UpdatedAt: t0}}, t0)
	if len(*got) != 1 || (*got)[0].Kind != KindNew {
		t.Fatalf("events = %+v", *got)
	}
}

func TestSubscriberRunsOutsideLock(t *testing.T) {
	m, _ := loadedMirror(t)
	done := make(chan struct{})
	m.Subscribe(func(e Event) {
		if _, ok := m.Get(e.Number); !ok {
			t.Error("item missing")
		}
		m.Open()
	})
	go func() { m.AddLabels(1, "x"); close(done) }()
	select {
	case <-done:
	case <-time.After(2 * time.Second):
		t.Fatal("deadlock")
	}
}
