package effects

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/albertcbrown/ard/internal/github"
	"github.com/albertcbrown/ard/internal/github/fake"
	"github.com/albertcbrown/ard/internal/mirror"
)

var mt0 = time.Date(2026, 12, 1, 12, 0, 0, 0, time.UTC)

func mirrorSetup(t *testing.T, hook ChangeHook) (*fake.Fake, *mirror.Mirror, Effects) {
	t.Helper()
	f := fake.New()
	f.SeedIssue(github.Issue{Title: "a", State: github.StateOpen, Labels: []string{"ard:waiting"}})
	f.SeedIssue(github.Issue{Title: "b", State: github.StateClosed, StateReason: github.ReasonCompleted})
	m := mirror.New(func() time.Time { return mt0 })
	m.Apply([]github.Issue{
		{Number: 1, State: github.StateOpen, Labels: []string{"ard:waiting"}, UpdatedAt: mt0},
		{Number: 2, State: github.StateClosed, StateReason: github.ReasonCompleted, UpdatedAt: mt0},
	}, mt0)
	return f, m, WithMirror(NewLive(f, nil, nil), m, hook)
}

func TestMirroredSuccess(t *testing.T) {
	ctx := context.Background()
	var got []Change
	_, m, fx := mirrorSetup(t, func(c Change) { got = append(got, c) })
	closed, completed, open := github.StateClosed, github.ReasonCompleted, github.StateOpen
	steps := []error{
		fx.AddLabels(ctx, 1, "ard:approved"),
		fx.RemoveLabel(ctx, 1, "ard:waiting"),
		fx.UpdateIssue(ctx, 1, github.IssueUpdate{State: &closed, StateReason: &completed}),
		fx.AddBlockedBy(ctx, 1, 2),
	}
	for i, err := range steps {
		if err != nil {
			t.Fatalf("step %d: %v", i, err)
		}
	}
	it, _ := m.Get(1)
	if len(it.Labels) != 1 || it.Labels[0] != "ard:approved" || it.State != "closed" || it.StateReason != "completed" {
		t.Fatalf("item=%+v", it)
	}
	if len(it.BlockedBy) != 1 || it.BlockedBy[0].Number != 2 || it.BlockedBy[0].State != "closed" {
		t.Fatalf("edges=%+v", it.BlockedBy)
	}
	if !it.UpdatedAt.Equal(mt0) {
		t.Fatal("updated_at changed")
	}
	if err := fx.UpdateIssue(ctx, 1, github.IssueUpdate{State: &open}); err != nil {
		t.Fatal(err)
	}
	if it, _ := m.Get(1); it.State != "open" || it.StateReason != "" {
		t.Fatalf("reopen: %+v", it)
	}
	if len(got) != 5 {
		t.Fatalf("hook got %d changes", len(got))
	}
}

func TestMirroredDeleteBlockedBy(t *testing.T) {
	ctx := context.Background()
	calls := 0
	f, m, fx := mirrorSetup(t, func(Change) { calls++ })
	if err := fx.AddBlockedBy(ctx, 1, 2); err != nil {
		t.Fatal(err)
	}
	if err := fx.DeleteBlockedBy(ctx, 1, 2); err != nil {
		t.Fatal(err)
	}
	if it, _ := m.Get(1); len(it.BlockedBy) != 0 || calls != 2 {
		t.Fatalf("edges=%+v calls=%d", it.BlockedBy, calls)
	}
	if err := fx.AddBlockedBy(ctx, 1, 2); err != nil {
		t.Fatal(err)
	}
	boom := errors.New("boom")
	f.FailNext("DeleteBlockedBy", boom)
	if err := fx.DeleteBlockedBy(ctx, 1, 2); !errors.Is(err, boom) {
		t.Fatalf("err=%v", err)
	}
	if it, _ := m.Get(1); len(it.BlockedBy) != 1 {
		t.Fatalf("a failed delete changed the mirror: %+v", it.BlockedBy)
	}
}

func TestMirroredFailureLeavesMirror(t *testing.T) {
	ctx := context.Background()
	calls := 0
	f, m, fx := mirrorSetup(t, func(Change) { calls++ })
	boom := errors.New("boom")
	closed := github.StateClosed
	for _, op := range []string{"AddLabels", "RemoveLabel", "UpdateIssue", "AddBlockedBy"} {
		f.FailNext(op, boom)
	}
	errs := []error{
		fx.AddLabels(ctx, 1, "x"),
		fx.RemoveLabel(ctx, 1, "ard:waiting"),
		fx.UpdateIssue(ctx, 1, github.IssueUpdate{State: &closed}),
		fx.AddBlockedBy(ctx, 1, 2),
	}
	for i, err := range errs {
		if !errors.Is(err, boom) {
			t.Fatalf("op %d err=%v", i, err)
		}
	}
	it, _ := m.Get(1)
	if len(it.Labels) != 1 || it.Labels[0] != "ard:waiting" || it.State != "open" || len(it.BlockedBy) != 0 || calls != 0 {
		t.Fatalf("mirror changed: %+v calls=%d", it, calls)
	}
}

func TestMirroredTitleOnlyKeepsState(t *testing.T) {
	ctx := context.Background()
	calls := 0
	_, m, fx := mirrorSetup(t, func(Change) { calls++ })
	title := "new"
	if err := fx.UpdateIssue(ctx, 1, github.IssueUpdate{Title: &title}); err != nil {
		t.Fatal(err)
	}
	if err := fx.UpdateIssueBody(ctx, 1, "body"); err != nil {
		t.Fatal(err)
	}
	if it, _ := m.Get(1); it.State != "open" || calls != 0 {
		t.Fatalf("it=%+v calls=%d", it, calls)
	}
}

func TestMirroredDryRunNeverTouchesMirror(t *testing.T) {
	ctx := context.Background()
	m := mirror.New(nil)
	m.Apply([]github.Issue{{Number: 1, State: github.StateOpen, UpdatedAt: mt0}}, mt0)
	d, err := NewDryRun(DryRunOptions{})
	if err != nil {
		t.Fatal(err)
	}
	fx := WithMirror(d, m, nil)
	if fx != Effects(d) {
		t.Fatal("dry-run was wrapped")
	}
	closed := github.StateClosed
	_ = fx.AddLabels(ctx, 1, "x")
	_ = fx.UpdateIssue(ctx, 1, github.IssueUpdate{State: &closed})
	if it, _ := m.Get(1); len(it.Labels) != 0 || it.State != "open" {
		t.Fatalf("mirror changed: %+v", it)
	}
}

func TestMirroredSyntheticNumberRejected(t *testing.T) {
	_, m, fx := mirrorSetup(t, nil)
	if err := fx.AddLabels(context.Background(), -1, "x"); err == nil {
		t.Fatal("want error")
	}
	if len(m.Open()) != 1 {
		t.Fatal("mirror changed")
	}
}
