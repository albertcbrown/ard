package operator

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"log/slog"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/albertcbrown/ard/internal/labels"
	"github.com/albertcbrown/ard/internal/mirror"
	"github.com/albertcbrown/ard/internal/snapshot"
	"github.com/albertcbrown/ard/internal/state"
)

const planted = "tok_PLANTED_secret_value"

// testClean redacts the planted secret, flags "FLAGME" and fails on "BOOM".
func testClean(_ context.Context, s string) (string, []string, error) {
	if strings.Contains(s, "BOOM") {
		return "", nil, errors.New("scan failed")
	}
	if strings.Contains(s, "FLAGME") {
		return "", []string{"test-rule"}, nil
	}
	return strings.ReplaceAll(s, planted, "[REDACTED]"), nil, nil
}

type syncBuf struct {
	mu sync.Mutex
	b  bytes.Buffer
}

func (s *syncBuf) Write(p []byte) (int, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.b.Write(p)
}

func (s *syncBuf) String() string {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.b.String()
}

type rig struct {
	t     *testing.T
	store *state.Store
	dir   string
	logs  *syncBuf
	ring  *snapshot.Ring
}

func newRig(t *testing.T) *rig {
	t.Helper()
	s, err := state.Open(context.Background(), t.TempDir(), state.Options{})
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = s.Close() })
	return &rig{t: t, store: s, dir: filepath.Join(t.TempDir(), "data"), logs: &syncBuf{}, ring: snapshot.NewRing(50)}
}

func (r *rig) feed(mod ...func(*Options)) *Feed {
	o := Options{Store: r.store, Ring: r.ring, Dir: r.dir, Clean: testClean,
		Wake: func() []string { return []string{WakeFailure, WakeNeedsHuman} },
		Log:  slog.New(slog.NewTextHandler(r.logs, nil))}
	for _, m := range mod {
		m(&o)
	}
	return New(o)
}

func (r *rig) add(kind string, issue int, data string) {
	r.t.Helper()
	e := state.Event{Kind: kind, Issue: issue}
	if data != "" {
		e.Data = json.RawMessage(data)
	}
	if err := r.store.AppendEvent(context.Background(), e); err != nil {
		r.t.Fatal(err)
	}
}

func (r *rig) records() []Record {
	r.t.Helper()
	var out []Record
	for _, name := range []string{RotatedName, FileName} {
		b, err := os.ReadFile(filepath.Join(r.dir, name))
		if err != nil {
			continue
		}
		for _, l := range strings.Split(strings.TrimSpace(string(b)), "\n") {
			if l == "" {
				continue
			}
			var rec Record
			if err := json.Unmarshal([]byte(l), &rec); err != nil {
				r.t.Fatalf("bad line %q: %v", l, err)
			}
			out = append(out, rec)
		}
	}
	return out
}

func ids(recs []Record) []int64 {
	var out []int64
	for _, r := range recs {
		if r.EventID != 0 {
			out = append(out, r.EventID)
		}
	}
	return out
}

func wantIDs(t *testing.T, recs []Record, want ...int64) {
	t.Helper()
	got := ids(recs)
	if fmt.Sprint(got) != fmt.Sprint(want) {
		t.Fatalf("event ids = %v, want %v", got, want)
	}
}

func TestFirstStartReplaysNothing(t *testing.T) {
	r := newRig(t)
	r.add(state.EventRetry, 1, "")
	r.add(state.EventRetry, 2, "")
	f := r.feed()
	f.Tick(context.Background())
	f.Close()
	if got := r.records(); len(got) != 0 {
		t.Fatalf("replayed %v", got)
	}
	r.add(state.EventCloseout, 3, "")
	f = r.feed()
	f.Tick(context.Background())
	f.Close()
	wantIDs(t, r.records(), 3)
}

func TestCursorRestartNoDupNoGap(t *testing.T) {
	r := newRig(t)
	ctx := context.Background()
	f := r.feed()
	f.Tick(ctx)
	for i := 1; i <= 3; i++ {
		r.add(state.EventCloseout, i, "")
	}
	f.Tick(ctx)
	f.Close()
	for i := 4; i <= 6; i++ {
		r.add(state.EventRetry, i, "")
	}
	f = r.feed(func(o *Options) { o.Batch = 2 })
	f.Tick(ctx)
	f.Tick(ctx)
	f.Close()
	wantIDs(t, r.records(), 1, 2, 3, 4, 5, 6)
}

