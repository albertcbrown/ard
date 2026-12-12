package state

import (
	"reflect"
	"testing"
)

func TestDepsRemovalSticks(t *testing.T) {
	ctx := tctx(t)
	s := newStore(t)
	d := Dep{Issue: 2, Blocker: 1, Kind: "overlap", Why: "same file"}
	if err := s.RecordDepAdded(ctx, d); err != nil {
		t.Fatal(err)
	}
	d.State = DepAdded
	got, err := s.DepsOf(ctx, 2)
	if err != nil || !reflect.DeepEqual(got, []Dep{d}) {
		t.Fatalf("got %+v %v", got, err)
	}
	if err := s.MarkDepRemoved(ctx, 2, 1); err != nil {
		t.Fatal(err)
	}
	if err := s.RecordDepAdded(ctx, d); err != nil {
		t.Fatal(err)
	}
	got, _ = s.DepsOf(ctx, 2)
	if len(got) != 1 || got[0].State != DepRemoved {
		t.Fatalf("a removed pair was re-added: %+v", got)
	}
}

func TestDepComment(t *testing.T) {
	ctx := tctx(t)
	s := newStore(t)
	if _, ok, err := s.DepComment(ctx, 2); ok || err != nil {
		t.Fatalf("empty = %v, %v", ok, err)
	}
	if err := s.PutDepComment(ctx, 2, "a"); err != nil {
		t.Fatal(err)
	}
	if err := s.PutDepComment(ctx, 2, "b"); err != nil {
		t.Fatal(err)
	}
	if b, ok, err := s.DepComment(ctx, 2); b != "b" || !ok || err != nil {
		t.Fatalf("got %q %v %v", b, ok, err)
	}
}
