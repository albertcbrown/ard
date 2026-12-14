package github

import (
	"bytes"
	"context"
	"errors"
	"io"
	"log/slog"
	"math/rand/v2"
	"net"
	"net/http"
	"strconv"
	"strings"
	"sync"
	"sync/atomic"
	"time"

	"golang.org/x/time/rate"
)

const maxAttempts = 4

// readOnlyTransport refuses every request that could mutate GitHub. It sits
// above auth so that ghinstallation's own token-mint POST (made on its inner
// transport) is unaffected.
type readOnlyTransport struct{ next http.RoundTripper }

func (t readOnlyTransport) RoundTrip(req *http.Request) (*http.Response, error) {
	if req.Method == http.MethodGet {
		return t.next.RoundTrip(req)
	}
	if req.Body != nil {
		_ = req.Body.Close()
	}
	return nil, ErrReadOnly
}

// retryTransport handles rate limits, transient failures and search spacing.
type retryTransport struct {
	next    http.RoundTripper
	maxWait time.Duration
	log     *slog.Logger
	// injectable for tests
	now   func() time.Time
	sleep func(ctx context.Context, d time.Duration) error
	// jitter returns a duration in [0, d/2].
	jitter func(d time.Duration) time.Duration
	// search spaces /search/ requests under GitHub's 30 per minute limit.
	search *rate.Limiter
	// etags caches GET bodies by URL so repeated reads can be conditional.
	etags *etagStore
	// request counters, see stats.
	rest, searches, notModified atomic.Int64
}

func newRetryTransport(next http.RoundTripper, maxWait time.Duration, log *slog.Logger) *retryTransport {
	if log == nil {
		log = slog.New(slog.DiscardHandler)
	}
	return &retryTransport{
		next:    next,
		maxWait: maxWait,
		log:     log,
		now:     time.Now,
		sleep:   sleepCtx,
		jitter: func(d time.Duration) time.Duration {
			return time.Duration(rand.Int64N(int64(d/2) + 1))
		},
		search: rate.NewLimiter(rate.Every(2*time.Second), 5),
		etags:  newETagStore(etagCap),
	}
}

func sleepCtx(ctx context.Context, d time.Duration) error {
	if d <= 0 {
		return ctx.Err()
	}
	tm := time.NewTimer(d)
	defer tm.Stop()
	select {
	case <-ctx.Done():
		return ctx.Err()
	case <-tm.C:
		return nil
	}
}

// stats returns the request counters. Every attempt that reached GitHub
// counts once (retries included): search requests as Search, all others as
// REST. A 304 also counts in NotModified.
func (t *retryTransport) stats() RequestStats {
	return RequestStats{REST: t.rest.Load(), Search: t.searches.Load(), NotModified: t.notModified.Load()}
}

func (t *retryTransport) count(req *http.Request, status int) {
	if strings.HasPrefix(req.URL.Path, "/search/") {
		t.searches.Add(1)
	} else {
		t.rest.Add(1)
	}
	if status == http.StatusNotModified {
		t.notModified.Add(1)
	}
}

const (
	etagCap     = 256
	etagMaxBody = 1 << 20
	// NotModifiedHeader marks a response synthesized from the cache after
	// GitHub answered 304 to a conditional request the transport added.
	NotModifiedHeader = "X-Ard-Not-Modified"
)