func TestCrashBetweenAppendAndSetMeta(t *testing.T) {
	r := newRig(t)
	ctx := context.Background()
	f := r.feed()
	f.Tick(ctx)
	r.add(state.EventCloseout, 1, "")
	r.add(state.EventCloseout, 2, "")
	f.Tick(ctx)
	f.Close()
	// The crash: id 2 is on file but the cursor says 1.
	if err := r.store.SetMeta(ctx, CursorKey, "1"); err != nil {
		t.Fatal(err)
	}
	r.add(state.EventCloseout, 3, "")
	f = r.feed()
	f.Tick(ctx)
	f.Close()
	wantIDs(t, r.records(), 1, 2, 3)
}

func TestCursorAboveDBMax(t *testing.T) {
	r := newRig(t)
	ctx := context.Background()
	r.add(state.EventCloseout, 1, "")
	if err := r.store.SetMeta(ctx, CursorKey, "500"); err != nil {
		t.Fatal(err)
	}
	f := r.feed()
	f.Tick(ctx)
	r.add(state.EventCloseout, 2, "")
	f.Tick(ctx)
	f.Close()
	wantIDs(t, r.records(), 2)
}

func TestPartialLastLineDropped(t *testing.T) {
	r := newRig(t)
	ctx := context.Background()
	f := r.feed()
	f.Tick(ctx)
	r.add(state.EventCloseout, 1, "")
	f.Tick(ctx)
	f.Close()
	p := filepath.Join(r.dir, FileName)
	fh, err := os.OpenFile(p, os.O_APPEND|os.O_WRONLY, 0o600)
	if err != nil {
		t.Fatal(err)
	}
	_, _ = fh.WriteString(`{"untrusted":true,"event_id":9,"te`)
	_ = fh.Close()
	r.add(state.EventCloseout, 2, "")
	f = r.feed()
	f.Tick(ctx)
	f.Close()
	wantIDs(t, r.records(), 1, 2)
}

func TestRedaction(t *testing.T) {
	r := newRig(t)
	ctx := context.Background()
	f := r.feed()
	f.Tick(ctx)
	r.add(state.EventFailure, 7, `{"reason":"boom `+planted+` ping @victim, Fixes #123"}`)
	f.MirrorHandler(mirror.Event{Number: 8, Kind: mirror.KindNew, Added: []string{labels.NeedsHuman}})
	r.ring.Append(snapshot.Event{Time: time.Now(), Level: slog.LevelWarn, Msg: "bad " + planted + " cc @victim"})
	f.Tick(ctx)
	f.Close()
	b, err := os.ReadFile(filepath.Join(r.dir, FileName))
	if err != nil {
		t.Fatal(err)
	}
	out := string(b)
	if strings.Contains(out, planted) || strings.Contains(out, "@victim") || strings.Contains(out, "#123") {
		t.Fatalf("unredacted output:\n%s", out)
	}
	if !strings.Contains(out, "[REDACTED]") || !strings.Contains(out, "Fixes issue 123") {
		t.Fatalf("expected cleaned text:\n%s", out)
	}
	recs := r.records()
	if len(recs) != 3 {
		t.Fatalf("records = %d:\n%s", len(recs), out)
	}
	for _, l := range strings.Split(strings.TrimSpace(out), "\n") {
		if !strings.Contains(l, `"untrusted":true`) {
			t.Errorf("line not marked untrusted: %s", l)
		}
	}
	if fi, err := os.Stat(filepath.Join(r.dir, FileName)); err != nil || fi.Mode().Perm() != 0o600 {
		t.Fatalf("mode = %v, %v", fi, err)
	}
	if fi, err := os.Stat(r.dir); err != nil || fi.Mode().Perm() != 0o700 {
		t.Fatalf("dir mode = %v, %v", fi, err)
	}
	// Order of one tick: mirror, ring, stored events.
	if recs[0].Tier != Wake || recs[1].Tier != Shown || recs[2].Tier != Wake {
		t.Fatalf("tiers = %v %v %v", recs[0].Tier, recs[1].Tier, recs[2].Tier)
	}
}

