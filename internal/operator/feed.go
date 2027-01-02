package operator

import (
	"context"
	"errors"
	"log/slog"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/albertcbrown/ard/internal/closeout"
	"github.com/albertcbrown/ard/internal/committer"
	"github.com/albertcbrown/ard/internal/mirror"
	"github.com/albertcbrown/ard/internal/snapshot"
	"github.com/albertcbrown/ard/internal/state"
)

// CursorKey is the state meta key holding the last stored event id the feed
// handled.
const CursorKey = "operator.events_cursor"

// LogPrefix starts every message the feed logs itself. The feed skips ring
// records with this prefix, so it never feeds on its own output.
const LogPrefix = "operator."

// Store is the part of the state store the feed uses.
type Store interface {
	Events(ctx context.Context, f state.EventFilter) ([]state.Event, error)
	MaxEventID(ctx context.Context) (int64, error)
	Meta(ctx context.Context, key string) (string, error)
	SetMeta(ctx context.Context, key, value string) error
}

// Ring is the part of the log ring the feed uses.
type Ring interface {
	Since(seq uint64) []snapshot.Event
}

// CleanFunc redacts one string. It returns the cleaned text; rules are the
// ids the scan flagged, in which case the record is withheld; an error also
// withholds it.
type CleanFunc func(ctx context.Context, s string) (clean string, rules []string, err error)

// Options configure a Feed. Store, Dir and Clean are required.
type Options struct {
	Store Store
	Ring  Ring // nil: no log records
	Dir   string
	Clean CleanFunc
	// Wake returns the current operator.wake list; nil means no value wakes.
	Wake func() []string
	// Sink, when set, receives every shown and wake record after it is written.
	Sink     func(Record)
	Log      *slog.Logger
	Now      func() time.Time
	Poll     time.Duration // default 1s
	Batch    int           // stored events read per query; default 100
	MaxBytes int64         // rotation size; default 5 MiB
	// MirrorBuffer is the mirror channel size; default 256.
	MirrorBuffer int
}

// Feed turns the three sources into events.jsonl. Create it with New, hand
// MirrorHandler to the mirror and run Run until the context ends.
type Feed struct {
	o        Options
	mirrorCh chan mirror.Event

	w        *Writer
	cursor   int64
	ringSeq  uint64
	failing  map[string]bool
	failedMu sync.Mutex
}

// New returns a Feed.
func New(o Options) *Feed {
	if o.Log == nil {
		o.Log = slog.New(slog.DiscardHandler)
	}
	if o.Now == nil {
		o.Now = time.Now
	}
	if o.Poll <= 0 {
		o.Poll = time.Second
	}
	if o.Batch <= 0 {
		o.Batch = 100
	}
	if o.MirrorBuffer <= 0 {
		o.MirrorBuffer = 256
	}
	return &Feed{o: o, mirrorCh: make(chan mirror.Event, o.MirrorBuffer), failing: map[string]bool{}}
}

// MirrorHandler is the mirror.Subscribe callback. It never blocks: when the
// buffer is full the change is dropped and logged.
func (f *Feed) MirrorHandler(ev mirror.Event) {
	select {
	case f.mirrorCh <- ev:
	default:
		f.o.Log.Warn(LogPrefix+"feed_dropped", "source", SourceMirror)
	}
}

// Run polls until ctx ends, then closes the file.
func (f *Feed) Run(ctx context.Context) {
	defer func() {
		if f.w != nil {
			_ = f.w.Close()
		}
	}()
	t := time.NewTicker(f.o.Poll)
	defer t.Stop()
	for {
		f.Tick(ctx)
		select {
		case <-ctx.Done():
			return
		case <-t.C:
		}
	}
}

// Tick runs one poll of all sources. Run calls it; tests call it directly.
func (f *Feed) Tick(ctx context.Context) {
	if f.w == nil {
		if err := f.open(ctx); err != nil {
			f.fail(ctx, "open", err)
			return
		}
		f.ok("open")
	}
	f.drainMirror(ctx)
	f.pollRing(ctx)
	f.pollState(ctx)
}

// Close closes the file of a feed driven by Tick.
func (f *Feed) Close() {
	if f.w != nil {
		_ = f.w.Close()
		f.w = nil
	}
}

// fail logs a feed error once per op until the op succeeds again. An error
// caused only by the feed's own context ending is a normal shutdown: it is
// neither logged nor marked as failing.
func (f *Feed) fail(ctx context.Context, op string, err error) {
	if ctx.Err() != nil && (errors.Is(err, context.Canceled) || errors.Is(err, context.DeadlineExceeded)) {
		return
	}
	f.failedMu.Lock()
	seen := f.failing[op]
	f.failing[op] = true
	f.failedMu.Unlock()
	if seen {
		return
	}
	msg := err.Error()
	if f.o.Clean != nil {
		if c, rules, cerr := f.o.Clean(context.Background(), msg); cerr == nil && len(rules) == 0 {
			msg = c
		} else {
			msg = "(withheld)"
		}
	}
	f.o.Log.Warn(LogPrefix+"feed_error", "op", op, "err", msg)
}