// RoundTrip adds If-None-Match for a GET it has an ETag for and turns the
// resulting 304 back into the cached 200, so callers see the same data. A
// request that already carries If-None-Match is passed through untouched.
func (t *retryTransport) RoundTrip(req *http.Request) (*http.Response, error) {
	if req.Method != http.MethodGet || strings.HasPrefix(req.URL.Path, "/search/") || req.Header.Get("If-None-Match") != "" {
		return t.roundTrip(req)
	}
	key := req.URL.String() + "\x00" + req.Header.Get("Accept")
	cached, have := t.etags.get(key)
	if have {
		req = req.Clone(req.Context())
		req.Header.Set("If-None-Match", cached.etag)
	}
	resp, err := t.roundTrip(req)
	if err != nil {
		return nil, err
	}
	switch {
	case resp.StatusCode == http.StatusNotModified && have:
		_ = resp.Body.Close()
		h := resp.Header.Clone()
		for _, k := range []string{"Link", "Content-Type", "Etag"} {
			if v := cached.header.Values(k); len(v) > 0 {
				h[k] = append([]string(nil), v...)
			}
		}
		h.Set(NotModifiedHeader, "true")
		resp.Header = h
		resp.StatusCode = http.StatusOK
		resp.Status = "200 OK"
		resp.Body = io.NopCloser(bytes.NewReader(cached.body))
		resp.ContentLength = int64(len(cached.body))
	case resp.StatusCode == http.StatusOK && resp.Header.Get("ETag") != "":
		body, err := io.ReadAll(io.LimitReader(resp.Body, etagMaxBody+1))
		if err != nil {
			_ = resp.Body.Close()
			return nil, err
		}
		if len(body) <= etagMaxBody {
			_ = resp.Body.Close()
			resp.Body = io.NopCloser(bytes.NewReader(body))
			h := http.Header{}
			for _, k := range []string{"Link", "Content-Type"} {
				if v := resp.Header.Values(k); len(v) > 0 {
					h[k] = append([]string(nil), v...)
				}
			}
			t.etags.put(key, etagEntry{etag: resp.Header.Get("ETag"), body: body, header: h})
		} else {
			resp.Body = &multiBody{Reader: io.MultiReader(bytes.NewReader(body), resp.Body), Closer: resp.Body}
		}
	}
	return resp, nil
}

type multiBody struct {
	io.Reader
	io.Closer
}

type etagEntry struct {
	etag   string
	body   []byte
	header http.Header
}

// etagStore is a mutex-guarded LRU of GET responses.
type etagStore struct {
	mu    sync.Mutex
	cap   int
	order []string // least recently used first
	m     map[string]etagEntry
}

func newETagStore(cap int) *etagStore {
	return &etagStore{cap: cap, m: map[string]etagEntry{}}
}

func (s *etagStore) touch(key string) {
	for i, k := range s.order {
		if k == key {
			s.order = append(s.order[:i], s.order[i+1:]...)
			break
		}
	}
	s.order = append(s.order, key)
}

func (s *etagStore) get(key string) (etagEntry, bool) {
	s.mu.Lock()
	defer s.mu.Unlock()
	e, ok := s.m[key]
	if ok {
		s.touch(key)
	}
	return e, ok
}

func (s *etagStore) put(key string, e etagEntry) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.m[key] = e
	s.touch(key)
	for len(s.order) > s.cap {
		delete(s.m, s.order[0])
		s.order = s.order[1:]
	}
}