func TestWithheldRecord(t *testing.T) {
	r := newRig(t)
	ctx := context.Background()
	f := r.feed()
	f.Tick(ctx)
	r.add(state.EventFailure, 1, `{"reason":"FLAGME secretly"}`)
	r.add(state.EventFailure, 2, `{"reason":"BOOM"}`)
	r.add(state.EventFailure, 3, `{"reason":"fine"}`)
	f.Tick(ctx)
	f.Close()
	wantIDs(t, r.records(), 3)
	logs := r.logs.String()
	if strings.Count(logs, "operator.record_withheld") != 2 || !strings.Contains(logs, "test-rule") || strings.Contains(logs, "secretly") {
		t.Fatalf("logs:\n%s", logs)
	}
	if v, _ := r.store.Meta(ctx, CursorKey); v != "3" {
		t.Fatalf("cursor = %q", v)
	}
}

func TestRingSkipsOperatorPrefixAndInfo(t *testing.T) {
	r := newRig(t)
	ctx := context.Background()
	f := r.feed()
	r.ring.Append(snapshot.Event{Level: slog.LevelWarn, Msg: "operator.feed_error"})
	r.ring.Append(snapshot.Event{Level: slog.LevelInfo, Msg: "info"})
	r.ring.Append(snapshot.Event{Level: slog.LevelError, Msg: "oops"})
	f.Tick(ctx)
	f.Tick(ctx)
	f.Close()
	recs := r.records()
	if len(recs) != 1 || recs[0].Text != "error: oops" || recs[0].Kind != "error" {
		t.Fatalf("records = %+v", recs)
	}
}

func TestMirrorFullChannelDrops(t *testing.T) {
	r := newRig(t)
	f := r.feed(func(o *Options) { o.MirrorBuffer = 1 })
	f.MirrorHandler(mirror.Event{Number: 1, Kind: mirror.KindNew})
	f.MirrorHandler(mirror.Event{Number: 2, Kind: mirror.KindNew})
	if !strings.Contains(r.logs.String(), "operator.feed_dropped") || !strings.Contains(r.logs.String(), "source=mirror") {
		t.Fatalf("logs: %s", r.logs.String())
	}
	f.Tick(context.Background())
	f.Close()
	if recs := r.records(); len(recs) != 1 || recs[0].Issue != 1 {
		t.Fatalf("records = %+v", recs)
	}
}

func TestRotate(t *testing.T) {
	r := newRig(t)
	ctx := context.Background()
	f := r.feed(func(o *Options) { o.MaxBytes = 600 })
	f.Tick(ctx)
	for i := 1; i <= 12; i++ {
		r.add(state.EventCloseout, i, "")
	}
	f.Tick(ctx)
	f.Close()
	if _, err := os.Stat(filepath.Join(r.dir, RotatedName)); err != nil {
		t.Fatalf("no rotated file: %v", err)
	}
	cur, _ := os.Stat(filepath.Join(r.dir, FileName))
	if cur.Size() > 600 {
		t.Fatalf("current file is %d bytes", cur.Size())
	}
	// A restart with an empty current file still knows the highest id.
	if err := os.WriteFile(filepath.Join(r.dir, FileName), nil, 0o600); err != nil {
		t.Fatal(err)
	}
	if _, maxID, err := OpenWriter(r.dir, 600); err != nil || maxID == 0 {
		t.Fatalf("max id from rotated = %d, %v", maxID, err)
	}
}

func TestSinkGetsOnlyShownAndWake(t *testing.T) {
	r := newRig(t)
	ctx := context.Background()
	var got []Record
	f := r.feed(func(o *Options) { o.Sink = func(rec Record) { got = append(got, rec) } })
	f.Tick(ctx)
	r.add(state.EventClaim, 1, "")
	r.add(state.EventRetry, 1, "")
	f.Tick(ctx)
	f.Close()
	if len(got) != 1 || got[0].Kind != state.EventRetry || len(r.records()) != 2 {
		t.Fatalf("sink = %+v", got)
	}
}

