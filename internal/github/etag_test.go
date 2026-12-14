package github

import (
	"context"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"testing"
	"time"
)

// etagServer answers GETs with an ETag and 304 to a matching If-None-Match.
type etagServer struct {
	mu   sync.Mutex
	seen []string // If-None-Match of each request
}

func (e *etagServer) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	e.mu.Lock()
	e.seen = append(e.seen, r.Header.Get("If-None-Match"))
	e.mu.Unlock()
	if strings.HasPrefix(r.URL.Path, "/search/") {
		w.Header().Set("ETag", `"s"`)
		_, _ = io.WriteString(w, "search")
		return
	}
	if r.Header.Get("If-None-Match") == `"v1"` {
		w.WriteHeader(http.StatusNotModified)
		return
	}
	w.Header().Set("ETag", `"v1"`)
	w.Header().Set("Link", `<next>; rel="next"`)
	_, _ = io.WriteString(w, "body-"+r.URL.RawQuery)
}

func etagRT(t *testing.T) (*retryTransport, *etagServer, string) {
	t.Helper()
	es := &etagServer{}
	srv := httptest.NewServer(es)
	t.Cleanup(srv.Close)
	return newRetryTransport(http.DefaultTransport, time.Second, nil), es, srv.URL
}

func get(t *testing.T, rt *retryTransport, url string, hdr ...string) (*http.Response, string) {
	t.Helper()
	req, _ := http.NewRequestWithContext(context.Background(), http.MethodGet, url, nil)
	for i := 0; i+1 < len(hdr); i += 2 {
		req.Header.Set(hdr[i], hdr[i+1])
	}
	resp, err := rt.RoundTrip(req)
	if err != nil {
		t.Fatal(err)
	}
	b, _ := io.ReadAll(resp.Body)
	_ = resp.Body.Close()
	return resp, string(b)
}

func TestETagSecondGetSendsIfNoneMatch(t *testing.T) {
	rt, es, u := etagRT(t)
	_, b1 := get(t, rt, u+"/x?a=1")
	resp, b2 := get(t, rt, u+"/x?a=1")
	if es.seen[0] != "" || es.seen[1] != `"v1"` {
		t.Errorf("If-None-Match seen = %q", es.seen)
	}
	if resp.StatusCode != 200 || b2 != b1 || resp.Header.Get(NotModifiedHeader) != "true" || resp.Header.Get("Link") == "" {
		t.Errorf("cached response: status %d body %q header %v", resp.StatusCode, b2, resp.Header)
	}
}

func TestETagKeyedByQuery(t *testing.T) {
	rt, es, u := etagRT(t)
	get(t, rt, u+"/x?a=1")
	get(t, rt, u+"/x?a=2")
	if es.seen[1] != "" {
		t.Errorf("different query sent If-None-Match %q", es.seen[1])
	}
}

func TestETagNotStoredForSearchOrOversize(t *testing.T) {
	rt, es, u := etagRT(t)
	get(t, rt, u+"/search/issues")
	get(t, rt, u+"/search/issues")
	if es.seen[1] != "" {
		t.Error("search request was conditional")
	}
	big := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("ETag", `"big"`)
		_, _ = io.WriteString(w, strings.Repeat("x", etagMaxBody+10))
	}))
	t.Cleanup(big.Close)
	_, body := get(t, rt, big.URL+"/b")
	if len(body) != etagMaxBody+10 {
		t.Errorf("oversize body truncated: %d", len(body))
	}
	if _, ok := rt.etags.get(big.URL + "/b\x00"); ok {
		t.Error("oversize body stored")
	}
}

func TestETagCallerHeaderPassesThrough304(t *testing.T) {
	rt, _, u := etagRT(t)
	resp, _ := get(t, rt, u+"/x", "If-None-Match", `"v1"`)
	if resp.StatusCode != http.StatusNotModified {
		t.Errorf("status %d, want 304", resp.StatusCode)
	}
	if st := rt.stats(); st.NotModified != 1 {
		t.Errorf("stats %+v", st)
	}
}

