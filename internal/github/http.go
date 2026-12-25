package github

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"log/slog"
	"net/http"
	"net/url"
	"sort"
	"strconv"
	"strings"
	"sync"
	"time"

	gogh "github.com/google/go-github/v88/github"
)

const defaultBaseURL = "https://api.github.com/"

// Config configures New.
type Config struct {
	Repo       Repo
	Auth       Auth
	BaseURL    string        // default https://api.github.com/; tests point it at httptest
	ReadOnly   bool          // refuse every non-GET request with ErrReadOnly (set under --dry-run)
	MaxWait    time.Duration // longest rate-limit sleep before giving up; default 2m
	Timeout    time.Duration // per HTTP request; default 30s
	Log        *slog.Logger
	HTTPClient *http.Client // base transport for tests; default http.DefaultTransport

	sleep func(ctx context.Context, d time.Duration) error // tests only
}

// HTTP is the real Client, backed by go-github behind a layered transport:
// read-only guard, retry/rate-limit handling, per-attempt timeout, auth.
type HTTP struct {
	repo    Repo
	auth    Auth
	baseURL string
	cfg     Config
	httpc   *http.Client
	gh      *gogh.Client
	retry   *retryTransport

	idMu sync.Mutex
	id   *Identity
}

var _ Client = (*HTTP)(nil)

// New validates cfg and builds a client. It makes no network call.
func New(cfg Config) (*HTTP, error) {
	if cfg.Repo.Owner == "" || cfg.Repo.Name == "" {
		return nil, errors.New("github: Config.Repo is required")
	}
	if cfg.Auth == nil {
		return nil, ErrNoCredentials
	}
	if cfg.BaseURL == "" {
		cfg.BaseURL = defaultBaseURL
	}
	if !strings.HasSuffix(cfg.BaseURL, "/") {
		cfg.BaseURL += "/"
	}
	if cfg.MaxWait <= 0 {
		cfg.MaxWait = 2 * time.Minute
	}
	if cfg.Timeout <= 0 {
		cfg.Timeout = 30 * time.Second
	}
	base := http.DefaultTransport
	if cfg.HTTPClient != nil && cfg.HTTPClient.Transport != nil {
		base = cfg.HTTPClient.Transport
	}
	if app, ok := cfg.Auth.(*AppAuth); ok {
		app.configure(cfg.Repo, cfg.BaseURL)
	}
	authRT, err := cfg.Auth.Transport(base)
	if err != nil {
		return nil, fmt.Errorf("github: auth: %w", err)
	}
	h := &HTTP{repo: cfg.Repo, auth: cfg.Auth, baseURL: cfg.BaseURL, cfg: cfg}
	h.httpc = newAPIClient(h.wrap(authRT))
	if _, err := url.Parse(cfg.BaseURL); err != nil {
		return nil, fmt.Errorf("github: parse BaseURL: %w", err)
	}
	gc, err := gogh.NewClient(gogh.WithHTTPClient(h.httpc), gogh.WithURLs(&cfg.BaseURL, nil), gogh.WithUserAgent("ard"))
	if err != nil {
		return nil, fmt.Errorf("github: new client: %w", err)
	}
	h.gh = gc
	return h, nil
}

// wrap builds readOnly -> retry -> timeout -> inner.
func (h *HTTP) wrap(inner http.RoundTripper) http.RoundTripper {
	rt := http.RoundTripper(timeoutTransport{next: inner, d: h.cfg.Timeout})
	retry := newRetryTransport(rt, h.cfg.MaxWait, h.cfg.Log)
	if h.cfg.sleep != nil {
		retry.sleep = h.cfg.sleep
	}
	h.retry = retry
	rt = retry
	if h.cfg.ReadOnly {
		rt = readOnlyTransport{next: rt}
	}
	return rt
}

// timeoutTransport bounds each attempt (not the retries or sleeps between them).
type timeoutTransport struct {
	next http.RoundTripper
	d    time.Duration
}

func (t timeoutTransport) RoundTrip(req *http.Request) (*http.Response, error) {
	ctx, cancel := context.WithTimeout(req.Context(), t.d)
	resp, err := t.next.RoundTrip(req.WithContext(ctx))
	if err != nil {
		cancel()
		return nil, err
	}
	resp.Body = &cancelBody{ReadCloser: resp.Body, cancel: cancel}
	return resp, nil
}

type cancelBody struct {
	io.ReadCloser
	cancel context.CancelFunc
}

func (b *cancelBody) Close() error {
	err := b.ReadCloser.Close()
	b.cancel()
	return err
}

// ---- error mapping ----

// httpStatus extracts the HTTP status and message from a go-github error.
func httpStatus(err error) (status int, msg string, ok bool) {
	var er *gogh.ErrorResponse
	if errors.As(err, &er) && er.Response != nil {
		m := er.Message
		for _, e := range er.Errors {
			switch {
			case e.Message != "":
				m += "; " + e.Message
			case e.Code != "":
				m += "; " + e.Field + " " + e.Code
			}
		}
		return er.Response.StatusCode, m, true
	}
	return 0, "", false
}

func isAlreadyExists(err error) bool {
	var er *gogh.ErrorResponse
	if errors.As(err, &er) {
		for _, e := range er.Errors {
			if e.Code == "already_exists" {
				return true
			}
		}
	}
	return false
}

// mapErr turns a go-github or transport error into ard's error vocabulary and
// adds context. Callers handle operation-specific statuses before calling it.
func mapErr(op string, err error) error {
	if err == nil {
		return nil
	}
	var rl *RateLimitError
	if errors.As(err, &rl) || errors.Is(err, ErrReadOnly) || errors.Is(err, context.Canceled) {
		return fmt.Errorf("github: %s: %w", op, err)
	}
	var grl *gogh.RateLimitError
	if errors.As(err, &grl) {
		return fmt.Errorf("github: %s: %w", op, &RateLimitError{ResetAt: grl.Rate.Reset.Time})
	}
	var arl *gogh.AbuseRateLimitError
	if errors.As(err, &arl) {
		e := &RateLimitError{Secondary: true}
		if arl.RetryAfter != nil {
			e.ResetAt = time.Now().Add(*arl.RetryAfter)
		}
		return fmt.Errorf("github: %s: %w", op, e)
	}
	var rerr *gogh.RedirectionError
	if errors.As(err, &rerr) {
		return fmt.Errorf("github: %s: %w", op, &HTTPError{Status: rerr.StatusCode, Message: "unexpected redirect to " + redirectPath(rerr.Location)})
	}
	if status, msg, ok := httpStatus(err); ok {
		switch status {
		case http.StatusUnauthorized:
			return fmt.Errorf("github: %s: %w: %s", op, ErrUnauthorized, msg)
		case http.StatusForbidden:
			return fmt.Errorf("github: %s: %w: %s", op, ErrForbidden, msg)
		case http.StatusNotFound, http.StatusGone:
			return fmt.Errorf("github: %s: %w: %s", op, ErrNotFound, msg)
		}
		return fmt.Errorf("github: %s: %w", op, &HTTPError{Status: status, Message: msg})
	}
	return fmt.Errorf("github: %s: %w", op, err)
}