func TestClassifyTiers(t *testing.T) {
	both := []string{"failure", "needs_human"}
	for _, tc := range []struct {
		name, source, kind string
		nh                 bool
		wake               []string
		want               Tier
	}{
		{"failure both", SourceState, state.EventFailure, false, both, Wake},
		{"failure one", SourceState, state.EventFailure, false, []string{"failure"}, Wake},
		{"failure nh only", SourceState, state.EventFailure, false, []string{"needs_human"}, Shown},
		{"failure none", SourceState, state.EventFailure, false, []string{}, Shown},
		{"labels nh both", SourceMirror, mirror.KindLabels, true, both, Wake},
		{"labels nh failure only", SourceMirror, mirror.KindLabels, true, []string{"failure"}, Shown},
		{"labels nh none", SourceMirror, mirror.KindLabels, true, nil, Shown},
		{"new nh", SourceMirror, mirror.KindNew, true, both, Wake},
		{"new nh none", SourceMirror, mirror.KindNew, true, []string{}, Shown},
		{"new", SourceMirror, mirror.KindNew, false, both, Shown},
		{"mirror state", SourceMirror, mirror.KindState, false, both, Shown},
		{"labels other", SourceMirror, mirror.KindLabels, false, both, Silent},
		{"blocker", SourceMirror, mirror.KindBlocker, false, both, Silent},
		{"pr", SourceMirror, mirror.KindPR, false, both, Silent},
		{"ring warn", SourceRing, "warn", false, both, Shown},
		{"ring error", SourceRing, "error", false, both, Shown},
		{"claim", SourceState, state.EventClaim, false, both, Silent},
		{"tick_error", SourceState, state.EventTickError, false, both, Silent},
		{"host_untrusted", SourceState, state.EventHostUntrusted, false, both, Silent},
		{"digest", SourceState, state.EventDigest, false, both, Silent},
		{"limits_notice", SourceState, state.EventLimitsNotice, false, both, Silent},
		{"unknown", SourceState, "mystery", false, both, Silent},
	} {
		if got := Classify(tc.source, tc.kind, tc.nh, tc.wake); got != tc.want {
			t.Errorf("%s: got %s, want %s", tc.name, got, tc.want)
		}
	}
	for _, k := range []string{state.EventCloseout, state.EventRetry, state.EventUsageLimit, state.EventKill, state.EventGate,
		state.EventMerge, state.EventReviewRound, state.EventReviewRerequest, state.EventBudgetCapped, state.EventPRWatch} {
		if got := Classify(SourceState, k, false, nil); got != Shown {
			t.Errorf("%s: got %s, want shown", k, got)
		}
	}
}