func (t *retryTransport) roundTrip(req *http.Request) (*http.Response, error) {
	ctx := req.Context()
	if strings.HasPrefix(req.URL.Path, "/search/") {
		if err := t.search.Wait(ctx); err != nil {
			return nil, err
		}
	}
	idempotent := req.Method == http.MethodGet || req.Method == http.MethodHead
	rewindable := req.Body == nil || req.Body == http.NoBody || req.GetBody != nil
	secondaryWaits := 0
	var serverBackoff time.Duration = time.Second

	for attempt := 1; ; attempt++ {
		r := req
		if attempt > 1 && req.GetBody != nil && req.Body != nil && req.Body != http.NoBody {
			body, err := req.GetBody()
			if err != nil {
				return nil, err
			}
			r = req.Clone(ctx)
			r.Body = body
		}
		start := t.now()
		resp, err := t.next.RoundTrip(r)
		dur := t.now().Sub(start)
		last := attempt >= maxAttempts

		if err != nil {
			t.log.Debug("github request", "method", req.Method, "path", req.URL.Path, "err", err.Error(), "attempt", attempt)
			if !idempotent || last || ctx.Err() != nil || !isTimeout(err) {
				return nil, err
			}
			d := serverBackoff + t.jitter(serverBackoff)
			serverBackoff *= 2
			t.log.Warn("github request timed out; retrying", "path", req.URL.Path, "wait", d.String())
			if err := t.sleep(ctx, d); err != nil {
				return nil, err
			}
			continue
		}
		t.count(req, resp.StatusCode)
		t.log.Debug("github request", "method", req.Method, "path", req.URL.Path, "status", resp.StatusCode,
			"duration", dur.String(), "ratelimit_remaining", resp.Header.Get("X-RateLimit-Remaining"), "attempt", attempt)

		switch {
		case resp.StatusCode == http.StatusForbidden || resp.StatusCode == http.StatusTooManyRequests:
			body, rerr := io.ReadAll(io.LimitReader(resp.Body, 1<<20))
			_ = resp.Body.Close()
			if rerr != nil {
				return nil, rerr
			}
			resp.Body = io.NopCloser(bytes.NewReader(body))
			rl, ok := classifyRateLimit(resp.StatusCode, resp.Header, body, t.now(), secondaryWaits)
			if !ok {
				return resp, nil
			}
			if !rewindable {
				return resp, nil
			}
			if rl.wait > t.maxWait || last {
				return nil, &RateLimitError{ResetAt: t.now().Add(rl.wait), Secondary: rl.secondary}
			}
			if rl.secondary && !rl.explicit {
				secondaryWaits++
			}
			t.log.Warn("github rate limited; waiting", "path", req.URL.Path, "wait", rl.wait.String(), "secondary", rl.secondary)
			if err := t.sleep(ctx, rl.wait); err != nil {
				return nil, err
			}
		case idempotent && !last && (resp.StatusCode == 500 || resp.StatusCode == 502 || resp.StatusCode == 503 || resp.StatusCode == 504):
			_, _ = io.Copy(io.Discard, io.LimitReader(resp.Body, 1<<20))
			_ = resp.Body.Close()
			d := serverBackoff + t.jitter(serverBackoff)
			serverBackoff *= 2
			t.log.Warn("github server error; retrying", "path", req.URL.Path, "status", resp.StatusCode, "wait", d.String())
			if err := t.sleep(ctx, d); err != nil {
				return nil, err
			}
		default:
			return resp, nil
		}
	}
}

func isTimeout(err error) bool {
	var ne net.Error
	return errors.As(err, &ne) && ne.Timeout()
}

type rateLimit struct {
	wait      time.Duration
	secondary bool
	explicit  bool // wait came from a header rather than a default
}

// classifyRateLimit decides whether a 403/429 is a rate limit and how long to
// wait. secondaryWaits counts earlier header-less secondary waits (for
// doubling).
func classifyRateLimit(status int, h http.Header, body []byte, now time.Time, secondaryWaits int) (rateLimit, bool) {
	if status != http.StatusForbidden && status != http.StatusTooManyRequests {
		return rateLimit{}, false
	}
	if h.Get("X-RateLimit-Remaining") == "0" {
		if reset, err := strconv.ParseInt(h.Get("X-RateLimit-Reset"), 10, 64); err == nil {
			wait := time.Unix(reset, 0).Sub(now)
			if wait < 0 {
				wait = 0
			}
			return rateLimit{wait: wait + time.Second, explicit: true}, true
		}
	}
	if ra := h.Get("Retry-After"); ra != "" {
		if secs, err := strconv.Atoi(ra); err == nil && secs >= 0 {
			return rateLimit{wait: time.Duration(secs) * time.Second, secondary: true, explicit: true}, true
		}
	}
	if status == http.StatusTooManyRequests || bytes.Contains(bytes.ToLower(body), []byte("secondary rate limit")) {
		return rateLimit{wait: 60 * time.Second << secondaryWaits, secondary: true}, true
	}
	return rateLimit{}, false
}