// refuseRedirect makes every http.Client in this package return a 3xx response
// as it is. Following one would turn a write into a GET, replay it into another
// repository, or carry credentials to another host (the auth headers are added
// inside the transport, so Go's cross-host Authorization strip never applies).
func refuseRedirect(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }

// newAPIClient returns an http.Client over rt that never follows redirects.
func newAPIClient(rt http.RoundTripper) *http.Client {
	return &http.Client{Transport: rt, CheckRedirect: refuseRedirect}
}

// fail is mapErr for repo-scoped calls: a refused redirect is classified by
// probing the repository (see "Guardrails" in the proposal). n > 0 means the op
// names an issue or PR number. nil in, nil out.
func (h *HTTP) fail(ctx context.Context, op string, n int, err error) error {
	var rerr *gogh.RedirectionError
	if err == nil || !errors.As(err, &rerr) {
		return mapErr(op, err)
	}
	return fmt.Errorf("github: %s: %w", op, h.classifyRedirect(ctx, n, rerr))
}

// classifyRedirect decides what a refused redirect means. Only positive
// evidence that an issue now lives in another repository reads as not found;
// everything else is an error the caller cannot mistake for "gone".
func (h *HTTP) classifyRedirect(ctx context.Context, n int, rerr *gogh.RedirectionError) error {
	// The probe must not call fail (no recursion).
	repo, _, err := h.gh.Repositories.Get(ctx, h.o(), h.r())
	if err != nil {
		var probe *gogh.RedirectionError
		if errors.As(err, &probe) {
			return h.movedError(ctx, probe)
		}
		pe := mapErr("check repository", err)
		if errors.Is(pe, ErrNotFound) {
			// An outage or permission glitch must not read as "issue gone".
			return &HTTPError{Status: rerr.StatusCode, Message: "unexpected redirect to " + redirectPath(rerr.Location) + "; repository check: " + pe.Error()}
		}
		return pe
	}
	if n > 0 {
		base, _ := url.Parse(h.baseURL)
		id, to, ok := redirectTarget(rerr.Location, base)
		other := (id != 0 && repo.GetID() != 0 && id != repo.GetID()) ||
			(to != (Repo{}) && !strings.EqualFold(to.String(), h.repo.String()))
		if ok && other {
			return fmt.Errorf("%w: issue moved to another repository (%s)", ErrNotFound, redirectPath(rerr.Location))
		}
	}
	return &HTTPError{Status: rerr.StatusCode, Message: "unexpected redirect to " + redirectPath(rerr.Location)}
}

// movedError builds the error for a configured repository that redirects. It
// resolves the new name best-effort and never follows the move.
func (h *HTTP) movedError(ctx context.Context, rerr *gogh.RedirectionError) *RepoMovedError {
	e := &RepoMovedError{Repo: h.repo, Location: redirectPath(rerr.Location)}
	base, _ := url.Parse(h.baseURL)
	id, to, ok := redirectTarget(rerr.Location, base)
	switch {
	case !ok:
	case to != (Repo{}):
		e.To = to
	case id != 0:
		if r, _, err := h.gh.Repositories.GetByID(ctx, id); err == nil {
			if to, err := ParseRepo(r.GetFullName()); err == nil {
				e.To = to
			}
		}
	}
	return e
}

// redirectTarget strips the BaseURL path prefix (GHES "/api/v3") and parses
// "repositories/<id>/..." or "repos/<owner>/<name>/...". ok is false for another
// host or an unknown shape.
func redirectTarget(loc, base *url.URL) (repoID int64, repo Repo, ok bool) {
	if loc == nil || base == nil {
		return 0, Repo{}, false
	}
	if loc.Host != "" && !strings.EqualFold(loc.Host, base.Host) {
		return 0, Repo{}, false
	}
	p := loc.Path
	if prefix := strings.TrimRight(base.Path, "/"); prefix != "" {
		if !strings.HasPrefix(p, prefix+"/") {
			return 0, Repo{}, false
		}
		p = strings.TrimPrefix(p, prefix)
	}
	parts := strings.Split(strings.Trim(p, "/"), "/")
	switch {
	case len(parts) >= 2 && parts[0] == "repositories":
		id, err := strconv.ParseInt(parts[1], 10, 64)
		if err != nil || id <= 0 {
			return 0, Repo{}, false
		}
		return id, Repo{}, true
	case len(parts) >= 3 && parts[0] == "repos" && parts[1] != "" && parts[2] != "":
		r, err := ParseRepo(parts[1] + "/" + parts[2])
		if err != nil {
			return 0, Repo{}, false
		}
		return 0, r, true
	}
	return 0, Repo{}, false
}

// redirectPath is the path only, never the query or host, and capped.
func redirectPath(loc *url.URL) string {
	if loc == nil || loc.Path == "" {
		return "<none>"
	}
	p := loc.Path
	if len(p) > 200 {
		p = p[:200]
	}
	return p
}

func is404(err error) bool {
	s, _, ok := httpStatus(err)
	return ok && s == http.StatusNotFound
}

func statusIs(err error, code int) bool {
	s, _, ok := httpStatus(err)
	return ok && s == code
}

// ---- pagination ----

// paginate calls fetch with page 1, 2, ... until the next page is 0 or max
// items are collected (max 0 = unlimited).
func paginate[T any](max int, fetch func(page int) ([]T, int, error)) ([]T, error) {
	var out []T
	for page := 1; page != 0; {
		items, next, err := fetch(page)
		if err != nil {
			return nil, err
		}
		out = append(out, items...)
		if max > 0 && len(out) >= max {
			return out[:max], nil
		}
		page = next
	}
	return out, nil
}

func nextPage(r *gogh.Response) int {
	if r == nil {
		return 0
	}
	return r.NextPage
}

func (h *HTTP) o() string { return h.repo.Owner }
func (h *HTTP) r() string { return h.repo.Name }

// ---- Reader ----