func TestItemText(t *testing.T) {
	for _, tc := range []struct {
		e    state.Event
		want string
	}{
		{state.Event{Kind: "failure", Stage: "worker", Role: "engineer", Data: json.RawMessage(`{"reason":"timeout"}`)}, "worker:engineer failed: timeout"},
		{state.Event{Kind: "failure", Stage: "worker"}, "worker failed"},
		{state.Event{Kind: "failure", Role: "engineer", Data: json.RawMessage(`{"reason":""}`)}, "engineer failed"},
		{state.Event{Kind: "closeout"}, "closed out"},
		{state.Event{Kind: "retry", Data: json.RawMessage(`{"reason":"x"}`)}, "retried: x"},
		{state.Event{Kind: "usage_limit"}, "stopped at a usage limit"},
		{state.Event{Kind: "kill", Data: json.RawMessage(`{"reason":"hung"}`)}, "killed: hung"},
		{state.Event{Kind: "gate", Data: json.RawMessage(`{"verdict":"go"}`)}, "triage gate: go"},
		{state.Event{Kind: "merge", Data: json.RawMessage(`{"pr":12}`)}, "merged PR #12"},
		{state.Event{Kind: "merge"}, "merged PR"},
		{state.Event{Kind: "review_round", Data: json.RawMessage(`{"round":2,"phase":"fix"}`)}, "review round 2 fix"},
		{state.Event{Kind: "review_round", Data: json.RawMessage(`{"phase":"fix"}`)}, "review round fix"},
		{state.Event{Kind: "review_rerequest"}, "review re-requested"},
		{state.Event{Kind: "budget_capped"}, "daily budget reached"},
		{state.Event{Kind: "pr_watch", Data: json.RawMessage(`{"transition":"draft_red"}`)}, "PR watch: draft_red"},
		{state.Event{Kind: "digest"}, "digest"},
	} {
		if got := StateText(tc.e); got != tc.want {
			t.Errorf("%s: got %q, want %q", tc.e.Kind, got, tc.want)
		}
	}
	for _, tc := range []struct {
		ev   mirror.Event
		want string
	}{
		{mirror.Event{Kind: mirror.KindLabels, Added: []string{labels.NeedsHuman}}, "needs-human added"},
		{mirror.Event{Kind: mirror.KindNew, Added: []string{labels.NeedsHuman}}, "needs-human added"},
		{mirror.Event{Kind: mirror.KindNew}, "new"},
		{mirror.Event{Kind: mirror.KindState, State: "closed"}, "closed"},
		{mirror.Event{Kind: mirror.KindState, State: "open"}, "reopened"},
		{mirror.Event{Kind: mirror.KindBlocker}, "blocker changed"},
	} {
		if got := MirrorText(tc.ev); got != tc.want {
			t.Errorf("mirror %s: got %q, want %q", tc.ev.Kind, got, tc.want)
		}
	}
	if got := RingText(snapshot.Event{Level: slog.LevelWarn, Msg: "m", Attrs: "a=b"}); got != "warn: m" {
		t.Errorf("ring warn = %q", got)
	}
	if got := RingText(snapshot.Event{Level: slog.LevelError, Msg: "m"}); got != "error: m" {
		t.Errorf("ring error = %q", got)
	}
}

func TestItemOneLineAndTruncate(t *testing.T) {
	r := newRig(t)
	ctx := context.Background()
	f := r.feed()
	f.Tick(ctx)
	r.add(state.EventFailure, 1, `{"reason":"a\nb\tc `+strings.Repeat("x", 300)+`"}`)
	f.Tick(ctx)
	f.Close()
	recs := r.records()
	if len(recs) != 1 {
		t.Fatalf("records = %d", len(recs))
	}
	txt := recs[0].Text
	if strings.ContainsAny(txt, "\n\t") || !strings.HasPrefix(txt, "failed: a b c ") || !strings.HasSuffix(txt, "…") || len([]rune(txt)) != MaxText {
		t.Fatalf("text = %q (%d runes)", txt, len([]rune(txt)))
	}
}

// blockStore wraps a Store; the hooks replace the calls under test.
type blockStore struct {
	Store
	events   func(ctx context.Context) ([]state.Event, error)
	setMeta  func(ctx context.Context) error
	maxEvent func(ctx context.Context) (int64, error)
}

func (b *blockStore) Events(ctx context.Context, f state.EventFilter) ([]state.Event, error) {
	if b.events != nil {
		return b.events(ctx)
	}
	return b.Store.Events(ctx, f)
}

func (b *blockStore) MaxEventID(ctx context.Context) (int64, error) {
	if b.maxEvent != nil {
		return b.maxEvent(ctx)
	}
	return b.Store.MaxEventID(ctx)
}

func (b *blockStore) SetMeta(ctx context.Context, k, v string) error {
	if b.setMeta != nil {
		return b.setMeta(ctx)
	}
	return b.Store.SetMeta(ctx, k, v)
}

func waitCancel(ctx context.Context) error {
	<-ctx.Done()
	return ctx.Err()
}

// tickCancelled runs Tick and cancels its context once the fake is blocked.
func tickCancelled(t *testing.T, r *rig, bs *blockStore, blocked chan struct{}) {
	t.Helper()
	f := r.feed(func(o *Options) { o.Store = bs })
	ctx, cancel := context.WithCancel(context.Background())
	done := make(chan struct{})
	go func() { f.Tick(ctx); close(done) }()
	if blocked != nil {
		<-blocked
	}
	cancel()
	<-done
	f.Close()
	if strings.Contains(r.logs.String(), "feed_error") {
		t.Fatalf("feed error logged on cancel:\n%s", r.logs.String())
	}
}

