package mirror

import (
	"context"
	"errors"
	"fmt"
	"testing"
	"time"

	"github.com/albertcbrown/ard/internal/github"
)

type stubReader struct {
	delta      github.IssuesDelta
	deltaErr   error
	gotSince   []time.Time
	gotETag    []string
	open, all  []github.Issue
	getErr     map[int]error
	got        map[int]github.Issue
	blockCalls []int
	blockers   map[int][]github.IssueRef
	blockErr   map[int]error
}

func (s *stubReader) ListIssuesDelta(_ context.Context, since time.Time, etag string) (github.IssuesDelta, error) {
	s.gotSince = append(s.gotSince, since)
	s.gotETag = append(s.gotETag, etag)
	return s.delta, s.deltaErr
}

func (s *stubReader) ListIssues(_ context.Context, o github.ListIssuesOpts) ([]github.Issue, error) {
	if o.State == github.StateAll {
		return s.all, nil
	}
	return s.open, nil
}

func (s *stubReader) GetIssue(_ context.Context, n int) (github.Issue, error) {
	if err := s.getErr[n]; err != nil {
		return github.Issue{}, err
	}
	return s.got[n], nil
}

func (s *stubReader) BlockedBy(_ context.Context, n int) ([]github.IssueRef, error) {
	s.blockCalls = append(s.blockCalls, n)
	if err := s.blockErr[n]; err != nil {
		return nil, err
	}
	return s.blockers[n], nil
}

type clock struct{ t time.Time }

func (c *clock) now() time.Time { return c.t }

func setup(r *stubReader) (*Poller, *clock) {
	c := &clock{t: t0}
	m := New(c.now)
	return &Poller{Reader: r, M: m, Now: c.now}, c
}

func TestResyncAtStartAndAfter30m(t *testing.T) {
	r := &stubReader{open: []github.Issue{issue(1, github.StateOpen, t0)}}
	p, c := setup(r)
	if err := p.Poll(context.Background()); err != nil {
		t.Fatal(err)
	}
	if !p.M.Loaded() || len(p.M.Open()) != 1 || !p.M.LastPoll().Equal(t0) {
		t.Fatal("first poll did not load the mirror")
	}
	r.open = []github.Issue{issue(1, github.StateOpen, t0), issue(2, github.StateOpen, t0)}
	c.t = t0.Add(10 * time.Minute)
	r.delta = github.IssuesDelta{NotModified: true}
	_ = p.Poll(context.Background())
	if len(p.M.Open()) != 1 {
		t.Fatal("resync ran before 30m")
	}
	c.t = t0.Add(31 * time.Minute)
	_ = p.Poll(context.Background())
	if len(p.M.Open()) != 2 {
		t.Fatal("no resync after 30m")
	}
}

func TestResyncDeleteTransferAndError(t *testing.T) {
	r := &stubReader{open: []github.Issue{issue(1, github.StateOpen, t0), issue(2, github.StateOpen, t0), issue(3, github.StateOpen, t0), issue(4, github.StateOpen, t0)}}
	p, c := setup(r)
	_ = p.Poll(context.Background())
	r.open = nil
	r.getErr = map[int]error{
		1: fmt.Errorf("get: %w", github.ErrNotFound),
		2: &github.HTTPError{Status: 301},
		3: errors.New("boom"),
	}
	r.got = map[int]github.Issue{4: issue(4, github.StateClosed, t0.Add(time.Hour))}
	c.t = t0.Add(time.Hour)
	if err := p.Poll(context.Background()); err != nil {
		t.Fatal(err)
	}
	if _, ok := p.M.Get(1); ok {
		t.Error("deleted issue kept")
	}
	if _, ok := p.M.Get(2); ok {
		t.Error("transferred issue kept")
	}
	if _, ok := p.M.Get(3); !ok {
		t.Error("issue dropped on a transient error")
	}
	if it, _ := p.M.Get(4); it.State != "closed" {
		t.Errorf("closed-outside-window issue state %q", it.State)
	}
}

func TestDeltaApplyDedupeAndWindow(t *testing.T) {
	r := &stubReader{open: []github.Issue{issue(1, github.StateOpen, t0)}}
	p, c := setup(r)
	_ = p.Poll(context.Background())
	if !p.w.Equal(t0.Add(-Overlap)) {
		t.Fatalf("W after resync = %v", p.w)
	}
	r.blockCalls = nil

	upd := t0.Add(5 * time.Minute)
	pr := issue(2, github.StateOpen, upd)
	pr.IsPR = true
	changed := issue(1, github.StateOpen, upd)
	changed.Labels = []string{"ard:work"}
	r.delta = github.IssuesDelta{ETag: "e1", Issues: []github.Issue{changed, pr}}
	c.t = t0.Add(time.Minute)
	if err := p.Poll(context.Background()); err != nil {
		t.Fatal(err)
	}
	if it, _ := p.M.Get(1); it.Labels[0] != "ard:work" {
		t.Error("issue label change not applied")
	}
	if _, ok := p.M.Get(2); !ok {
		t.Error("PR not applied")
	}
	if len(r.blockCalls) != 1 || r.blockCalls[0] != 1 {
		t.Errorf("blocked-by calls %v, want [1] (not the PR)", r.blockCalls)
	}
	if !p.w.Equal(upd.Add(-Overlap)) || p.etag != "e1" {
		t.Errorf("W=%v etag=%q", p.w, p.etag)
	}

	// Overlap: the same items again are not re-applied.
	r.blockCalls = nil
	r.delta = github.IssuesDelta{ETag: "e2", Issues: []github.Issue{changed, pr}}
	_ = p.Poll(context.Background())
	if len(r.blockCalls) != 0 {
		t.Errorf("unchanged items re-read: %v", r.blockCalls)
	}
	if r.gotETag[len(r.gotETag)-1] != "e1" || !r.gotSince[len(r.gotSince)-1].Equal(upd.Add(-Overlap)) {
		t.Error("second poll did not send the previous window and etag")
	}
}