// Identity returns the authenticated actor, resolving it on first use and caching it afterwards. For App auth it returns the app's bot user (slug + "[bot]"); for token auth it returns the token's user.
func (h *HTTP) Identity(ctx context.Context) (Identity, error) {
	h.idMu.Lock()
	defer h.idMu.Unlock()
	if h.id != nil {
		return *h.id, nil
	}
	var id Identity
	switch h.auth.Kind() {
	case AuthApp:
		app, ok := h.auth.(*AppAuth)
		if !ok {
			return Identity{}, errors.New("github: identity: unsupported app auth")
		}
		jwtRT, err := app.appsTransport(h.baseTransport())
		if err != nil {
			return Identity{}, err
		}
		jc, err := gogh.NewClient(gogh.WithHTTPClient(newAPIClient(h.wrap(jwtRT))), gogh.WithURLs(&h.baseURL, nil), gogh.WithUserAgent("ard"))
		if err != nil {
			return Identity{}, err
		}
		a, _, err := jc.Apps.Get(ctx, "")
		if err != nil {
			return Identity{}, mapErr("identity: get app", err)
		}
		bot := a.GetSlug() + "[bot]"
		u, _, err := h.gh.Users.Get(ctx, bot)
		if err != nil {
			return Identity{}, mapErr("identity: get bot user", err)
		}
		id = Identity{Login: bot, ID: u.GetID(), Kind: AuthApp}
	default:
		u, _, err := h.gh.Users.Get(ctx, "")
		if err != nil {
			return Identity{}, mapErr("identity: get user", err)
		}
		id = Identity{Login: u.GetLogin(), ID: u.GetID(), Kind: AuthToken}
	}
	h.id = &id
	return id, nil
}

func (h *HTTP) baseTransport() http.RoundTripper {
	if h.cfg.HTTPClient != nil && h.cfg.HTTPClient.Transport != nil {
		return h.cfg.HTTPClient.Transport
	}
	return http.DefaultTransport
}

// GetIssue returns issue n (a pull request also answers here). Failures are classified by h.fail with the issue number.
func (h *HTTP) GetIssue(ctx context.Context, n int) (Issue, error) {
	i, _, err := h.gh.Issues.Get(ctx, h.o(), h.r(), n)
	if err != nil {
		return Issue{}, h.fail(ctx, fmt.Sprintf("get issue %d", n), n, err)
	}
	return issueFrom(i), nil
}

// ListIssues returns issues of the repository. The state defaults to StateOpen.
// It filters by o.Labels (all must match) and o.Since, and skips pull requests
// unless o.IncludePRs is set. It pages 100 at a time and stops at o.Max when
// that is above 0.
func (h *HTTP) ListIssues(ctx context.Context, o ListIssuesOpts) ([]Issue, error) {
	state := o.State
	if state == "" {
		state = StateOpen
	}
	opts := &gogh.IssueListByRepoOptions{State: string(state), Labels: o.Labels, Since: o.Since}
	opts.ListOptions.PerPage = 100
	var out []Issue
	for page := 1; page != 0; {
		opts.ListOptions.Page = page
		items, resp, err := h.gh.Issues.ListByRepo(ctx, h.o(), h.r(), opts)
		if err != nil {
			return nil, h.fail(ctx, "list issues", 0, err)
		}
		for _, i := range items {
			if i.IsPullRequest() && !o.IncludePRs {
				continue
			}
			out = append(out, issueFrom(i))
			if o.Max > 0 && len(out) >= o.Max {
				return out, nil
			}
		}
		page = nextPage(resp)
	}
	return out, nil
}

// RequestStats reports the requests this client has sent to GitHub, by type.
func (h *HTTP) RequestStats() RequestStats { return h.retry.stats() }

// conditionalPages GETs path with query q and follows Link headers, decoding
// each page into a slice and passing it to add. etag is sent on page 1 only. A
// 304 on page 1 reports notModified. The page 1 ETag is returned.
func conditionalPages[T any](ctx context.Context, h *HTTP, path string, q url.Values, etag string, add func([]T)) (newETag string, notModified bool, err error) {
	for page := 1; page != 0; {
		q.Set("page", strconv.Itoa(page))
		req, err := h.gh.NewRequest(ctx, http.MethodGet, path+"?"+q.Encode(), nil)
		if err != nil {
			return "", false, err
		}
		if page == 1 && etag != "" {
			req.Header.Set("If-None-Match", etag)
		}
		var items []T
		resp, err := h.gh.Do(req, &items)
		if resp != nil && resp.StatusCode == http.StatusNotModified && page == 1 {
			return etag, true, nil
		}
		if err != nil {
			return "", false, err
		}
		if page == 1 {
			newETag = resp.Header.Get("ETag")
		}
		add(items)
		page = nextPage(resp)
	}
	return newETag, false, nil
}

// ListIssuesDelta implements Reader.
func (h *HTTP) ListIssuesDelta(ctx context.Context, since time.Time, etag string) (IssuesDelta, error) {
	q := url.Values{"state": {"all"}, "sort": {"updated"}, "direction": {"desc"}, "per_page": {"100"}}
	if !since.IsZero() {
		q.Set("since", since.UTC().Format(time.RFC3339))
	}
	var out IssuesDelta
	var err error
	out.ETag, out.NotModified, err = conditionalPages(ctx, h, "repos/"+h.o()+"/"+h.r()+"/issues", q, etag, func(items []*gogh.Issue) {
		for _, i := range items {
			out.Issues = append(out.Issues, issueFrom(i))
		}
	})
	if err != nil {
		return IssuesDelta{}, h.fail(ctx, "list issues delta", 0, err)
	}
	return out, nil
}

// ListPRsETag implements Reader.
func (h *HTTP) ListPRsETag(ctx context.Context, etag string) (PRList, error) {
	// Sorted by update time, newest first, so any change to an open PR alters
	// page 1 and therefore page 1's ETag.
	q := url.Values{"state": {"open"}, "sort": {"updated"}, "direction": {"desc"}, "per_page": {"100"}}
	var out PRList
	var err error
	out.ETag, out.NotModified, err = conditionalPages(ctx, h, "repos/"+h.o()+"/"+h.r()+"/pulls", q, etag, func(items []*gogh.PullRequest) {
		for _, p := range items {
			out.PRs = append(out.PRs, prFrom(p))
		}
	})
	if err != nil {
		return PRList{}, h.fail(ctx, "list PRs", 0, err)
	}
	return out, nil
}