func TestTickCancelDuringSetMetaNoFeedError(t *testing.T) {
	r := newRig(t)
	blocked := make(chan struct{})
	bs := &blockStore{Store: r.store}
	f := r.feed(func(o *Options) { o.Store = bs })
	f.Tick(context.Background()) // open with a working store
	r.add(state.EventRetry, 1, "")
	bs.setMeta = func(ctx context.Context) error {
		close(blocked)
		return waitCancel(ctx)
	}
	ctx, cancel := context.WithCancel(context.Background())
	done := make(chan struct{})
	go func() { f.Tick(ctx); close(done) }()
	<-blocked
	cancel()
	<-done
	f.Close()
	if strings.Contains(r.logs.String(), "feed_error") {
		t.Fatalf("feed error logged on cancel:\n%s", r.logs.String())
	}
}

func TestTickCancelDuringEventsNoFeedError(t *testing.T) {
	r := newRig(t)
	blocked := make(chan struct{})
	bs := &blockStore{Store: r.store}
	bs.events = func(ctx context.Context) ([]state.Event, error) {
		close(blocked)
		return nil, waitCancel(ctx)
	}
	tickCancelled(t, r, bs, blocked)
}

func TestTickCancelDuringOpenNoFeedError(t *testing.T) {
	r := newRig(t)
	bs := &blockStore{Store: r.store}
	bs.maxEvent = func(ctx context.Context) (int64, error) { return 0, ctx.Err() }
	f := r.feed(func(o *Options) { o.Store = bs })
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	f.Tick(ctx)
	if strings.Contains(r.logs.String(), "feed_error") {
		t.Fatalf("feed error logged:\n%s", r.logs.String())
	}
}

func TestTickStoreErrorLiveContextLogsOnce(t *testing.T) {
	boom := errors.New("boom")
	t.Run("cursor", func(t *testing.T) {
		r := newRig(t)
		r.add(state.EventRetry, 1, "")
		bs := &blockStore{Store: r.store}
		f := r.feed(func(o *Options) { o.Store = bs })
		f.Tick(context.Background()) // open with a working store
		bs.setMeta = func(context.Context) error { return boom }
		r.add(state.EventRetry, 2, "")
		r.add(state.EventRetry, 3, "")
		f.Tick(context.Background())
		f.Tick(context.Background())
		f.Close()
		if n := strings.Count(r.logs.String(), "operator.feed_error op=cursor"); n != 1 {
			t.Fatalf("cursor feed_error count = %d, want 1:\n%s", n, r.logs.String())
		}
	})
	t.Run("poll", func(t *testing.T) {
		r := newRig(t)
		bs := &blockStore{Store: r.store, events: func(context.Context) ([]state.Event, error) { return nil, boom }}
		f := r.feed(func(o *Options) { o.Store = bs })
		f.Tick(context.Background())
		f.Tick(context.Background())
		f.Close()
		if n := strings.Count(r.logs.String(), "operator.feed_error op=poll"); n != 1 {
			t.Fatalf("poll feed_error count = %d, want 1:\n%s", n, r.logs.String())
		}
	})
}

func TestTickCancelErrorsStillLogWhenNotOwnCancel(t *testing.T) {
	// A context.Canceled from elsewhere while our context is live logs.
	r := newRig(t)
	bs := &blockStore{Store: r.store, events: func(context.Context) ([]state.Event, error) { return nil, context.Canceled }}
	f := r.feed(func(o *Options) { o.Store = bs })
	f.Tick(context.Background())
	f.Close()
	if !strings.Contains(r.logs.String(), "operator.feed_error op=poll") {
		t.Fatalf("want feed_error, got:\n%s", r.logs.String())
	}
	// A non-cancel error after our context ended still logs.
	r2 := newRig(t)
	bs2 := &blockStore{Store: r2.store, events: func(context.Context) ([]state.Event, error) { return nil, errors.New("disk") }}
	f2 := r2.feed(func(o *Options) { o.Store = bs2 })
	f2.Tick(context.Background()) // open
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	f2.fail(ctx, "poll", errors.New("disk"))
	f2.Close()
	if !strings.Contains(r2.logs.String(), "operator.feed_error op=poll") {
		t.Fatalf("want feed_error, got:\n%s", r2.logs.String())
	}
}
