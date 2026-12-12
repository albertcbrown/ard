package servecmd

import (
	"context"
	"fmt"
	"log/slog"
	"strings"
	"time"

	"github.com/albertcbrown/ard/internal/config"
	"github.com/albertcbrown/ard/internal/controller"
	"github.com/albertcbrown/ard/internal/github"
	"github.com/albertcbrown/ard/internal/hoststat"
	"github.com/albertcbrown/ard/internal/labels"
	"github.com/albertcbrown/ard/internal/snapshot"
	"github.com/albertcbrown/ard/internal/triage"
)

// snapshotEvents is how many recent log records the command center keeps.
const snapshotEvents = 200

// newSnapshotTaker builds the command center's Snapshot source. The pool and
// the limits book exist only after the startup hooks, so they are looked up
// at Take time; a Take before that sees them as absent. It makes no GitHub
// call: the kill-switch state comes from the controller's last tick.
func (w *wiring) newSnapshotTaker(c *controller.Controller, events *snapshot.Ring) *snapshot.Taker {
	return snapshot.New(snapshot.Sources{
		Pool: func() snapshot.PoolSource {
			if p := w.pool.Load(); p != nil {
				return p
			}
			return nil
		},
		Limits: func() snapshot.LimitSource {
			w.initMu.Lock()
			defer w.initMu.Unlock()
			if w.lim != nil {
				return w.lim
			}
			return nil
		},
		State:   w.Store,
		Control: c,
		Caps:    w.budgetGate(),
		Config:  func() *config.Resolved { return w.cfg.Load() },
		Info:    w.configInfo,
		Override: func() (int, bool) {
			c := w.cfg.Load()
			if c == nil {
				return 0, false
			}
			return w.slots.Active(c.MaxPods)
		},
		Ring:      events,
		Approvals: queueSource{&w.approvals},
		Issues:    w.issues,
		ScannerLast: func(ctx context.Context, name string) (time.Time, bool) {
			if w.Scanners == nil {
				return time.Time{}, false
			}
			db, err := w.Scanners.Get(ctx, name)
			if err != nil {
				return time.Time{}, false
			}
			last, err := db.LastRun(ctx)
			if err != nil {
				return time.Time{}, false
			}
			return last.StartedAt, true
		},
		SessionStart: time.Now(),
		Host:         hostSource(w.host),
		Disk:         diskSource(w.disk),
	})
}

// queueSource adapts the triage approval queue to the snapshot's source.
type queueSource struct{ q *triage.ApprovalQueue }

func (s queueSource) Queue() []snapshot.QueueItem {
	items := s.q.Snapshot()
	out := make([]snapshot.QueueItem, 0, len(items))
	for _, it := range items {
		out = append(out, snapshot.QueueItem{Issue: it.Issue, Title: it.Title, Role: it.Role, PlanURL: it.PlanURL})
	}
	return out
}

// cachingReader fills the command center's open-issues cache from the
// searches the loops already make, so the UI needs no GitHub call of its own.
type cachingReader struct {
	github.Reader
	cache *snapshot.IssueCache
	now   func() time.Time
}

func (r *cachingReader) SearchIssues(ctx context.Context, q string, o github.SearchOpts) ([]github.Issue, error) {
	hits, err := r.Reader.SearchIssues(ctx, q, o)
	if err == nil {
		r.cacheIssues(hits)
	}
	return hits, err
}

// GetIssue passes through and keeps the cache current: a closed issue leaves
// it, an open one has its labels refreshed.
func (r *cachingReader) GetIssue(ctx context.Context, n int) (github.Issue, error) {
	is, err := r.Reader.GetIssue(ctx, n)
	if err == nil {
		r.cacheIssues([]github.Issue{is})
	}
	return is, err
}

// ListIssues passes through and keeps the cache current like GetIssue.
func (r *cachingReader) ListIssues(ctx context.Context, o github.ListIssuesOpts) ([]github.Issue, error) {
	hits, err := r.Reader.ListIssues(ctx, o)
	if err == nil {
		r.cacheIssues(hits)
	}
	return hits, err
}

// cacheIssues removes closed issues from the cache and adds the open ones
// with only their ard: labels.
func (r *cachingReader) cacheIssues(hits []github.Issue) {
	if r.cache == nil {
		return
	}
	var open []snapshot.CachedIssue
	for _, h := range hits {
		if h.IsPR {
			continue
		}
		if h.State == github.StateClosed {
			r.cache.Remove(h.Number)
			continue
		}
		open = append(open, cachedIssue(h))
	}
	r.cache.Add(r.now(), open...)
}

// cachedIssue converts a listed issue for the cache, keeping the ard: labels only.
func cachedIssue(h github.Issue) snapshot.CachedIssue {
	var ard []string
	for _, l := range h.Labels {
		if strings.HasPrefix(strings.ToLower(l), labels.Prefix) {
			ard = append(ard, l)
		}
	}
	return snapshot.CachedIssue{Number: h.Number, Title: h.Title, Body: h.Body, Labels: ard}
}

// startHostSampler starts the host CPU, memory and disk sampler for ~/.ard
// and the bare clone. Under executor k8s the meters are not shown, so it
// returns nil and nothing runs.
func (w *wiring) startHostSampler(ctx context.Context, cfg *config.Resolved, clone string, log *slog.Logger) *hoststat.Sampler {
	if cfg != nil && cfg.Executor == "k8s" {
		return nil
	}
	s := hoststat.NewSampler(hoststat.NewProbe(), []string{w.ardRoot(), clone}, nil, log)
	go s.Run(ctx)
	return s
}

type hostSrc struct{ s *hoststat.Sampler }

func (h hostSrc) Host() hoststat.HostView { return h.s.Latest() }

// hostSource is nil-safe: no sampler means no Sources.Host.
func hostSource(s *hoststat.Sampler) snapshot.HostSource {
	if s == nil {
		return nil
	}
	return hostSrc{s}
}

// BlockedBy passes through and records the blockers for the command center,
// so the UI shows them without a GitHub call of its own.
func (r *cachingReader) BlockedBy(ctx context.Context, n int) ([]github.IssueRef, error) {
	refs, err := r.Reader.BlockedBy(ctx, n)
	if err == nil && r.cache != nil {
		bs := make([]snapshot.Blocker, 0, len(refs))
		for _, ref := range refs {
			name := fmt.Sprintf("#%d", ref.Number)
			if ref.Repo != "" {
				name = fmt.Sprintf("%s#%d", ref.Repo, ref.Number)
			}
			bs = append(bs, snapshot.Blocker{Name: name, State: string(ref.State), Reason: string(ref.StateReason)})
		}
		r.cache.SetBlockers(n, bs)
	}
	return refs, err
}