// SearchIssues runs q as an issue search scoped to this repository (it
// prepends "repo:owner/name "), returning at most o.Max results (default 100,
// capped at 1000) ordered by o.Sort and o.Order. Failures go through h.fail.
func (h *HTTP) SearchIssues(ctx context.Context, q string, o SearchOpts) ([]Issue, error) {
	max := o.Max
	if max <= 0 {
		max = 100
	}
	if max > 1000 {
		max = 1000
	}
	full := "repo:" + h.repo.String() + " " + q
	opts := &gogh.SearchOptions{Sort: o.Sort, Order: o.Order}
	opts.PerPage = 100
	items, err := paginate(max, func(page int) ([]Issue, int, error) {
		opts.Page = page
		res, resp, err := h.gh.Search.Issues(ctx, full, opts)
		if err != nil {
			return nil, 0, err
		}
		out := make([]Issue, 0, len(res.Issues))
		for _, i := range res.Issues {
			out = append(out, issueFrom(i))
		}
		return out, nextPage(resp), nil
	})
	if err != nil {
		return nil, h.fail(ctx, "search issues", 0, err)
	}
	return items, nil
}

// ListComments returns every comment on issue or pull request n, all pages, oldest first. A non-zero since limits it to comments updated at or after that time.
func (h *HTTP) ListComments(ctx context.Context, n int, since time.Time) ([]Comment, error) {
	opts := &gogh.IssueListCommentsOptions{}
	opts.PerPage = 100
	if !since.IsZero() {
		opts.Since = &since
	}
	items, err := paginate(0, func(page int) ([]Comment, int, error) {
		opts.Page = page
		cs, resp, err := h.gh.Issues.ListComments(ctx, h.o(), h.r(), n, opts)
		if err != nil {
			return nil, 0, err
		}
		out := make([]Comment, len(cs))
		for i, c := range cs {
			out[i] = commentFrom(c)
		}
		return out, nextPage(resp), nil
	})
	return items, h.fail(ctx, fmt.Sprintf("list comments %d", n), n, err)
}

// ListTimeline returns every timeline event of issue or PR n, oldest first, following all pages.
func (h *HTTP) ListTimeline(ctx context.Context, n int) ([]TimelineEvent, error) {
	opts := &gogh.ListOptions{PerPage: 100}
	items, err := paginate(0, func(page int) ([]TimelineEvent, int, error) {
		opts.Page = page
		ts, resp, err := h.gh.Issues.ListIssueTimeline(ctx, h.o(), h.r(), n, opts)
		if err != nil {
			return nil, 0, err
		}
		out := make([]TimelineEvent, len(ts))
		for i, t := range ts {
			out[i] = timelineFrom(t)
		}
		return out, nextPage(resp), nil
	})
	return items, h.fail(ctx, fmt.Sprintf("list timeline %d", n), n, err)
}

// depWire is the shape of an issue in the dependency and sub-issue endpoints.
type depWire struct {
	Number      int       `json:"number"`
	Title       string    `json:"title"`
	State       string    `json:"state"`
	StateReason string    `json:"state_reason"`
	PullRequest *struct{} `json:"pull_request"`
	Repository  *struct {
		FullName string `json:"full_name"`
	} `json:"repository"`
}

func (h *HTTP) ref(w depWire) IssueRef {
	r := IssueRef{Number: w.Number, Title: w.Title, IsPR: w.PullRequest != nil, State: State(w.State), StateReason: StateReason(w.StateReason)}
	if w.Repository != nil && !strings.EqualFold(w.Repository.FullName, h.repo.String()) {
		r.Repo = w.Repository.FullName
	}
	return r
}

// listRefs follows every page of a raw issue-list endpoint under issue n.
// GitHub's dependency endpoints have no typed go-github call, so these are raw
// requests through the same client (rate limiting and error mapping apply).
func (h *HTTP) listRefs(ctx context.Context, n int, suffix, what string) ([]IssueRef, error) {
	items, err := paginate(0, func(page int) ([]IssueRef, int, error) {
		path := fmt.Sprintf("repos/%s/%s/issues/%d/%s?per_page=100&page=%d", h.o(), h.r(), n, suffix, page)
		req, err := h.gh.NewRequest(ctx, http.MethodGet, path, nil)
		if err != nil {
			return nil, 0, err
		}
		var ws []depWire
		resp, err := h.gh.Do(req, &ws)
		if err != nil {
			return nil, 0, err
		}
		out := make([]IssueRef, len(ws))
		for i, w := range ws {
			out[i] = h.ref(w)
		}
		return out, nextPage(resp), nil
	})
	return items, h.fail(ctx, fmt.Sprintf("%s %d", what, n), n, err)
}

// BlockedBy returns the issues that block n, following all pages.
func (h *HTTP) BlockedBy(ctx context.Context, n int) ([]IssueRef, error) {
	return h.listRefs(ctx, n, "dependencies/blocked_by", "list blocked by")
}

// Blocking returns the issues that n blocks, following all pages.
func (h *HTTP) Blocking(ctx context.Context, n int) ([]IssueRef, error) {
	return h.listRefs(ctx, n, "dependencies/blocking", "list blocking")
}

// SubIssues returns the sub-issues of n, following all pages.
func (h *HTTP) SubIssues(ctx context.Context, n int) ([]IssueRef, error) {
	return h.listRefs(ctx, n, "sub_issues", "list sub-issues")
}

// ParentIssue returns the parent of n, or nil when it has none (a 404).
func (h *HTTP) ParentIssue(ctx context.Context, n int) (*IssueRef, error) {
	path := fmt.Sprintf("repos/%s/%s/issues/%d/parent", h.o(), h.r(), n)
	req, err := h.gh.NewRequest(ctx, http.MethodGet, path, nil)
	if err != nil {
		return nil, err
	}
	var w depWire
	if _, err := h.gh.Do(req, &w); err != nil {
		if is404(err) {
			return nil, nil
		}
		return nil, h.fail(ctx, fmt.Sprintf("get parent %d", n), n, err)
	}
	r := h.ref(w)
	return &r, nil
}

// AddBlockedBy marks issue n as blocked by the issue blocker of this
// repository. The API takes the blocker's numeric issue id, so it is looked up
// first. Adding a link that exists is a conflict from GitHub, reported as
// ErrConflict or ErrValidation by the shared error mapping.
func (h *HTTP) AddBlockedBy(ctx context.Context, n, blocker int) error {
	b, err := h.GetIssue(ctx, blocker)
	if err != nil {
		return err
	}
	path := fmt.Sprintf("repos/%s/%s/issues/%d/dependencies/blocked_by", h.o(), h.r(), n)
	req, err := h.gh.NewRequest(ctx, http.MethodPost, path, map[string]int64{"issue_id": b.ID})
	if err != nil {
		return err
	}
	_, err = h.gh.Do(req, nil)
	return h.fail(ctx, fmt.Sprintf("add blocked by %d on %d", blocker, n), n, err)
}