func TestETagEvictsAtCap(t *testing.T) {
	s := newETagStore(2)
	for _, k := range []string{"a", "b", "c"} {
		s.put(k, etagEntry{etag: k})
	}
	if _, ok := s.get("a"); ok {
		t.Error("a not evicted")
	}
	if _, ok := s.get("c"); !ok || len(s.m) != 2 {
		t.Error("c missing or store over cap")
	}
}

func TestRequestStatsCounts(t *testing.T) {
	rt, _, u := etagRT(t)
	get(t, rt, u+"/x")             // REST 200
	get(t, rt, u+"/x")             // REST 304
	get(t, rt, u+"/search/issues") // search
	want := RequestStats{REST: 2, Search: 1, NotModified: 1}
	if got := rt.stats(); got != want {
		t.Errorf("stats = %+v, want %+v", got, want)
	}
}

func TestRequestStatsCountsRetries(t *testing.T) {
	r := newRig(t, time.Minute, status(500), status(200))
	if _, err := r.do(t, context.Background(), "GET", "/x", ""); err != nil {
		t.Fatal(err)
	}
	if got := r.rt.stats(); got.REST != 2 {
		t.Errorf("stats = %+v, want 2 REST", got)
	}
}

func TestETagConcurrent(t *testing.T) {
	rt, _, u := etagRT(t)
	var wg sync.WaitGroup
	for i := 0; i < 16; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for j := 0; j < 10; j++ {
				get(t, rt, fmt.Sprintf("%s/x?q=%d", u, j%3))
			}
		}()
	}
	wg.Wait()
	if st := rt.stats(); st.REST != 160 {
		t.Errorf("REST = %d", st.REST)
	}
}

// ---- HTTP client ----

func issuesJSON(nums ...int) string {
	var parts []string
	for _, n := range nums {
		pr := ""
		if n%2 == 0 {
			pr = `,"pull_request":{"url":"x"}`
		}
		parts = append(parts, fmt.Sprintf(`{"number":%d,"title":"t%d","state":"open"%s}`, n, n, pr))
	}
	return "[" + strings.Join(parts, ",") + "]"
}

func TestListIssuesDelta(t *testing.T) {
	ctx := context.Background()
	var s *stubAPI
	s = newStubAPI(t, map[string]http.HandlerFunc{
		"GET /repos/o/r/issues": func(w http.ResponseWriter, r *http.Request) {
			if r.Header.Get("If-None-Match") == `"e1"` {
				w.WriteHeader(http.StatusNotModified)
				return
			}
			switch r.URL.Query().Get("page") {
			case "1":
				w.Header().Set("ETag", `"e1"`)
				w.Header().Set("Link", fmt.Sprintf(`<%s/repos/o/r/issues?page=2>; rel="next"`, s.URL))
				_, _ = io.WriteString(w, issuesJSON(3, 2))
			case "2":
				w.Header().Set("ETag", `"other"`)
				_, _ = io.WriteString(w, issuesJSON(1))
			}
		},
	})
	h := newTestHTTP(t, s, nil)
	since := time.Date(2026, 1, 2, 3, 4, 5, 0, time.UTC)
	d, err := h.ListIssuesDelta(ctx, since, "")
	if err != nil {
		t.Fatal(err)
	}
	if len(d.Issues) != 3 || d.ETag != `"e1"` || d.NotModified {
		t.Fatalf("delta = %+v", d)
	}
	if !d.Issues[1].IsPR || d.Issues[0].IsPR {
		t.Errorf("PR flags wrong: %+v", d.Issues)
	}
	q := s.reqs[0].Query
	if q.Get("state") != "all" || q.Get("sort") != "updated" || q.Get("direction") != "desc" || q.Get("since") != "2026-01-02T03:04:05Z" {
		t.Errorf("query = %v", q)
	}

	// With the etag: 304 on page 1, nothing else fetched.
	n := len(s.reqs)
	d, err = h.ListIssuesDelta(ctx, since, `"e1"`)
	if err != nil || !d.NotModified || len(d.Issues) != 0 || d.ETag != `"e1"` {
		t.Fatalf("304 delta = %+v, %v", d, err)
	}
	if len(s.reqs) != n+1 {
		t.Errorf("304 made %d requests", len(s.reqs)-n)
	}
	if st := h.RequestStats(); st.NotModified != 1 || st.REST != int64(len(s.reqs)) {
		t.Errorf("stats = %+v, %d requests", st, len(s.reqs))
	}
}

