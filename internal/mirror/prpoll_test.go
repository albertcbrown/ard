package mirror

import (
	"bytes"
	"context"
	"errors"
	"log/slog"
	"testing"
	"time"

	"github.com/albertcbrown/ard/internal/github"
	"github.com/albertcbrown/ard/internal/github/fake"
)

type prRig struct {
	t       *testing.T
	gh      *fake.Fake
	m       *Mirror
	p       *PRPoller
	now     time.Time
	reviews int
	checks  int
	state   string
	err     error
	logs    bytes.Buffer
}

type countReader struct {
	*fake.Fake
	r *prRig
}

func (c countReader) ListReviews(ctx context.Context, n int) ([]github.Review, error) {
	c.r.reviews++
	return c.Fake.ListReviews(ctx, n)
}

func newPRRig(t *testing.T) *prRig {
	r := &prRig{t: t, gh: fake.New(), now: t0, state: "pending"}
	r.m = New(func() time.Time { return r.now })
	r.m.MarkLoaded()
	r.p = &PRPoller{Reader: countReader{r.gh, r}, M: r.m, Now: func() time.Time { return r.now },
		Log:  slog.New(slog.NewTextHandler(&r.logs, nil)),
		Want: func(it Item) bool { return it.HeadRef != "skip" },
		Check: func(ctx context.Context, sha string) (string, []string, error) {
			r.checks++
			if r.err != nil {
				return "", nil, r.err
			}
			return r.state, nil, nil
		}}
	return r
}

func (r *prRig) seed(head, ref string) int {
	n := r.gh.SeedPR(github.PullRequest{Title: "t", Author: "a", State: github.StateOpen, HeadRef: ref, HeadSHA: head, BaseRef: "main", Draft: true})
	r.gh.SeedReview(n, github.Review{Author: "rev", State: "APPROVED", CommitSHA: head, Body: "secret body"})
	return n
}

func (r *prRig) poll() {
	r.t.Helper()
	if err := r.p.Poll(context.Background()); err != nil {
		r.t.Fatal(err)
	}
}

func TestPRPollStoresHeadReviewsChecks(t *testing.T) {
	r := newPRRig(t)
	n := r.seed("sha1", "worker/x")
	r.poll()
	it, ok := r.m.Get(n)
	if !ok || it.HeadSHA != "sha1" || !it.Draft || it.BaseRef != "main" || !it.IsPR {
		t.Fatalf("item = %+v", it)
	}
	if len(it.Reviews) != 1 || it.Reviews[0] != (ReviewSummary{Author: "rev", State: "APPROVED", CommitSHA: "sha1"}) {
		t.Fatalf("reviews = %+v", it.Reviews)
	}
	if it.Checks.Head != "sha1" || it.Checks.State != "pending" {
		t.Fatalf("checks = %+v", it.Checks)
	}
}

func TestPRPollNotModifiedAndChangedOnly(t *testing.T) {
	r := newPRRig(t)
	n := r.seed("sha1", "worker/x")
	r.state = "green"
	r.poll()
	r.now = r.now.Add(30 * time.Second)
	r.poll()
	if r.reviews != 1 || r.checks != 1 {
		t.Fatalf("detail calls after 304: reviews=%d checks=%d", r.reviews, r.checks)
	}
	if c := r.m.Counts(); c.NotModified != 1 {
		t.Fatalf("counts = %+v", c)
	}
	r.m.ApplyPRs([]github.PullRequest{{Number: n, HeadSHA: "sha2", HeadRef: "worker/x", BaseRef: "main"}})
	r.poll()
	if r.reviews != 2 || r.checks != 2 {
		t.Fatalf("new head: reviews=%d checks=%d", r.reviews, r.checks)
	}
}

func TestPRPollPendingRereadEvery60s(t *testing.T) {
	r := newPRRig(t)
	n := r.seed("sha1", "worker/x")
	r.poll()
	r.now = r.now.Add(30 * time.Second)
	r.poll()
	if r.checks != 1 {
		t.Fatalf("re-read at 30s: %d", r.checks)
	}
	r.now = r.now.Add(30 * time.Second)
	r.state = "green"
	r.poll()
	if r.checks != 2 || r.reviews != 1 {
		t.Fatalf("at 60s: checks=%d reviews=%d", r.checks, r.reviews)
	}
	if it, _ := r.m.Get(n); it.Checks.State != "green" {
		t.Fatalf("checks = %+v", it.Checks)
	}
	r.now = r.now.Add(5 * time.Minute)
	r.poll()
	if r.checks != 2 {
		t.Fatalf("green PR re-read: %d", r.checks)
	}
}

func TestPRPollWantFilter(t *testing.T) {
	r := newPRRig(t)
	n := r.seed("sha1", "skip")
	r.poll()
	if r.reviews != 0 || r.checks != 0 {
		t.Fatalf("unwanted PR read: %d %d", r.reviews, r.checks)
	}
	if it, _ := r.m.Get(n); it.HeadSHA != "sha1" || it.Checks.State != "" {
		t.Fatalf("item = %+v", it)
	}
}

func TestPRPollDetailErrorKeepsOld(t *testing.T) {
	r := newPRRig(t)
	n := r.seed("sha1", "worker/x")
	r.poll()
	r.err = errors.New("boom")
	r.now = r.now.Add(time.Minute)
	r.poll()
	it, _ := r.m.Get(n)
	if it.Checks.State != "pending" || len(it.Reviews) != 1 {
		t.Fatalf("old detail lost: %+v", it)
	}
	if !bytes.Contains(r.logs.Bytes(), []byte("mirror.pr_detail_failed")) {
		t.Fatalf("no warning: %s", r.logs.String())
	}
}

func TestPREventChecksGreen(t *testing.T) {
	r := newPRRig(t)
	n := r.seed("sha1", "worker/x")
	var got []Event
	r.m.Subscribe(func(e Event) {
		if e.Kind == KindPR {
			got = append(got, e)
		}
	})
	r.poll()
	got = nil
	r.now = r.now.Add(time.Minute)
	r.state = "green"
	r.poll()
	if len(got) != 1 || got[0].Number != n || got[0].ChecksFrom != "pending" || got[0].ChecksTo != "green" {
		t.Fatalf("events = %+v", got)
	}
	got = nil
	r.now = r.now.Add(time.Minute)
	r.poll()
	if len(got) != 0 {
		t.Fatalf("unchanged PR emitted %+v", got)
	}
}

func TestPREventNotBeforeLoaded(t *testing.T) {
	m := New(nil)
	var got []Event
	m.Subscribe(func(e Event) { got = append(got, e) })
	m.ApplyPRs([]github.PullRequest{{Number: 1, HeadSHA: "s"}})
	m.SetPRDetail(1, nil, ChecksSummary{Head: "s", State: "green"})
	if len(got) != 0 {
		t.Fatalf("events before load: %+v", got)
	}
}