// DeleteBlockedBy removes the link that makes issue n blocked by blocker. The
// API takes the blocker's numeric issue id, so it is looked up first. A 404
// from the DELETE means the link is already gone and is success.
func (h *HTTP) DeleteBlockedBy(ctx context.Context, n, blocker int) error {
	b, err := h.GetIssue(ctx, blocker)
	if err != nil {
		return err
	}
	path := fmt.Sprintf("repos/%s/%s/issues/%d/dependencies/blocked_by/%d", h.o(), h.r(), n, b.ID)
	req, err := h.gh.NewRequest(ctx, http.MethodDelete, path, nil)
	if err != nil {
		return err
	}
	_, err = h.gh.Do(req, nil)
	if is404(err) {
		return nil
	}
	return h.fail(ctx, fmt.Sprintf("delete blocked by %d on %d", blocker, n), n, err)
}

// ListLabels returns every label of the repository, following all pages.
func (h *HTTP) ListLabels(ctx context.Context) ([]Label, error) {
	opts := &gogh.ListOptions{PerPage: 100}
	items, err := paginate(0, func(page int) ([]Label, int, error) {
		opts.Page = page
		ls, resp, err := h.gh.Issues.ListLabels(ctx, h.o(), h.r(), opts)
		if err != nil {
			return nil, 0, err
		}
		out := make([]Label, len(ls))
		for i, l := range ls {
			out[i] = labelFrom(l)
		}
		return out, nextPage(resp), nil
	})
	return items, h.fail(ctx, "list labels", 0, err)
}

// GetPermission returns login's permission level on the repository. A 404 from GitHub is reported as Level "none" with a nil error.
func (h *HTTP) GetPermission(ctx context.Context, login string) (Permission, error) {
	p, _, err := h.gh.Repositories.GetPermissionLevel(ctx, h.o(), h.r(), login)
	if err != nil {
		if is404(err) {
			return Permission{Level: "none"}, nil
		}
		return Permission{}, h.fail(ctx, "get permission "+login, 0, err)
	}
	return Permission{Level: p.GetPermission(), Role: p.GetRoleName()}, nil
}

// GetPR returns pull request n, including MergedBy, which list calls omit.
func (h *HTTP) GetPR(ctx context.Context, n int) (PullRequest, error) {
	p, _, err := h.gh.PullRequests.Get(ctx, h.o(), h.r(), n)
	if err != nil {
		return PullRequest{}, h.fail(ctx, fmt.Sprintf("get PR %d", n), n, err)
	}
	return prFrom(p), nil
}

// ListPRs lists pull requests in the repository, filtered by o. State defaults
// to open; Head is a branch name that is prefixed with the repository owner.
// It returns every page.
func (h *HTTP) ListPRs(ctx context.Context, o ListPRsOpts) ([]PullRequest, error) {
	state := o.State
	if state == "" {
		state = StateOpen
	}
	opts := &gogh.PullRequestListOptions{State: string(state), Base: o.Base}
	if o.Head != "" {
		opts.Head = h.o() + ":" + o.Head
	}
	opts.PerPage = 100
	items, err := paginate(0, func(page int) ([]PullRequest, int, error) {
		opts.Page = page
		ps, resp, err := h.gh.PullRequests.List(ctx, h.o(), h.r(), opts)
		if err != nil {
			return nil, 0, err
		}
		out := make([]PullRequest, len(ps))
		for i, p := range ps {
			out[i] = prFrom(p)
		}
		return out, nextPage(resp), nil
	})
	return items, h.fail(ctx, "list PRs", 0, err)
}

// ListPRFiles returns every file changed by pull request n, following all pages.
func (h *HTTP) ListPRFiles(ctx context.Context, n int) ([]PRFile, error) {
	opts := &gogh.ListOptions{PerPage: 100}
	items, err := paginate(0, func(page int) ([]PRFile, int, error) {
		opts.Page = page
		fs, resp, err := h.gh.PullRequests.ListFiles(ctx, h.o(), h.r(), n, opts)
		if err != nil {
			return nil, 0, err
		}
		out := make([]PRFile, len(fs))
		for i, f := range fs {
			out[i] = prFileFrom(f)
		}
		return out, nextPage(resp), nil
	})
	return items, h.fail(ctx, fmt.Sprintf("list PR files %d", n), n, err)
}

// ListReviewComments returns all review (line) comments on pull request n,
// across all pages.
func (h *HTTP) ListReviewComments(ctx context.Context, n int) ([]ReviewComment, error) {
	opts := &gogh.PullRequestListCommentsOptions{}
	opts.PerPage = 100
	items, err := paginate(0, func(page int) ([]ReviewComment, int, error) {
		opts.Page = page
		cs, resp, err := h.gh.PullRequests.ListComments(ctx, h.o(), h.r(), n, opts)
		if err != nil {
			return nil, 0, err
		}
		out := make([]ReviewComment, len(cs))
		for i, c := range cs {
			out[i] = reviewCommentFrom(c)
		}
		return out, nextPage(resp), nil
	})
	return items, h.fail(ctx, fmt.Sprintf("list review comments %d", n), n, err)
}

// ListReviews returns all reviews on pull request n, across all pages.
func (h *HTTP) ListReviews(ctx context.Context, n int) ([]Review, error) {
	opts := &gogh.ListOptions{PerPage: 100}
	items, err := paginate(0, func(page int) ([]Review, int, error) {
		opts.Page = page
		rs, resp, err := h.gh.PullRequests.ListReviews(ctx, h.o(), h.r(), n, opts)
		if err != nil {
			return nil, 0, err
		}
		out := make([]Review, len(rs))
		for i, r := range rs {
			out[i] = reviewFrom(r)
		}
		return out, nextPage(resp), nil
	})
	return items, h.fail(ctx, fmt.Sprintf("list reviews %d", n), n, err)
}

// rulesUnavailable reports whether err is GitHub saying the rules API does not
// exist for this repository: a 404, or the plan/visibility 403. A permissions
// 403 ("Resource not accessible by integration") is not, and stays an error.
func rulesUnavailable(err error) bool {
	if errors.Is(err, ErrNotFound) {
		return true
	}
	if !errors.Is(err, ErrForbidden) {
		return false
	}
	m := strings.ToLower(err.Error())
	return strings.Contains(m, "upgrade to github pro") || strings.Contains(m, "make this repository public")
}