func TestListIssuesDeltaError(t *testing.T) {
	s := newStubAPI(t, map[string]http.HandlerFunc{
		"GET /repos/o/r/issues": func(w http.ResponseWriter, r *http.Request) { w.WriteHeader(http.StatusBadRequest) },
	})
	h := newTestHTTP(t, s, nil)
	if _, err := h.ListIssuesDelta(context.Background(), time.Time{}, ""); err == nil || !strings.Contains(err.Error(), "list issues delta") {
		t.Errorf("err = %v", err)
	}
}

func TestListPRsETag(t *testing.T) {
	ctx := context.Background()
	s := newStubAPI(t, map[string]http.HandlerFunc{
		"GET /repos/o/r/pulls": func(w http.ResponseWriter, r *http.Request) {
			if r.Header.Get("If-None-Match") == `"p1"` {
				w.WriteHeader(http.StatusNotModified)
				return
			}
			w.Header().Set("ETag", `"p1"`)
			_, _ = io.WriteString(w, `[{"number":7,"title":"pr","state":"open"}]`)
		},
	})
	h := newTestHTTP(t, s, nil)
	l, err := h.ListPRsETag(ctx, "")
	if err != nil || len(l.PRs) != 1 || l.PRs[0].Number != 7 || l.ETag != `"p1"` {
		t.Fatalf("list = %+v, %v", l, err)
	}
	if q := s.reqs[0].Query; q.Get("state") != "open" || q.Get("sort") != "updated" || q.Get("direction") != "desc" {
		t.Errorf("query = %v", q)
	}
	l, err = h.ListPRsETag(ctx, `"p1"`)
	if err != nil || !l.NotModified || len(l.PRs) != 0 {
		t.Fatalf("304 list = %+v, %v", l, err)
	}
}

func TestListPRsETagPaginates(t *testing.T) {
	var s *stubAPI
	s = newStubAPI(t, map[string]http.HandlerFunc{
		"GET /repos/o/r/pulls": func(w http.ResponseWriter, r *http.Request) {
			if r.URL.Query().Get("page") == "2" {
				_, _ = io.WriteString(w, `[{"number":2,"title":"b","state":"open"}]`)
				return
			}
			w.Header().Set("ETag", `"p1"`)
			w.Header().Set("Link", fmt.Sprintf(`<%s/repos/o/r/pulls?page=2>; rel="next"`, s.URL))
			_, _ = io.WriteString(w, `[{"number":1,"title":"a","state":"open"}]`)
		},
	})
	h := newTestHTTP(t, s, nil)
	l, err := h.ListPRsETag(context.Background(), "")
	if err != nil || len(l.PRs) != 2 || l.ETag != `"p1"` {
		t.Fatalf("list = %+v, %v", l, err)
	}
}

// Existing callers get identical data from a 304 the transport converted.
func TestHTTPRepeatedGetSendsIfNoneMatch(t *testing.T) {
	var inm []string
	s := newStubAPI(t, map[string]http.HandlerFunc{
		"GET /repos/o/r/issues/5": func(w http.ResponseWriter, r *http.Request) {
			inm = append(inm, r.Header.Get("If-None-Match"))
			if r.Header.Get("If-None-Match") == `"i5"` {
				w.WriteHeader(http.StatusNotModified)
				return
			}
			w.Header().Set("ETag", `"i5"`)
			_, _ = io.WriteString(w, `{"number":5,"title":"five","state":"open"}`)
		},
	})
	h := newTestHTTP(t, s, nil)
	for i := 0; i < 2; i++ {
		is, err := h.GetIssue(context.Background(), 5)
		if err != nil || is.Title != "five" {
			t.Fatalf("call %d: %+v, %v", i, is, err)
		}
	}
	if len(inm) != 2 || inm[0] != "" || inm[1] != `"i5"` {
		t.Errorf("If-None-Match = %q", inm)
	}
}