func (f *Feed) ok(op string) {
	f.failedMu.Lock()
	delete(f.failing, op)
	f.failedMu.Unlock()
}

// open opens the file and settles the start cursor: the larger of the saved
// cursor and the highest event_id on file, never above the database maximum.
// With no saved cursor, nothing earlier is replayed.
func (f *Feed) open(ctx context.Context) error {
	dbMax, err := f.o.Store.MaxEventID(ctx)
	if err != nil {
		return err
	}
	w, fileMax, err := OpenWriter(f.o.Dir, f.o.MaxBytes)
	if err != nil {
		return err
	}
	cursor, first := dbMax, false
	switch v, err := f.o.Store.Meta(ctx, CursorKey); {
	case errors.Is(err, state.ErrNotFound):
		first = true
	case err != nil:
		_ = w.Close()
		return err
	default:
		if n, perr := strconv.ParseInt(strings.TrimSpace(v), 10, 64); perr == nil {
			cursor = max(n, fileMax)
		} else {
			cursor = fileMax
		}
	}
	cursor = min(cursor, dbMax)
	if first || cursor != 0 {
		if err := f.o.Store.SetMeta(ctx, CursorKey, strconv.FormatInt(cursor, 10)); err != nil {
			_ = w.Close()
			return err
		}
	}
	f.w, f.cursor = w, cursor
	return nil
}

func (f *Feed) drainMirror(ctx context.Context) {
	for {
		select {
		case ev := <-f.mirrorCh:
			nh := NeedsHumanAdded(ev) && (ev.Kind == mirror.KindLabels || ev.Kind == mirror.KindNew)
			if err := f.emit(ctx, SourceMirror, ev.Kind, ev.Number, f.o.Now(), MirrorText(ev), nh, 0); err != nil {
				f.fail(ctx, "append", err) // best effort: the change is lost
			} else {
				f.ok("append")
			}
		default:
			return
		}
	}
}

func (f *Feed) pollRing(ctx context.Context) {
	if f.o.Ring == nil {
		return
	}
	for _, e := range f.o.Ring.Since(f.ringSeq) {
		f.ringSeq = e.Seq
		if e.Level < slog.LevelWarn || strings.HasPrefix(e.Msg, LogPrefix) {
			continue
		}
		kind := "warn"
		if e.Level >= slog.LevelError {
			kind = "error"
		}
		if err := f.emit(ctx, SourceRing, kind, 0, e.Time, RingText(e), false, 0); err != nil {
			f.fail(ctx, "append", err)
		} else {
			f.ok("append")
		}
	}
}

func (f *Feed) pollState(ctx context.Context) {
	for ctx.Err() == nil {
		evs, err := f.o.Store.Events(ctx, state.EventFilter{AfterID: f.cursor, Limit: f.o.Batch})
		if err != nil {
			f.fail(ctx, "poll", err)
			return
		}
		f.ok("poll")
		for _, e := range evs {
			if err := f.emit(ctx, SourceState, e.Kind, e.Issue, e.At, StateText(e), false, e.ID); err != nil {
				f.fail(ctx, "append", err)
				return // the cursor stays; the record is retried
			}
			f.ok("append")
			f.cursor = e.ID
			if err := f.o.Store.SetMeta(ctx, CursorKey, strconv.FormatInt(e.ID, 10)); err != nil {
				f.fail(ctx, "cursor", err)
			} else {
				f.ok("cursor")
			}
		}
		if len(evs) < f.o.Batch {
			return
		}
	}
}

// emit cleans, classifies and appends one record. A record the redactor
// flags or fails on is withheld: it is logged and nothing is written, and
// emit returns nil so the caller moves on.
func (f *Feed) emit(ctx context.Context, source, kind string, issue int, at time.Time, text string, needsHuman bool, eventID int64) error {
	clean, rules, err := f.o.Clean(ctx, oneLine(text))
	if err != nil || len(rules) > 0 {
		f.o.Log.Warn(LogPrefix+"record_withheld", "source", source, "rules", strings.Join(rules, ","))
		return nil
	}
	clean = truncate(closeout.Sanitize(committer.NeutraliseRefs(clean)))
	var wake []string
	if f.o.Wake != nil {
		wake = f.o.Wake()
	}
	rec := Record{Untrusted: true, Time: at.UTC(), Source: source, Kind: kind, Issue: issue,
		Tier: Classify(source, kind, needsHuman, wake), Text: clean, EventID: eventID}
	if err := f.w.Append(rec); err != nil {
		var oe *opError
		if errors.As(err, &oe) && oe.op == "rotate" {
			f.fail(ctx, "rotate", oe.err)
		}
		return err
	}
	f.ok("rotate")
	if f.o.Sink != nil && rec.Tier != Silent {
		f.o.Sink(rec)
	}
	return nil
}