// RequiredChecks reads the required status checks of the rules that apply to
// branch, following all pages. When the first page fails because the rules API
// is unavailable (see rulesUnavailable) it returns an empty result with
// Available false and no error; other failures are errors. Rule types it does
// not evaluate (workflows, code scanning, required deployments) are listed,
// sorted, in Unevaluated.
func (h *HTTP) RequiredChecks(ctx context.Context, branch string) (RequiredChecksResult, error) {
	opts := &gogh.ListOptions{PerPage: 100}
	failedPage := 0
	unevaluated := map[string]bool{}
	items, err := paginate(0, func(page int) ([]RequiredCheck, int, error) {
		opts.Page = page
		rules, resp, err := h.gh.Repositories.ListRulesForBranch(ctx, h.o(), h.r(), branch, opts)
		if err != nil {
			failedPage = page
			return nil, 0, err
		}
		var out []RequiredCheck
		if rules != nil {
			if len(rules.Workflows) > 0 {
				unevaluated["workflows"] = true
			}
			if len(rules.CodeScanning) > 0 {
				unevaluated["code_scanning"] = true
			}
			if len(rules.RequiredDeployments) > 0 {
				unevaluated["required_deployments"] = true
			}
			for _, rule := range rules.RequiredStatusChecks {
				if rule == nil {
					continue
				}
				for _, c := range rule.Parameters.RequiredStatusChecks {
					if c != nil {
						out = append(out, RequiredCheck{Context: c.Context, IntegrationID: c.GetIntegrationID()})
					}
				}
			}
		}
		return out, nextPage(resp), nil
	})
	if err != nil {
		err = h.fail(ctx, fmt.Sprintf("required checks of %q", branch), 0, err)
		// Only a failure on the first page means "no rules API"; a later page
		// failing after page 1 read fine is an ordinary error.
		if failedPage <= 1 && rulesUnavailable(err) {
			return RequiredChecksResult{}, nil
		}
		return RequiredChecksResult{}, err
	}
	res := RequiredChecksResult{Available: true, Checks: normalizeChecks(items)}
	for k := range unevaluated {
		res.Unevaluated = append(res.Unevaluated, k)
	}
	sort.Strings(res.Unevaluated)
	return res, nil
}

// ListCheckRuns returns the latest check run per check on sha (filter=latest), across all pages.
func (h *HTTP) ListCheckRuns(ctx context.Context, sha string) ([]CheckRun, error) {
	opts := &gogh.ListCheckRunsOptions{Filter: gogh.Ptr("latest"), ListOptions: gogh.ListOptions{PerPage: 100}}
	items, err := paginate(0, func(page int) ([]CheckRun, int, error) {
		opts.Page = page
		res, resp, err := h.gh.Checks.ListCheckRunsForRef(ctx, h.o(), h.r(), sha, opts)
		if err != nil {
			return nil, 0, err
		}
		out := make([]CheckRun, len(res.CheckRuns))
		for i, r := range res.CheckRuns {
			out[i] = CheckRun{Name: r.GetName(), AppID: r.GetApp().GetID(), Status: r.GetStatus(), Conclusion: r.GetConclusion(), ID: r.GetID(), CompletedAt: r.GetCompletedAt().Time}
		}
		return out, nextPage(resp), nil
	})
	return items, h.fail(ctx, fmt.Sprintf("list check runs of %s", sha), 0, err)
}

// ListCommitStatuses returns the latest status per context on sha, across all pages. It reads the list endpoint rather than the combined status because only it carries each status's creator. A missing permission is an error (ErrForbidden), never "none".
func (h *HTTP) ListCommitStatuses(ctx context.Context, sha string) ([]CommitStatus, error) {
	// The list endpoint, not the combined status: only it carries each
	// status's creator, which a rule pinned to an App needs. It returns every
	// status newest first, so the first per context is the latest.
	opts := &gogh.ListOptions{PerPage: 100}
	items, err := paginate(0, func(page int) ([]CommitStatus, int, error) {
		opts.Page = page
		res, resp, err := h.gh.Repositories.ListStatuses(ctx, h.o(), h.r(), sha, opts)
		if err != nil {
			return nil, 0, err
		}
		out := make([]CommitStatus, len(res))
		for i, s := range res {
			out[i] = CommitStatus{Context: s.GetContext(), State: s.GetState(), UpdatedAt: s.GetUpdatedAt().Time, Creator: s.GetCreator().GetLogin(), CreatorType: s.GetCreator().GetType()}
		}
		return out, nextPage(resp), nil
	})
	if err != nil {
		return nil, h.fail(ctx, fmt.Sprintf("list commit statuses of %s", sha), 0, err)
	}
	return latestPerContext(items), nil
}

// latestPerContext keeps each context's newest status. Statuses arrive newest
// first, but UpdatedAt decides, so the order of pages never matters.
func latestPerContext(all []CommitStatus) []CommitStatus {
	idx := map[string]int{}
	var out []CommitStatus
	for _, s := range all {
		i, seen := idx[s.Context]
		if !seen {
			idx[s.Context] = len(out)
			out = append(out, s)
			continue
		}
		if s.UpdatedAt.After(out[i].UpdatedAt) {
			out[i] = s
		}
	}
	return out
}

// AppID resolves an App's numeric id from its slug by calling GetApp.
func (h *HTTP) AppID(ctx context.Context, slug string) (int64, error) {
	app, err := h.GetApp(ctx, slug)
	return app.ID, err
}

// GetApp reads an App's public data (GET /apps/{slug}), including the permissions it requests.
func (h *HTTP) GetApp(ctx context.Context, slug string) (AppInfo, error) {
	app, _, err := h.gh.Apps.Get(ctx, slug)
	if err != nil {
		return AppInfo{}, h.fail(ctx, fmt.Sprintf("get app %s", slug), 0, err)
	}
	out := AppInfo{ID: app.GetID(), Slug: app.GetSlug()}
	if app.Permissions != nil {
		b, err := json.Marshal(app.Permissions)
		if err == nil {
			_ = json.Unmarshal(b, &out.Permissions)
		}
	}
	return out, nil
}