func TestDelta304KeepsWindow(t *testing.T) {
	r := &stubReader{open: []github.Issue{issue(1, github.StateOpen, t0)}}
	p, c := setup(r)
	_ = p.Poll(context.Background())
	w, etag := p.w, p.etag
	c.t = t0.Add(30 * time.Second)
	r.delta = github.IssuesDelta{NotModified: true}
	if err := p.Poll(context.Background()); err != nil {
		t.Fatal(err)
	}
	if !p.w.Equal(w) || p.etag != etag {
		t.Error("304 moved W or the etag")
	}
	if !p.M.LastPoll().Equal(c.t) {
		t.Error("304 did not mark the poll")
	}
	if len(p.M.Open()) != 1 {
		t.Error("304 changed the mirror")
	}
}

func TestDeltaErrorKeepsLastPoll(t *testing.T) {
	r := &stubReader{open: []github.Issue{issue(1, github.StateOpen, t0)}}
	p, c := setup(r)
	_ = p.Poll(context.Background())
	c.t = t0.Add(time.Minute)
	r.deltaErr = errors.New("down")
	err := p.Poll(context.Background())
	if err == nil || !errors.Is(err, r.deltaErr) {
		t.Fatalf("err = %v", err)
	}
	if !p.M.LastPoll().Equal(t0) {
		t.Error("failed poll advanced LastPoll")
	}
}

func TestResyncBlockers(t *testing.T) {
	waiting := issue(1, github.StateOpen, t0)
	waiting.Labels = []string{"ard:waiting"}
	plain := issue(2, github.StateOpen, t0)
	plain.Labels = nil
	r := &stubReader{open: []github.Issue{waiting, plain}, blockers: map[int][]github.IssueRef{
		1: {{Number: 9, State: github.StateOpen}},
	}}
	p, c := setup(r)
	_ = p.Poll(context.Background())
	if it, _ := p.M.Get(1); len(it.BlockedBy) != 1 || it.BlockedBy[0].Number != 9 {
		t.Fatalf("edges %v", it.BlockedBy)
	}
	r.blockCalls = nil
	c.t = t0.Add(time.Hour)
	_ = p.Poll(context.Background())
	if len(r.blockCalls) != 1 || r.blockCalls[0] != 1 {
		t.Errorf("resync blocker calls %v, want only the waiting issue", r.blockCalls)
	}
}

func waitingStub() *stubReader {
	w := issue(1, github.StateOpen, t0)
	w.Labels = []string{"ard:waiting"}
	plain := issue(2, github.StateOpen, t0)
	plain.Labels = nil
	pr := issue(3, github.StateOpen, t0)
	pr.IsPR = true
	pr.Labels = []string{"ard:waiting"}
	return &stubReader{open: []github.Issue{w, plain, pr}, blockers: map[int][]github.IssueRef{
		1: {{Number: 9, State: github.StateOpen}},
	}}
}

func TestWaitingEdgesRefreshedEvery5m(t *testing.T) {
	r := waitingStub()
	p, c := setup(r)
	_ = p.Poll(context.Background())
	r.blockers[1] = nil
	r.delta = github.IssuesDelta{NotModified: true}
	r.blockCalls = nil
	c.t = t0.Add(2 * time.Minute)
	if err := p.Poll(context.Background()); err != nil {
		t.Fatal(err)
	}
	if it, _ := p.M.Get(1); len(it.BlockedBy) != 1 || len(r.blockCalls) != 0 {
		t.Fatalf("edges %v calls %v before the timer", it.BlockedBy, r.blockCalls)
	}
	c.t = t0.Add(6 * time.Minute)
	if err := p.Poll(context.Background()); err != nil {
		t.Fatal(err)
	}
	it, _ := p.M.Get(1)
	if len(it.BlockedBy) != 0 || !it.BlockersKnown {
		t.Errorf("edges %v known %v, want empty and known", it.BlockedBy, it.BlockersKnown)
	}
	if len(r.blockCalls) != 1 || r.blockCalls[0] != 1 {
		t.Errorf("calls %v, want only the waiting issue (not the plain issue or PR)", r.blockCalls)
	}
}

func TestWaitingRefreshErrorKeepsEdges(t *testing.T) {
	r := waitingStub()
	p, c := setup(r)
	_ = p.Poll(context.Background())
	r.blockErr = map[int]error{1: errors.New("boom")}
	r.delta = github.IssuesDelta{NotModified: true}
	c.t = t0.Add(6 * time.Minute)
	if err := p.Poll(context.Background()); err != nil {
		t.Fatal(err)
	}
	if it, _ := p.M.Get(1); len(it.BlockedBy) != 1 {
		t.Errorf("edges %v, want the old edge kept", it.BlockedBy)
	}
}

func TestWaitingRefreshAfterResyncNotRepeated(t *testing.T) {
	r := waitingStub()
	p, c := setup(r)
	_ = p.Poll(context.Background())
	r.delta = github.IssuesDelta{NotModified: true}
	r.blockCalls = nil
	c.t = t0.Add(4 * time.Minute)
	_ = p.Poll(context.Background())
	if len(r.blockCalls) != 0 {
		t.Errorf("calls %v within 5m of a resync", r.blockCalls)
	}
}
