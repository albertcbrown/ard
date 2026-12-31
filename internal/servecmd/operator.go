package servecmd

import (
	"context"
	"os"
	"path/filepath"
	"slices"

	"github.com/albertcbrown/ard/internal/closeout"
	"github.com/albertcbrown/ard/internal/config"
	"github.com/albertcbrown/ard/internal/github"
	"github.com/albertcbrown/ard/internal/mirror"
	"github.com/albertcbrown/ard/internal/operator"
	"github.com/albertcbrown/ard/internal/redact"
	"github.com/albertcbrown/ard/internal/snapshot"
	"github.com/albertcbrown/ard/internal/ui"
)

// operatorDataDir is where the operator's feed is kept, under the per-repo
// state directory (state-dryrun/ under --dry-run, because stateDir is).
func operatorDataDir(stateDir string) string {
	return filepath.Join(stateDir, "agents", "main", "data")
}

// defaultWake is operator.wake when no config has loaded.
var defaultWake = []string{operator.WakeFailure, operator.WakeNeedsHuman}

// operatorFeedBuffer is the size of the pane's record channel.
const operatorFeedBuffer = 256

// operatorFeed hands the feed's shown and wake records to the pane. It
// implements ui.FeedSource; a full channel drops the record (the file has it).
type operatorFeed struct {
	ch chan ui.FeedRecord
}

func newOperatorFeed() *operatorFeed {
	return &operatorFeed{ch: make(chan ui.FeedRecord, operatorFeedBuffer)}
}

// Feed returns the record channel; nil on a nil feed.
func (f *operatorFeed) Feed() <-chan ui.FeedRecord {
	if f == nil {
		return nil
	}
	return f.ch
}

func (f *operatorFeed) sink(r operator.Record) {
	if f == nil {
		return
	}
	select {
	case f.ch <- ui.FeedRecord{Time: r.Time, Issue: r.Issue, Text: r.Text}:
	default:
	}
}

// newOperatorCleaner builds the feed's redactor: environment secrets, the
// GitHub token, host paths and the PII pass. Its error means the feed cannot
// start safely.
func newOperatorCleaner(auth github.Auth, host closeout.HostPaths) (operator.CleanFunc, error) {
	secrets := redact.FromEnviron(os.Environ())
	if ta, ok := auth.(*github.TokenAuth); ok {
		_ = secrets.Add("ARD_GITHUB_TOKEN", ta.Value)
	}
	secrets, err := secrets.WithPaths(closeout.PathRules("", "", host)...)
	if err != nil {
		return nil, err
	}
	red, err := redact.New(secrets, redact.Options{PII: redact.DefaultPII()})
	if err != nil {
		return nil, err
	}
	return func(ctx context.Context, s string) (string, []string, error) {
		res, err := red.Text(ctx, []byte(s))
		if err != nil {
			return "", nil, err
		}
		if res.Flagged {
			var rules []string
			for _, f := range res.Findings {
				if !slices.Contains(rules, f.Rule) {
					rules = append(rules, f.Rule)
				}
			}
			if len(rules) == 0 {
				rules = []string{"flagged"}
			}
			return "", rules, nil
		}
		return string(res.Clean), nil, nil
	}, nil
}

// operatorFeedReason says why the feed does not start, or "" when it should.
func operatorFeedReason(commandCenter bool, mode string) string {
	switch {
	case !commandCenter:
		return "no command center"
	case mode != "local":
		return "needs executor local"
	}
	return ""
}

// executorModeAtStart is the executor mode serve will use, from the first
// loaded config (local when there is none and no cluster flags are set).
func (w *wiring) executorModeAtStart(cfg *config.Resolved) string {
	switch {
	case cfg != nil:
		return normMode(cfg.Executor)
	case w.k8sFlagsSet():
		return "k8s"
	}
	return "local"
}

// startOperatorFeed starts the operator event feed when the command center is
// shown and the executor is local. The returned stop cancels the feed and
// waits for it, so call it before the state store closes. sink may be nil.
func (w *wiring) startOperatorFeed(ctx context.Context, commandCenter bool, mode string, ring *snapshot.Ring, sink *operatorFeed) (stop func()) {
	if reason := operatorFeedReason(commandCenter, mode); reason != "" {
		w.Log.Info("operator.not_started", "reason", reason)
		return func() {}
	}
	clean, err := newOperatorCleaner(w.Auth, w.hostPaths())
	if err != nil {
		w.Log.Warn("operator.feed_error", "op", "open", "err", "redactor unavailable")
		return func() {}
	}
	f := operator.New(operator.Options{
		Store: w.Store, Ring: ring, Dir: operatorDataDir(w.StateDir), Clean: clean,
		Wake: func() []string {
			if c := w.cfg.Load(); c != nil {
				return c.Operator.Wake
			}
			return defaultWake
		},
		Sink: sink.sink, Log: w.Log,
	})
	w.mirror.Subscribe(func(ev mirror.Event) { f.MirrorHandler(ev) })
	fctx, cancel := context.WithCancel(ctx)
	done := make(chan struct{})
	go func() {
		defer close(done)
		f.Run(fctx)
	}()
	return func() { cancel(); <-done }
}