// ListRulesets returns the repository's active branch rulesets, fetching each one in full because the list omits bypass actors, conditions and rules.
func (h *HTTP) ListRulesets(ctx context.Context) ([]Ruleset, error) {
	opts := &gogh.RepositoryListRulesetsOptions{ListOptions: gogh.ListOptions{PerPage: 100}}
	stubs, err := paginate(0, func(page int) ([]*gogh.RepositoryRuleset, int, error) {
		opts.Page = page
		rs, resp, err := h.gh.Repositories.GetAllRulesets(ctx, h.o(), h.r(), opts)
		return rs, nextPage(resp), err
	})
	if err != nil {
		return nil, h.fail(ctx, "list rulesets", 0, err)
	}
	var out []Ruleset
	for _, st := range stubs {
		if st == nil || st.Enforcement != gogh.RulesetEnforcementActive || st.Target == nil || *st.Target != gogh.RulesetTargetBranch {
			continue
		}
		// The list omits bypass actors, conditions and rules.
		rs, _, err := h.gh.Repositories.GetRuleset(ctx, h.o(), h.r(), st.GetID(), false)
		if err != nil {
			return nil, h.fail(ctx, fmt.Sprintf("get ruleset %d", st.GetID()), 0, err)
		}
		r := Ruleset{ID: rs.GetID(), Name: rs.Name, Target: "branch", Enforcement: string(rs.Enforcement)}
		if rs.Conditions != nil && rs.Conditions.RefName != nil {
			r.Branches = rs.Conditions.RefName.Include
			r.Exclude = rs.Conditions.RefName.Exclude
		}
		if rs.Rules != nil {
			if b, err := json.Marshal(rs.Rules); err == nil {
				var rules []struct {
					Type string `json:"type"`
				}
				if json.Unmarshal(b, &rules) == nil {
					for _, x := range rules {
						r.Rules = append(r.Rules, x.Type)
					}
				}
			}
		}
		for _, a := range rs.BypassActors {
			if a == nil {
				continue
			}
			r.Bypass = append(r.Bypass, BypassActor{ActorType: deref(a.ActorType), ActorID: a.GetActorID(), Mode: deref(a.BypassMode)})
		}
		out = append(out, r)
	}
	return out, nil
}

// GetMergeSettings reads which merge methods (rebase, squash, merge commit) the repository allows.
func (h *HTTP) GetMergeSettings(ctx context.Context) (MergeSettings, error) {
	repo, _, err := h.gh.Repositories.Get(ctx, h.o(), h.r())
	if err != nil {
		return MergeSettings{}, h.fail(ctx, "get repository", 0, err)
	}
	return MergeSettings{AllowRebaseMerge: repo.GetAllowRebaseMerge(), AllowSquashMerge: repo.GetAllowSquashMerge(), AllowMergeCommit: repo.GetAllowMergeCommit()}, nil
}

// GetVariable reads an Actions repository variable. found is false, with a nil error, when the variable does not exist.
func (h *HTTP) GetVariable(ctx context.Context, name string) (string, bool, error) {
	v, _, err := h.gh.Actions.GetRepoVariable(ctx, h.o(), h.r(), name)
	if err != nil {
		err = h.fail(ctx, "get variable "+name, 0, err)
		if errors.Is(err, ErrNotFound) {
			return "", false, nil
		}
		return "", false, err
	}
	return v.Value, true, nil
}

// ---- Writer ----

// CreateIssue creates an issue with the given title and body, adding the labels when any are set, and returns it.
func (h *HTTP) CreateIssue(ctx context.Context, in NewIssue) (Issue, error) {
	req := &gogh.IssueRequest{Title: &in.Title, Body: &in.Body}
	if len(in.Labels) > 0 {
		req.Labels = &in.Labels
	}
	i, _, err := h.gh.Issues.Create(ctx, h.o(), h.r(), req)
	if err != nil {
		return Issue{}, h.fail(ctx, "create issue", 0, err)
	}
	return issueFrom(i), nil
}

// UpdateIssue edits issue n: it sets the title and body from u and, when set,
// its state and state reason (close with reason, reopen).
func (h *HTTP) UpdateIssue(ctx context.Context, n int, u IssueUpdate) error {
	req := &gogh.IssueRequest{Title: u.Title, Body: u.Body}
	if u.State != nil {
		s := string(*u.State)
		req.State = &s
	}
	if u.StateReason != nil {
		s := string(*u.StateReason)
		req.StateReason = &s
	}
	_, _, err := h.gh.Issues.Edit(ctx, h.o(), h.r(), n, req)
	return h.fail(ctx, fmt.Sprintf("update issue %d", n), n, err)
}

// PinIssue pins issue n to the repository through the GraphQL pinIssue mutation.
// It looks the issue up first to get its node id.
func (h *HTTP) PinIssue(ctx context.Context, n int) error {
	is, err := h.GetIssue(ctx, n)
	if err != nil {
		return err
	}
	return mapErr(fmt.Sprintf("pin issue %d", n), h.graphql(ctx, pinIssueMutation, map[string]any{"id": is.NodeID}, nil))
}

// AddLabels adds the labels to issue n. It does nothing when labels is empty.
func (h *HTTP) AddLabels(ctx context.Context, n int, labels ...string) error {
	if len(labels) == 0 {
		return nil
	}
	_, _, err := h.gh.Issues.AddLabelsToIssue(ctx, h.o(), h.r(), n, labels)
	return h.fail(ctx, fmt.Sprintf("add labels %d", n), n, err)
}

// RemoveLabel removes label from issue n. A missing label (404) is not an
// error, so the call is idempotent.
func (h *HTTP) RemoveLabel(ctx context.Context, n int, label string) error {
	_, err := h.gh.Issues.RemoveLabelForIssue(ctx, h.o(), h.r(), n, label)
	if err != nil && is404(err) {
		return nil
	}
	return h.fail(ctx, fmt.Sprintf("remove label %d", n), n, err)
}

// CreateLabel creates a label with the given name, color and description. It returns an error wrapping ErrConflict when the label already exists.
func (h *HTTP) CreateLabel(ctx context.Context, l Label) error {
	_, _, err := h.gh.Issues.CreateLabel(ctx, h.o(), h.r(), &gogh.Label{Name: &l.Name, Color: &l.Color, Description: &l.Description})
	if err != nil && isAlreadyExists(err) {
		return fmt.Errorf("github: create label %q: %w", l.Name, ErrConflict)
	}
	return h.fail(ctx, fmt.Sprintf("create label %q", l.Name), 0, err)
}

// UpdateLabel edits the label called name with the name, colour and
// description from l; an empty l.Name keeps name.
func (h *HTTP) UpdateLabel(ctx context.Context, name string, l Label) error {
	if l.Name == "" {
		l.Name = name
	}
	_, _, err := h.gh.Issues.EditLabel(ctx, h.o(), h.r(), name, &gogh.Label{Name: &l.Name, Color: &l.Color, Description: &l.Description})
	return h.fail(ctx, fmt.Sprintf("update label %q", name), 0, err)
}

// CreateComment posts body as a new comment on issue n and returns the created Comment.
func (h *HTTP) CreateComment(ctx context.Context, n int, body string) (Comment, error) {
	c, _, err := h.gh.Issues.CreateComment(ctx, h.o(), h.r(), n, &gogh.IssueComment{Body: &body})
	if err != nil {
		return Comment{}, h.fail(ctx, fmt.Sprintf("create comment %d", n), n, err)
	}
	return commentFrom(c), nil
}

// CreatePR opens a pull request from in.Head into in.Base, as a draft when in.Draft is set, and returns it.
func (h *HTTP) CreatePR(ctx context.Context, in NewPR) (PullRequest, error) {
	req := &gogh.NewPullRequest{Title: &in.Title, Body: &in.Body, Head: &in.Head, Base: &in.Base}
	if in.Draft {
		req.Draft = &in.Draft
	}
	p, _, err := h.gh.PullRequests.Create(ctx, h.o(), h.r(), req)
	if err != nil {
		return PullRequest{}, h.fail(ctx, "create PR", 0, err)
	}
	return prFrom(p), nil
}

// UpdatePR edits the title and body of pull request n from u.
func (h *HTTP) UpdatePR(ctx context.Context, n int, u PRUpdate) error {
	_, _, err := h.gh.PullRequests.Edit(ctx, h.o(), h.r(), n, &gogh.PullRequest{Title: u.Title, Body: u.Body})
	return h.fail(ctx, fmt.Sprintf("update PR %d", n), n, err)
}

// MarkReady takes pull request n out of draft through the GraphQL markPullRequestReadyForReview mutation, looking up its node ID first.
func (h *HTTP) MarkReady(ctx context.Context, n int) error {
	pr, err := h.GetPR(ctx, n)
	if err != nil {
		return err
	}
	return mapErr(fmt.Sprintf("mark PR %d ready", n), h.graphql(ctx, markReadyMutation, map[string]any{"id": pr.NodeID}, nil))
}

// CreateReview posts a COMMENT review on pull request n, with optional body, commit SHA and inline comments (side defaults to RIGHT), and returns the review id.
func (h *HTTP) CreateReview(ctx context.Context, n int, in ReviewInput) (int64, error) {
	ev := "COMMENT"
	req := &gogh.PullRequestReviewRequest{Event: &ev}
	if in.Body != "" {
		req.Body = &in.Body
	}
	if in.CommitSHA != "" {
		req.CommitID = &in.CommitSHA
	}
	for _, c := range in.Comments {
		side := c.Side
		if side == "" {
			side = "RIGHT"
		}
		path, line, body := c.Path, c.Line, c.Body
		req.Comments = append(req.Comments, &gogh.DraftReviewComment{Path: &path, Line: &line, Side: &side, Body: &body})
	}
	rv, _, err := h.gh.PullRequests.CreateReview(ctx, h.o(), h.r(), n, req)
	if err != nil {
		return 0, h.fail(ctx, fmt.Sprintf("create review %d", n), n, err)
	}
	return rv.GetID(), nil
}

// UpdateBranch asks GitHub to merge the base branch into the head branch of
// pull request n, provided its head is still expectedHeadSHA. A 202 (update
// queued) is success; a 422 returns an error wrapping ErrConflict.
func (h *HTTP) UpdateBranch(ctx context.Context, n int, expectedHeadSHA string) error {
	_, _, err := h.gh.PullRequests.UpdateBranch(ctx, h.o(), h.r(), n, &gogh.PullRequestBranchUpdateOptions{ExpectedHeadSHA: &expectedHeadSHA})
	if err != nil {
		var accepted *gogh.AcceptedError
		if errors.As(err, &accepted) {
			return nil // 202: the update was queued
		}
		if statusIs(err, http.StatusUnprocessableEntity) {
			return fmt.Errorf("github: update branch %d: %w", n, ErrConflict)
		}
	}
	return h.fail(ctx, fmt.Sprintf("update branch %d", n), n, err)
}

// MergePR squash-merges pull request n, guarded by in.SHA so only the reviewed
// head is merged. An empty SHA is rejected. A 405 maps to ErrNotMergeable and a
// 409 to ErrConflict; a response that reports the PR as not merged is also
// ErrNotMergeable.
func (h *HTTP) MergePR(ctx context.Context, n int, in MergeInput) (MergeResult, error) {
	if in.SHA == "" {
		return MergeResult{}, fmt.Errorf("github: merge PR %d: head SHA is required", n)
	}
	res, _, err := h.gh.PullRequests.Merge(ctx, h.o(), h.r(), n, in.Message,
		&gogh.PullRequestOptions{CommitTitle: in.Title, SHA: in.SHA, MergeMethod: "squash"})
	if err != nil {
		switch {
		case statusIs(err, http.StatusMethodNotAllowed):
			return MergeResult{}, fmt.Errorf("github: merge PR %d: %w", n, ErrNotMergeable)
		case statusIs(err, http.StatusConflict):
			return MergeResult{}, fmt.Errorf("github: merge PR %d: %w", n, ErrConflict)
		}
		return MergeResult{}, h.fail(ctx, fmt.Sprintf("merge PR %d", n), n, err)
	}
	if !res.GetMerged() {
		return MergeResult{}, fmt.Errorf("github: merge PR %d: %w: %s", n, ErrNotMergeable, res.GetMessage())
	}
	return MergeResult{SHA: res.GetSHA()}, nil
}

// DeleteBranch deletes the branch ref; a branch that is already gone is not an error.
func (h *HTTP) DeleteBranch(ctx context.Context, branch string) error {
	_, err := h.gh.Git.DeleteRef(ctx, h.o(), h.r(), "heads/"+branch)
	if err != nil && (is404(err) || statusIs(err, http.StatusUnprocessableEntity)) {
		if s, msg, _ := httpStatus(err); s == http.StatusNotFound || strings.Contains(msg, "Reference does not exist") {
			return nil
		}
	}
	return h.fail(ctx, fmt.Sprintf("delete branch %q", branch), 0, err)
}

func deref[T ~string](p *T) string {
	if p == nil {
		return ""
	}
	return string(*p)
}

// SetVariable creates or updates an Actions repository variable. It is
// deliberately not part of Writer: only the effect layer calls it, with the
// operator's token, because the App cannot write variables.
func (h *HTTP) SetVariable(ctx context.Context, name, value string) error {
	v := &gogh.ActionsVariable{Name: name, Value: value}
	_, err := h.gh.Actions.UpdateRepoVariable(ctx, h.o(), h.r(), v)
	if err == nil {
		return nil
	}
	err = h.fail(ctx, "set variable "+name, 0, err)
	if !errors.Is(err, ErrNotFound) {
		return err
	}
	if _, err := h.gh.Actions.CreateRepoVariable(ctx, h.o(), h.r(), v); err != nil {
		return h.fail(ctx, "create variable "+name, 0, err)
	}
	return nil
}
