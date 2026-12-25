// Package fake is a stateful, concurrency-safe in-memory github.Client for
// unit tests. It mirrors the GitHub behaviours the conformance suite asserts
// (see clienttest) and records every Writer call.
package fake

import (
	"context"
	"crypto/sha256"
	"errors"
	"fmt"
	"regexp"
	"sort"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/albertcbrown/ard/internal/github"
)

// Call is one recorded Writer invocation.
type Call struct {
	Method string
	Args   []any
}

// Option configures New.
type Option func(*state)

// WithIdentity sets the identity returned by Identity and used to attribute
// writes. The default login is "ard-test[bot]".
func WithIdentity(id github.Identity) Option { return func(s *state) { s.identity = id } }

// WithClock replaces time.Now.
func WithClock(now func() time.Time) Option { return func(s *state) { s.now = now } }

type item struct {
	issue        github.Issue
	isPR         bool
	draft        bool
	merged       bool
	mergedBy     string
	headRef      string
	headSHA      string
	baseRef      string
	mergeSt      string
	comments     []github.Comment
	timeline     []github.TimelineEvent
	files        []github.PRFile
	reviews      []github.ReviewComment
	reviewList   []github.Review
	mergeUnknown bool
}

type state struct {
	mu           sync.Mutex
	identity     github.Identity
	now          func() time.Time
	next         int
	nextID       int64
	items        map[int]*item
	labels       map[string]github.Label
	perms        map[string]github.Permission
	branches     map[string]bool
	pinned       map[int]bool
	writes       []Call
	fail         map[string][]error
	required     map[string]github.RequiredChecksResult
	runs         map[string][]github.CheckRun
	statuses     map[string][]github.CommitStatus
	apps         map[string]int64
	appInfo      map[string]github.AppInfo
	rulesets     []github.Ruleset
	merge        github.MergeSettings
	vars         map[string]string
	blocked      map[int][]github.IssueRef
	blockedCalls map[int]int
	deps         map[string]map[int][]github.IssueRef // kind (blocking, parent, sub) -> n -> refs
	depCalls     map[string]map[int]int
}

// Fake implements github.Client. Methods on the value returned by As attribute
// writes to a different actor but share all state.
type Fake struct {
	s     *state
	actor github.Identity
}

var _ github.Client = (*Fake)(nil)

// New returns an empty fake repository.
func New(opts ...Option) *Fake {
	s := &state{
		identity:     github.Identity{Login: "ard-test[bot]", ID: 1000, Kind: github.AuthApp},
		now:          time.Now,
		next:         1,
		nextID:       1,
		items:        map[int]*item{},
		labels:       map[string]github.Label{},
		perms:        map[string]github.Permission{},
		branches:     map[string]bool{},
		pinned:       map[int]bool{},
		fail:         map[string][]error{},
		required:     map[string]github.RequiredChecksResult{},
		runs:         map[string][]github.CheckRun{},
		statuses:     map[string][]github.CommitStatus{},
		apps:         map[string]int64{"github-actions": 15368},
		appInfo:      map[string]github.AppInfo{},
		merge:        github.MergeSettings{AllowRebaseMerge: true, AllowSquashMerge: true, AllowMergeCommit: true},
		vars:         map[string]string{},
		blocked:      map[int][]github.IssueRef{},
		blockedCalls: map[int]int{},
		deps:         map[string]map[int][]github.IssueRef{},
		depCalls:     map[string]map[int]int{},
	}
	for _, o := range opts {
		o(s)
	}
	return &Fake{s: s, actor: s.identity}
}

// As returns a client sharing this fake's state whose writes are attributed to login.
func (f *Fake) As(login string) github.Client {
	return &Fake{s: f.s, actor: github.Identity{Login: login, Kind: github.AuthToken}}
}

// ---- seeding (bypasses the write log) ----

// SeedIssue adds an issue; Number 0 takes the next number. It returns the number.
func (f *Fake) SeedIssue(is github.Issue) int {
	f.s.mu.Lock()
	defer f.s.mu.Unlock()
	it := &item{issue: is}
	f.s.seed(it)
	return it.issue.Number
}

// SeedPR adds a pull request (and its issue view); Number 0 takes the next number.
func (f *Fake) SeedPR(pr github.PullRequest) int {
	f.s.mu.Lock()
	defer f.s.mu.Unlock()
	it := &item{
		isPR: true, draft: pr.Draft, merged: pr.Merged, mergedBy: pr.MergedBy,
		headRef: pr.HeadRef, headSHA: pr.HeadSHA, baseRef: pr.BaseRef, mergeSt: pr.MergeableState,
		issue: github.Issue{
			Number: pr.Number, NodeID: pr.NodeID, Title: pr.Title, Body: pr.Body, State: pr.State,
			Author: pr.Author, Labels: pr.Labels, IsPR: true, URL: pr.URL,
		},
	}
	if it.baseRef == "" {
		it.baseRef = "main"
	}
	if it.mergeSt == "" {
		it.mergeSt = "clean"
	}
	f.s.seed(it)
	if it.headRef != "" {
		f.s.branches[it.headRef] = true
	}
	return it.issue.Number
}

// SeedComment appends a comment to issue or PR n without a timeline event.
func (f *Fake) SeedComment(n int, c github.Comment) {
	f.s.mu.Lock()
	defer f.s.mu.Unlock()
	it := f.s.must(n)
	if c.ID == 0 {
		c.ID = f.s.id()
	}
	if c.CreatedAt.IsZero() {
		c.CreatedAt = f.s.now()
	}
	it.comments = append(it.comments, c)
}

// SeedTimeline appends a raw timeline event.
func (f *Fake) SeedTimeline(n int, ev github.TimelineEvent) {
	f.s.mu.Lock()
	defer f.s.mu.Unlock()
	if ev.CreatedAt.IsZero() {
		ev.CreatedAt = f.s.now()
	}
	it := f.s.must(n)
	it.timeline = append(it.timeline, ev)
}

// SetPermission sets a user's collaborator permission.
func (f *Fake) SetPermission(login string, p github.Permission) {
	f.s.mu.Lock()
	defer f.s.mu.Unlock()
	f.s.perms[login] = p
}

// SetPRFiles sets the files changed by PR n.
func (f *Fake) SetPRFiles(n int, files []github.PRFile) {
	f.s.mu.Lock()
	defer f.s.mu.Unlock()
	f.s.must(n).files = append([]github.PRFile(nil), files...)
}

// SetRequiredChecks sets the required status checks of branch (rules readable).
func (f *Fake) SetRequiredChecks(branch string, cs ...github.RequiredCheck) {
	f.s.mu.Lock()
	defer f.s.mu.Unlock()
	f.s.required[branch] = github.RequiredChecksResult{Available: true, Checks: append([]github.RequiredCheck(nil), cs...)}
}

// SetUnevaluatedRules records rule types the fake reports as present but not
// evaluated on branch (see RequiredChecksResult.Unevaluated).
func (f *Fake) SetUnevaluatedRules(branch string, kinds ...string) {
	f.s.mu.Lock()
	defer f.s.mu.Unlock()
	r := f.s.required[branch]
	r.Available = true
	r.Unevaluated = append([]string(nil), kinds...)
	f.s.required[branch] = r
}

// SeedReview adds a submitted review to PR n, as a human's would appear. A zero
// SubmittedAt takes the fake's clock; a zero ID takes the next id.
func (f *Fake) SeedReview(n int, r github.Review) {
	f.s.mu.Lock()
	defer f.s.mu.Unlock()
	it := f.s.must(n)
	if r.ID == 0 {
		r.ID = f.s.id()
	}
	if r.SubmittedAt.IsZero() {
		r.SubmittedAt = f.s.now()
	}
	it.reviewList = append(it.reviewList, r)
}

// SetMergeableUnknown makes PR n report Mergeable nil, as GitHub does while it
// computes the result.
func (f *Fake) SetMergeableUnknown(n int, unknown bool) {
	f.s.mu.Lock()
	defer f.s.mu.Unlock()
	f.s.must(n).mergeUnknown = unknown
}

// SetRulesUnavailable makes RequiredChecks report no rules API for branch, as
// a free-plan private repository does.
func (f *Fake) SetRulesUnavailable(branch string) {
	f.s.mu.Lock()
	defer f.s.mu.Unlock()
	f.s.required[branch] = github.RequiredChecksResult{}
}

// SetCheckRuns sets the check runs reported on sha.
func (f *Fake) SetCheckRuns(sha string, rs ...github.CheckRun) {
	f.s.mu.Lock()
	defer f.s.mu.Unlock()
	f.s.runs[sha] = append([]github.CheckRun(nil), rs...)
}

// SetCommitStatuses sets the commit statuses reported on sha.
func (f *Fake) SetCommitStatuses(sha string, ss ...github.CommitStatus) {
	f.s.mu.Lock()
	defer f.s.mu.Unlock()
	f.s.statuses[sha] = append([]github.CommitStatus(nil), ss...)
}

// SetAppID sets the id AppID reports for slug.
func (f *Fake) SetAppID(slug string, id int64) {
	f.s.mu.Lock()
	defer f.s.mu.Unlock()
	f.s.apps[slug] = id
}

// SetRulesets sets the active branch rulesets ListRulesets reports.
func (f *Fake) SetRulesets(rs ...github.Ruleset) {
	f.s.mu.Lock()
	defer f.s.mu.Unlock()
	f.s.rulesets = append([]github.Ruleset(nil), rs...)
}

// SetMergeSettings sets what GetMergeSettings reports.
func (f *Fake) SetMergeSettings(m github.MergeSettings) {
	f.s.mu.Lock()
	defer f.s.mu.Unlock()
	f.s.merge = m
}

// SetApp sets the data GetApp reports for slug (and the id AppID reports).
func (f *Fake) SetApp(slug string, a github.AppInfo) {
	f.s.mu.Lock()
	defer f.s.mu.Unlock()
	a.Slug = slug
	f.s.appInfo[slug] = a
	f.s.apps[slug] = a.ID
}

// SetVariable sets an Actions repository variable.
func (f *Fake) SetVariable(name, value string) {
	f.s.mu.Lock()
	defer f.s.mu.Unlock()
	f.s.vars[name] = value
}

// SetMergeableState sets PR n's mergeable_state.
func (f *Fake) SetMergeableState(n int, st string) {
	f.s.mu.Lock()
	defer f.s.mu.Unlock()
	f.s.must(n).mergeSt = st
}

// SetHeadSHA moves PR n's head, as a push would.
func (f *Fake) SetHeadSHA(n int, sha string) {
	f.s.mu.Lock()
	defer f.s.mu.Unlock()
	f.s.must(n).headSHA = sha
}

// ---- inspection and faults ----

// Writes returns every Writer call, in order. Seeds are excluded.
func (f *Fake) Writes() []Call {
	f.s.mu.Lock()
	defer f.s.mu.Unlock()
	return append([]Call(nil), f.s.writes...)
}

// FailNext makes the next call of method return err, once. Calls queue.
func (f *Fake) FailNext(method string, err error) {
	f.s.mu.Lock()
	defer f.s.mu.Unlock()
	f.s.fail[method] = append(f.s.fail[method], err)
}

// Pinned reports whether issue n is pinned.
func (f *Fake) Pinned(n int) bool {
	f.s.mu.Lock()
	defer f.s.mu.Unlock()
	return f.s.pinned[n]
}

// TransferIssue mirrors GitHub moving issue n to another repository: every
// later call on n returns ErrNotFound and n leaves lists and search. Numbers
// are not reused. It bypasses the write log and panics on a PR or unknown n.
func (f *Fake) TransferIssue(n int) {
	f.s.mu.Lock()
	defer f.s.mu.Unlock()
	if it := f.s.must(n); it.isPR {
		panic(fmt.Sprintf("fake: #%d is a pull request and cannot be transferred", n))
	}
	delete(f.s.items, n)
	delete(f.s.pinned, n)
}

// ---- internals ----

func (s *state) id() int64 { s.nextID++; return s.nextID }

func (s *state) seed(it *item) {
	is := &it.issue
	if is.Number == 0 {
		is.Number = s.next
	}
	if is.Number >= s.next {
		s.next = is.Number + 1
	}
	if is.State == "" {
		is.State = github.StateOpen
	}
	now := s.now()
	if is.CreatedAt.IsZero() {
		is.CreatedAt = now
	}
	if is.UpdatedAt.IsZero() {
		is.UpdatedAt = is.CreatedAt
	}
	if is.NodeID == "" {
		is.NodeID = fmt.Sprintf("NODE_%d", is.Number)
	}
	if is.URL == "" {
		is.URL = fmt.Sprintf("https://github.com/fake/repo/issues/%d", is.Number)
	}
	is.Labels = append([]string(nil), is.Labels...)
	for _, l := range is.Labels {
		s.ensureLabel(l)
	}
	if it.isPR && it.headSHA == "" {
		it.headSHA = fmt.Sprintf("sha-%d", is.Number)
	}
	s.items[is.Number] = it
}

func (s *state) ensureLabel(name string) {
	if _, ok := s.labels[name]; !ok {
		s.labels[name] = github.Label{Name: name, Color: "ededed"}
	}
}

func (s *state) must(n int) *item {
	it, ok := s.items[n]
	if !ok {
		panic(fmt.Sprintf("fake: no issue or PR #%d", n))
	}
	return it
}

func (s *state) get(n int) (*item, error) {
	it, ok := s.items[n]
	if !ok {
		return nil, fmt.Errorf("#%d: %w", n, github.ErrNotFound)
	}
	return it, nil
}

func (s *state) event(it *item, actor github.Identity, ev github.TimelineEvent) {
	ev.Actor = actor.Login
	ev.CreatedAt = s.now()
	it.timeline = append(it.timeline, ev)
	it.issue.UpdatedAt = ev.CreatedAt
}

// begin takes the lock, logs a write and pops an injected failure.
func (f *Fake) begin(method string, args ...any) (unlock func(), err error) {
	f.s.mu.Lock()
	f.s.writes = append(f.s.writes, Call{Method: method, Args: args})
	return f.s.mu.Unlock, f.s.popFail(method)
}

func (s *state) popFail(method string) error {
	q := s.fail[method]
	if len(q) == 0 {
		return nil
	}
	s.fail[method] = q[1:]
	return q[0]
}

// beginRead takes the lock and pops an injected failure (reads are not logged).
func (f *Fake) beginRead(method string) (unlock func(), err error) {
	f.s.mu.Lock()
	return f.s.mu.Unlock, f.s.popFail(method)
}

func (it *item) copyIssue() github.Issue {
	is := it.issue
	is.Labels = append([]string(nil), is.Labels...)
	if is.ClosedAt != nil {
		t := *is.ClosedAt
		is.ClosedAt = &t
	}
	return is
}

func (it *item) copyPR() github.PullRequest {
	is := it.issue
	pr := github.PullRequest{
		Number: is.Number, NodeID: is.NodeID, Title: is.Title, Body: is.Body, State: is.State,
		Draft: it.draft, Merged: it.merged, MergedBy: it.mergedBy, Author: is.Author,
		Labels:  append([]string(nil), is.Labels...),
		HeadRef: it.headRef, HeadSHA: it.headSHA, BaseRef: it.baseRef,
		MergeableState: it.mergeSt, URL: is.URL,
	}
	if is.State == github.StateOpen && !it.mergeUnknown {
		t := it.mergeSt != "dirty"
		pr.Mergeable = &t
	}
	if it.mergeUnknown {
		pr.MergeableState = "unknown"
	}
	return pr
}

func hasLabel(labels []string, l string) bool {
	for _, x := range labels {
		if x == l {
			return true
		}
	}
	return false
}

func sortedItems(m map[int]*item) []*item {
	out := make([]*item, 0, len(m))
	for _, it := range m {
		out = append(out, it)
	}
	sort.Slice(out, func(i, j int) bool { return out[i].issue.Number < out[j].issue.Number })
	return out
}

// ---- Reader ----

// Identity returns the fake's configured actor, or the injected read error.
func (f *Fake) Identity(ctx context.Context) (github.Identity, error) {
	unlock, err := f.beginRead("Identity")
	defer unlock()
	if err != nil {
		return github.Identity{}, err
	}
	return f.actor, nil
}

// GetIssue returns a copy of issue n. It returns an error wrapping the store lookup failure when n does not exist.
func (f *Fake) GetIssue(ctx context.Context, n int) (github.Issue, error) {
	unlock, err := f.beginRead("GetIssue")
	defer unlock()
	if err != nil {
		return github.Issue{}, err
	}
	it, err := f.s.get(n)
	if err != nil {
		return github.Issue{}, fmt.Errorf("github: get issue %d: %w", n, err)
	}
	return it.copyIssue(), nil
}

// ListIssues returns matches oldest (lowest number) first.
func (f *Fake) ListIssues(ctx context.Context, o github.ListIssuesOpts) ([]github.Issue, error) {
	unlock, err := f.beginRead("ListIssues")
	defer unlock()
	if err != nil {
		return nil, err
	}
	want := o.State
	if want == "" {
		want = github.StateOpen
	}
	var out []github.Issue
	for _, it := range sortedItems(f.s.items) {
		is := it.issue
		if it.isPR && !o.IncludePRs {
			continue
		}
		if want != github.StateAll && is.State != want {
			continue
		}
		if !o.Since.IsZero() && is.UpdatedAt.Before(o.Since) {
			continue
		}
		ok := true
		for _, l := range o.Labels {
			if !hasLabel(is.Labels, l) {
				ok = false
				break
			}
		}
		if !ok {
			continue
		}
		out = append(out, it.copyIssue())
		if o.Max > 0 && len(out) >= o.Max {
			break
		}
	}
	return out, nil
}

// SearchIssues returns the issues and pull requests in the store that match the query q, sorted and ordered as o asks. A query the fake cannot parse is an error.
func (f *Fake) SearchIssues(ctx context.Context, q string, o github.SearchOpts) ([]github.Issue, error) {
	unlock, err := f.beginRead("SearchIssues")
	defer unlock()
	if err != nil {
		return nil, err
	}
	terms, err := parseSearch(q)
	if err != nil {
		return nil, fmt.Errorf("github: search %q: %w", q, err)
	}
	var matched []*item
	for _, it := range sortedItems(f.s.items) {
		if terms.match(it) {
			matched = append(matched, it)
		}
	}
	switch o.Sort {
	case "created":
		sort.SliceStable(matched, func(i, j int) bool { return matched[i].issue.CreatedAt.Before(matched[j].issue.CreatedAt) })
	case "updated":
		sort.SliceStable(matched, func(i, j int) bool { return matched[i].issue.UpdatedAt.Before(matched[j].issue.UpdatedAt) })
	}
	if o.Order == "desc" {
		for i, j := 0, len(matched)-1; i < j; i, j = i+1, j-1 {
			matched[i], matched[j] = matched[j], matched[i]
		}
	}
	max := o.Max
	if max <= 0 {
		max = 100
	}
	if max > 1000 {
		max = 1000
	}
	if len(matched) > max {
		matched = matched[:max]
	}
	out := make([]github.Issue, len(matched))
	for i, it := range matched {
		out[i] = it.copyIssue()
	}
	return out, nil
}

// ListComments returns the comments on issue n in creation order, skipping those created before since when since is non-zero. It fails when n is unknown or a fault is injected.
func (f *Fake) ListComments(ctx context.Context, n int, since time.Time) ([]github.Comment, error) {
	unlock, err := f.beginRead("ListComments")
	defer unlock()
	if err != nil {
		return nil, err
	}
	it, err := f.s.get(n)
	if err != nil {
		return nil, fmt.Errorf("github: list comments %d: %w", n, err)
	}
	var out []github.Comment
	for _, c := range it.comments {
		if !since.IsZero() && c.CreatedAt.Before(since) {
			continue
		}
		out = append(out, c)
	}
	return out, nil
}

// ListTimeline returns a copy of the timeline events recorded for issue or PR
// n, or an error wrapping github.ErrNotFound when n does not exist.
func (f *Fake) ListTimeline(ctx context.Context, n int) ([]github.TimelineEvent, error) {
	unlock, err := f.beginRead("ListTimeline")
	defer unlock()
	if err != nil {
		return nil, err
	}
	it, err := f.s.get(n)
	if err != nil {
		return nil, fmt.Errorf("github: list timeline %d: %w", n, err)
	}
	return append([]github.TimelineEvent(nil), it.timeline...), nil
}

// SetBlockedBy sets the issues that block n. A blocker in this repository
// that exists in the fake is reported with its live state; others are
// reported as given.
func (f *Fake) SetBlockedBy(n int, refs ...github.IssueRef) {
	f.s.mu.Lock()
	defer f.s.mu.Unlock()
	f.s.blocked[n] = append([]github.IssueRef(nil), refs...)
}

// BlockedByCalls reports how many times BlockedBy was called for n.
func (f *Fake) BlockedByCalls(n int) int {
	f.s.mu.Lock()
	defer f.s.mu.Unlock()
	return f.s.blockedCalls[n]
}

// BlockedBy returns the blockers set with SetBlockedBy; same-repository
// blockers seeded in the fake carry their current state and reason.
func (f *Fake) BlockedBy(ctx context.Context, n int) ([]github.IssueRef, error) {
	unlock, err := f.beginRead("BlockedBy")
	defer unlock()
	if err != nil {
		return nil, err
	}
	if _, err := f.s.get(n); err != nil {
		return nil, fmt.Errorf("github: blocked by %d: %w", n, err)
	}
	f.s.blockedCalls[n]++
	out := append([]github.IssueRef(nil), f.s.blocked[n]...)
	for i, r := range out {
		if it, ok := f.s.items[r.Number]; ok && r.Repo == "" {
			out[i].State, out[i].StateReason = it.issue.State, it.issue.StateReason
			out[i].Title = it.issue.Title
		}
	}
	return out, nil
}

// PeekBlockedBy is BlockedBy without counting the call, for test support that
// mirrors the edges into a mirror. A missing issue gives nil.
func (f *Fake) PeekBlockedBy(n int) []github.IssueRef {
	f.s.mu.Lock()
	defer f.s.mu.Unlock()
	out := append([]github.IssueRef(nil), f.s.blocked[n]...)
	for i, r := range out {
		if it, ok := f.s.items[r.Number]; ok && r.Repo == "" {
			out[i].State, out[i].StateReason = it.issue.State, it.issue.StateReason
		}
	}
	return out
}

// SetBlocking sets the issues that n blocks.
func (f *Fake) SetBlocking(n int, refs ...github.IssueRef) { f.setDeps("blocking", n, refs) }

// SetParent sets the parent of n; no argument clears it.
func (f *Fake) SetParent(n int, parent ...github.IssueRef) { f.setDeps("parent", n, parent) }

// SetSubIssues sets the sub-issues of n.
func (f *Fake) SetSubIssues(n int, refs ...github.IssueRef) { f.setDeps("sub", n, refs) }

// BlockingCalls reports how many times Blocking was called for n.
func (f *Fake) BlockingCalls(n int) int { return f.depCallCount("blocking", n) }

// ParentCalls reports how many times ParentIssue was called for n.
func (f *Fake) ParentCalls(n int) int { return f.depCallCount("parent", n) }

// SubIssuesCalls reports how many times SubIssues was called for n.
func (f *Fake) SubIssuesCalls(n int) int { return f.depCallCount("sub", n) }

func (f *Fake) setDeps(kind string, n int, refs []github.IssueRef) {
	f.s.mu.Lock()
	defer f.s.mu.Unlock()
	if f.s.deps[kind] == nil {
		f.s.deps[kind] = map[int][]github.IssueRef{}
	}
	f.s.deps[kind][n] = append([]github.IssueRef(nil), refs...)
}

func (f *Fake) depCallCount(kind string, n int) int {
	f.s.mu.Lock()
	defer f.s.mu.Unlock()
	return f.s.depCalls[kind][n]
}

// readDeps returns the refs set for kind and n with live state and title for
// same-repository issues that exist in the fake. The caller holds the lock
// from beginRead.
func (f *Fake) readDeps(kind, op string, n int) ([]github.IssueRef, error) {
	if _, err := f.s.get(n); err != nil {
		return nil, fmt.Errorf("github: %s %d: %w", op, n, err)
	}
	if f.s.depCalls[kind] == nil {
		f.s.depCalls[kind] = map[int]int{}
	}
	f.s.depCalls[kind][n]++
	out := append([]github.IssueRef(nil), f.s.deps[kind][n]...)
	for i, r := range out {
		if it, ok := f.s.items[r.Number]; ok && r.Repo == "" {
			out[i].State, out[i].StateReason = it.issue.State, it.issue.StateReason
			out[i].Title = it.issue.Title
		}
	}
	return out, nil
}

// Blocking returns the issues set with SetBlocking.
func (f *Fake) Blocking(ctx context.Context, n int) ([]github.IssueRef, error) {
	unlock, err := f.beginRead("Blocking")
	defer unlock()
	if err != nil {
		return nil, err
	}
	return f.readDeps("blocking", "blocking", n)
}

// SubIssues returns the issues set with SetSubIssues.
func (f *Fake) SubIssues(ctx context.Context, n int) ([]github.IssueRef, error) {
	unlock, err := f.beginRead("SubIssues")
	defer unlock()
	if err != nil {
		return nil, err
	}
	return f.readDeps("sub", "sub-issues", n)
}

// ParentIssue returns the parent set with SetParent, or nil.
func (f *Fake) ParentIssue(ctx context.Context, n int) (*github.IssueRef, error) {
	unlock, err := f.beginRead("ParentIssue")
	defer unlock()
	if err != nil {
		return nil, err
	}
	refs, err := f.readDeps("parent", "parent", n)
	if err != nil || len(refs) == 0 {
		return nil, err
	}
	return &refs[0], nil
}

// ListLabels returns every seeded label, sorted by name.
func (f *Fake) ListLabels(ctx context.Context) ([]github.Label, error) {
	unlock, err := f.beginRead("ListLabels")
	defer unlock()
	if err != nil {
		return nil, err
	}
	out := make([]github.Label, 0, len(f.s.labels))
	for _, l := range f.s.labels {
		out = append(out, l)
	}
	sort.Slice(out, func(i, j int) bool { return out[i].Name < out[j].Name })
	return out, nil
}

// GetPermission returns the permission recorded for login, or Level "none" when none was set.
func (f *Fake) GetPermission(ctx context.Context, login string) (github.Permission, error) {
	unlock, err := f.beginRead("GetPermission")
	defer unlock()
	if err != nil {
		return github.Permission{}, err
	}
	if p, ok := f.s.perms[login]; ok {
		return p, nil
	}
	return github.Permission{Level: "none"}, nil
}

// GetPR returns a copy of pull request n. It wraps github.ErrNotFound when n is missing or is an issue rather than a PR.
func (f *Fake) GetPR(ctx context.Context, n int) (github.PullRequest, error) {
	unlock, err := f.beginRead("GetPR")
	defer unlock()
	if err != nil {
		return github.PullRequest{}, err
	}
	it, err := f.s.get(n)
	if err != nil || !it.isPR {
		return github.PullRequest{}, fmt.Errorf("github: get PR %d: %w", n, github.ErrNotFound)
	}
	return it.copyPR(), nil
}

// ListPRs returns the seeded pull requests, oldest (lowest number) first. An empty State means open; Head and Base filter on the branch refs. MergedBy is cleared, as GitHub omits it from lists.
func (f *Fake) ListPRs(ctx context.Context, o github.ListPRsOpts) ([]github.PullRequest, error) {
	unlock, err := f.beginRead("ListPRs")
	defer unlock()
	if err != nil {
		return nil, err
	}
	want := o.State
	if want == "" {
		want = github.StateOpen
	}
	var out []github.PullRequest
	for _, it := range sortedItems(f.s.items) {
		if !it.isPR || (want != github.StateAll && it.issue.State != want) {
			continue
		}
		if o.Head != "" && it.headRef != o.Head {
			continue
		}
		if o.Base != "" && it.baseRef != o.Base {
			continue
		}
		pr := it.copyPR()
		pr.MergedBy = "" // GitHub omits merged_by from lists
		out = append(out, pr)
	}
	return out, nil
}

// ListPRsETag returns the open pull requests (oldest first) with an ETag that
// changes whenever a listed PR's state, labels, head or update time changes. A
// call whose etag equals the current one reports NotModified with no PRs.
func (f *Fake) ListPRsETag(ctx context.Context, etag string) (github.PRList, error) {
	unlock, err := f.beginRead("ListPRsETag")
	defer unlock()
	if err != nil {
		return github.PRList{}, err
	}
	h := sha256.New()
	var out github.PRList
	for _, it := range sortedItems(f.s.items) {
		if !it.isPR || it.issue.State != github.StateOpen {
			continue
		}
		pr := it.copyPR()
		pr.MergedBy = ""
		// Hash writes never fail.
		_, _ = fmt.Fprintf(h, "%d|%s|%d|%t|%v|%s\n", pr.Number, pr.HeadSHA, it.issue.UpdatedAt.UnixNano(), pr.Draft, pr.Labels, pr.Title)
		out.PRs = append(out.PRs, pr)
	}
	out.ETag = fmt.Sprintf("\"%x\"", h.Sum(nil)[:8])
	if etag == out.ETag {
		return github.PRList{ETag: etag, NotModified: true}, nil
	}
	return out, nil
}

// ListIssuesDelta returns issues and pull requests of every state updated at
// or after since, newest update first (ties: highest number first), with an
// ETag over the result set. A call whose etag equals it reports NotModified.
func (f *Fake) ListIssuesDelta(ctx context.Context, since time.Time, etag string) (github.IssuesDelta, error) {
	unlock, err := f.beginRead("ListIssuesDelta")
	defer unlock()
	if err != nil {
		return github.IssuesDelta{}, err
	}
	var out github.IssuesDelta
	for _, it := range sortedItems(f.s.items) {
		if !since.IsZero() && it.issue.UpdatedAt.Before(since) {
			continue
		}
		out.Issues = append(out.Issues, it.copyIssue())
	}
	sort.SliceStable(out.Issues, func(i, j int) bool {
		a, b := out.Issues[i], out.Issues[j]
		if !a.UpdatedAt.Equal(b.UpdatedAt) {
			return a.UpdatedAt.After(b.UpdatedAt)
		}
		return a.Number > b.Number
	})
	h := sha256.New()
	for _, is := range out.Issues {
		_, _ = fmt.Fprintf(h, "%d|%s|%d|%v|%s\n", is.Number, is.State, is.UpdatedAt.UnixNano(), is.Labels, is.Title)
	}
	out.ETag = fmt.Sprintf("\"%x\"", h.Sum(nil)[:8])
	if etag == out.ETag {
		return github.IssuesDelta{ETag: etag, NotModified: true}, nil
	}
	return out, nil
}

// ListPRFiles returns a copy of the files seeded for pull request n, or an error wrapping github.ErrNotFound when n is missing or not a PR.
func (f *Fake) ListPRFiles(ctx context.Context, n int) ([]github.PRFile, error) {
	unlock, err := f.beginRead("ListPRFiles")
	defer unlock()
	if err != nil {
		return nil, err
	}
	it, err := f.s.get(n)
	if err != nil || !it.isPR {
		return nil, fmt.Errorf("github: list PR files %d: %w", n, github.ErrNotFound)
	}
	return append([]github.PRFile(nil), it.files...), nil
}

// ListReviewComments returns a copy of the review comments recorded for pull
// request n, or an error if n is unknown or not a pull request, or a fault is
// injected.
func (f *Fake) ListReviewComments(ctx context.Context, n int) ([]github.ReviewComment, error) {
	unlock, err := f.beginRead("ListReviewComments")
	defer unlock()
	if err != nil {
		return nil, err
	}
	it, err := f.s.get(n)
	if err != nil || !it.isPR {
		return nil, fmt.Errorf("github: list review comments %d: %w", n, github.ErrNotFound)
	}
	return append([]github.ReviewComment(nil), it.reviews...), nil
}

// ListReviews returns a copy of the reviews recorded for pull request n, or an
// error if n is unknown or not a pull request, or a fault is injected.
func (f *Fake) ListReviews(ctx context.Context, n int) ([]github.Review, error) {
	unlock, err := f.beginRead("ListReviews")
	defer unlock()
	if err != nil {
		return nil, err
	}
	it, err := f.s.get(n)
	if err != nil || !it.isPR {
		return nil, fmt.Errorf("github: list reviews %d: %w", n, github.ErrNotFound)
	}
	return append([]github.Review(nil), it.reviewList...), nil
}

// RequiredChecks returns what SetRequiredChecks or SetRulesUnavailable seeded;
// by default the rules are readable and empty.
func (f *Fake) RequiredChecks(ctx context.Context, branch string) (github.RequiredChecksResult, error) {
	unlock, err := f.beginRead("RequiredChecks")
	defer unlock()
	if err != nil {
		return github.RequiredChecksResult{}, err
	}
	r, ok := f.s.required[branch]
	if !ok {
		return github.RequiredChecksResult{Available: true}, nil
	}
	r.Checks = append([]github.RequiredCheck(nil), r.Checks...)
	return r, nil
}

// ListCheckRuns returns a copy of the check runs recorded for commit sha, or none when there are none. It fails when a fault is injected.
func (f *Fake) ListCheckRuns(ctx context.Context, sha string) ([]github.CheckRun, error) {
	unlock, err := f.beginRead("ListCheckRuns")
	defer unlock()
	if err != nil {
		return nil, err
	}
	return append([]github.CheckRun(nil), f.s.runs[sha]...), nil
}

// ListCommitStatuses returns a copy of the commit statuses recorded for commit sha, or none when there are none. It fails when a fault is injected.
func (f *Fake) ListCommitStatuses(ctx context.Context, sha string) ([]github.CommitStatus, error) {
	unlock, err := f.beginRead("ListCommitStatuses")
	defer unlock()
	if err != nil {
		return nil, err
	}
	return append([]github.CommitStatus(nil), f.s.statuses[sha]...), nil
}

// AppID returns the numeric id registered for slug in the fake's app table, or an error wrapping github.ErrNotFound when there is none.
func (f *Fake) AppID(ctx context.Context, slug string) (int64, error) {
	unlock, err := f.beginRead("AppID")
	defer unlock()
	if err != nil {
		return 0, err
	}
	id, ok := f.s.apps[slug]
	if !ok {
		return 0, fmt.Errorf("github: app %s: %w", slug, github.ErrNotFound)
	}
	return id, nil
}

// GetApp returns the app data set with SetApp for slug, or one built from the registered app id, and wraps github.ErrNotFound when slug is unknown.
func (f *Fake) GetApp(ctx context.Context, slug string) (github.AppInfo, error) {
	unlock, err := f.beginRead("GetApp")
	defer unlock()
	if err != nil {
		return github.AppInfo{}, err
	}
	if a, ok := f.s.appInfo[slug]; ok {
		return a, nil
	}
	if id, ok := f.s.apps[slug]; ok {
		return github.AppInfo{ID: id, Slug: slug}, nil
	}
	return github.AppInfo{}, fmt.Errorf("github: app %s: %w", slug, github.ErrNotFound)
}

// ListRulesets returns a copy of the branch rulesets set by SetRulesets, or an
// error if a fault is injected.
func (f *Fake) ListRulesets(ctx context.Context) ([]github.Ruleset, error) {
	unlock, err := f.beginRead("ListRulesets")
	defer unlock()
	if err != nil {
		return nil, err
	}
	return append([]github.Ruleset(nil), f.s.rulesets...), nil
}

// GetMergeSettings returns the repository merge settings held by the fake.
func (f *Fake) GetMergeSettings(ctx context.Context) (github.MergeSettings, error) {
	unlock, err := f.beginRead("GetMergeSettings")
	defer unlock()
	if err != nil {
		return github.MergeSettings{}, err
	}
	return f.s.merge, nil
}

// GetVariable returns the value of the named repository variable and whether it exists.
func (f *Fake) GetVariable(ctx context.Context, name string) (string, bool, error) {
	unlock, err := f.beginRead("GetVariable")
	defer unlock()
	if err != nil {
		return "", false, err
	}
	v, ok := f.s.vars[name]
	return v, ok, nil
}

// ---- Writer ----

// CreateIssue creates an issue authored by the fake actor, seeds the next number, ensures and applies each deduplicated label with a "labeled" timeline event, and returns a copy.
func (f *Fake) CreateIssue(ctx context.Context, in github.NewIssue) (github.Issue, error) {
	unlock, err := f.begin("CreateIssue", in)
	defer unlock()
	if err != nil {
		return github.Issue{}, err
	}
	it := &item{issue: github.Issue{Title: in.Title, Body: in.Body, Author: f.actor.Login}}
	f.s.seed(it)
	for _, l := range dedupe(in.Labels) {
		f.s.ensureLabel(l)
		it.issue.Labels = append(it.issue.Labels, l)
		f.s.event(it, f.actor, github.TimelineEvent{Event: "labeled", Label: l})
	}
	return it.copyIssue(), nil
}

// UpdateIssue applies the non-nil Title and Body of u to issue n and, when u.State is set,
// closes the issue (reason defaults to completed) or reopens it, recording a timeline event.
// It wraps github.ErrNotFound for an unknown issue and rejects any other state.
func (f *Fake) UpdateIssue(ctx context.Context, n int, u github.IssueUpdate) error {
	unlock, err := f.begin("UpdateIssue", n, u)
	defer unlock()
	if err != nil {
		return err
	}
	it, err := f.s.get(n)
	if err != nil {
		return fmt.Errorf("github: update issue %d: %w", n, err)
	}
	if u.Title != nil {
		it.issue.Title = *u.Title
	}
	if u.Body != nil {
		it.issue.Body = *u.Body
	}
	it.issue.UpdatedAt = f.s.now()
	if u.State != nil {
		switch *u.State {
		case github.StateClosed:
			if it.issue.State != github.StateClosed {
				now := f.s.now()
				it.issue.State = github.StateClosed
				it.issue.ClosedAt = &now
				it.issue.StateReason = github.ReasonCompleted
				if u.StateReason != nil {
					it.issue.StateReason = *u.StateReason
				}
				f.s.event(it, f.actor, github.TimelineEvent{Event: "closed"})
			}
		case github.StateOpen:
			if it.issue.State != github.StateOpen {
				it.issue.State = github.StateOpen
				it.issue.ClosedAt = nil
				it.issue.StateReason = github.ReasonReopened
				f.s.event(it, f.actor, github.TimelineEvent{Event: "reopened"})
			}
		default:
			return fmt.Errorf("github: update issue %d: invalid state %q", n, *u.State)
		}
	}
	return nil
}

// PinIssue marks the issue n as pinned. An unknown n is an error wrapping github.ErrNotFound.
func (f *Fake) PinIssue(ctx context.Context, n int) error {
	unlock, err := f.begin("PinIssue", n)
	defer unlock()
	if err != nil {
		return err
	}
	if _, err := f.s.get(n); err != nil {
		return fmt.Errorf("github: pin issue %d: %w", n, err)
	}
	f.s.pinned[n] = true
	return nil
}

// AddBlockedBy records that n is blocked by blocker. Unknown issues are an
// error wrapping github.ErrNotFound; a link that exists is a no-op.
func (f *Fake) AddBlockedBy(ctx context.Context, n, blocker int) error {
	unlock, err := f.begin("AddBlockedBy", n, blocker)
	defer unlock()
	if err != nil {
		return err
	}
	if _, err := f.s.get(n); err != nil {
		return fmt.Errorf("github: add blocked by %d: %w", n, err)
	}
	b, err := f.s.get(blocker)
	if err != nil {
		return fmt.Errorf("github: add blocked by %d: %w", blocker, err)
	}
	for _, r := range f.s.blocked[n] {
		if r.Repo == "" && r.Number == blocker {
			return nil
		}
	}
	f.s.blocked[n] = append(f.s.blocked[n], github.IssueRef{Number: blocker, IsPR: b.issue.IsPR, State: b.issue.State})
	return nil
}

// DeleteBlockedBy removes the link n blocked by blocker. A missing link is a
// no-op; an unknown issue is an error wrapping github.ErrNotFound.
func (f *Fake) DeleteBlockedBy(ctx context.Context, n, blocker int) error {
	unlock, err := f.begin("DeleteBlockedBy", n, blocker)
	defer unlock()
	if err != nil {
		return err
	}
	if _, err := f.s.get(n); err != nil {
		return fmt.Errorf("github: delete blocked by %d: %w", n, err)
	}
	if _, err := f.s.get(blocker); err != nil {
		return fmt.Errorf("github: delete blocked by %d: %w", blocker, err)
	}
	var keep []github.IssueRef
	for _, r := range f.s.blocked[n] {
		if r.Repo == "" && r.Number == blocker {
			continue
		}
		keep = append(keep, r)
	}
	f.s.blocked[n] = keep
	return nil
}

// RemoveBlockedBy drops the link n blocked by blocker, as a person removing it
// in the sidebar would. A missing link is a no-op.
func (f *Fake) RemoveBlockedBy(n, blocker int) {
	f.s.mu.Lock()
	defer f.s.mu.Unlock()
	var keep []github.IssueRef
	for _, r := range f.s.blocked[n] {
		if r.Repo == "" && r.Number == blocker {
			continue
		}
		keep = append(keep, r)
	}
	f.s.blocked[n] = keep
}

// AddLabels adds the labels that the issue or pull request n does not already have, ignoring duplicates, and records each addition in the timeline. An unknown n is an error wrapping github.ErrNotFound.
func (f *Fake) AddLabels(ctx context.Context, n int, labels ...string) error {
	unlock, err := f.begin("AddLabels", n, labels)
	defer unlock()
	if err != nil {
		return err
	}
	it, err := f.s.get(n)
	if err != nil {
		return fmt.Errorf("github: add labels %d: %w", n, err)
	}
	for _, l := range dedupe(labels) {
		if hasLabel(it.issue.Labels, l) {
			continue
		}
		f.s.ensureLabel(l)
		it.issue.Labels = append(it.issue.Labels, l)
		f.s.event(it, f.actor, github.TimelineEvent{Event: "labeled", Label: l})
	}
	return nil
}

// RemoveLabel removes label from the issue or pull request n and records the removal in the timeline. A label the item does not have is not an error; an unknown n is an error wrapping github.ErrNotFound.
func (f *Fake) RemoveLabel(ctx context.Context, n int, label string) error {
	unlock, err := f.begin("RemoveLabel", n, label)
	defer unlock()
	if err != nil {
		return err
	}
	it, err := f.s.get(n)
	if err != nil {
		return fmt.Errorf("github: remove label %d: %w", n, err)
	}
	for i, l := range it.issue.Labels {
		if l == label {
			it.issue.Labels = append(it.issue.Labels[:i:i], it.issue.Labels[i+1:]...)
			f.s.event(it, f.actor, github.TimelineEvent{Event: "unlabeled", Label: label})
			break
		}
	}
	return nil
}

// CreateLabel registers a label, defaulting the color to "ededed", and returns an error wrapping github.ErrConflict if the name exists.
func (f *Fake) CreateLabel(ctx context.Context, l github.Label) error {
	unlock, err := f.begin("CreateLabel", l)
	defer unlock()
	if err != nil {
		return err
	}
	if _, ok := f.s.labels[l.Name]; ok {
		return fmt.Errorf("github: create label %q: %w", l.Name, github.ErrConflict)
	}
	if l.Color == "" {
		l.Color = "ededed"
	}
	f.s.labels[l.Name] = l
	return nil
}

// UpdateLabel renames or recolours the label called name; an empty l.Name or l.Color keeps
// the old value. A rename is applied to every issue carrying the label. It wraps
// github.ErrNotFound if the label does not exist.
func (f *Fake) UpdateLabel(ctx context.Context, name string, l github.Label) error {
	unlock, err := f.begin("UpdateLabel", name, l)
	defer unlock()
	if err != nil {
		return err
	}
	old, ok := f.s.labels[name]
	if !ok {
		return fmt.Errorf("github: update label %q: %w", name, github.ErrNotFound)
	}
	if l.Name == "" {
		l.Name = name
	}
	if l.Color == "" {
		l.Color = old.Color
	}
	delete(f.s.labels, name)
	f.s.labels[l.Name] = l
	if l.Name != name {
		for _, it := range f.s.items {
			for i, x := range it.issue.Labels {
				if x == name {
					it.issue.Labels[i] = l.Name
				}
			}
		}
	}
	return nil
}

// CreateComment appends a comment with body, authored by the fake's actor, to issue n, records a "commented" timeline event and returns the comment.
func (f *Fake) CreateComment(ctx context.Context, n int, body string) (github.Comment, error) {
	unlock, err := f.begin("CreateComment", n, body)
	defer unlock()
	if err != nil {
		return github.Comment{}, err
	}
	it, err := f.s.get(n)
	if err != nil {
		return github.Comment{}, fmt.Errorf("github: create comment %d: %w", n, err)
	}
	c := github.Comment{ID: f.s.id(), Author: f.actor.Login, Body: body, CreatedAt: f.s.now()}
	c.URL = fmt.Sprintf("%s#issuecomment-%d", it.issue.URL, c.ID)
	it.comments = append(it.comments, c)
	f.s.event(it, f.actor, github.TimelineEvent{Event: "commented", Body: body})
	return c, nil
}

// CreatePR opens a pull request (a draft if requested; merge state "draft", else "clean"), requires head and base, records the head branch and returns a copy.
func (f *Fake) CreatePR(ctx context.Context, in github.NewPR) (github.PullRequest, error) {
	unlock, err := f.begin("CreatePR", in)
	defer unlock()
	if err != nil {
		return github.PullRequest{}, err
	}
	if in.Head == "" || in.Base == "" {
		return github.PullRequest{}, fmt.Errorf("github: create PR: head and base are required")
	}
	it := &item{
		isPR: true, draft: in.Draft, headRef: in.Head, baseRef: in.Base, mergeSt: "clean",
		issue: github.Issue{Title: in.Title, Body: in.Body, Author: f.actor.Login, IsPR: true},
	}
	if in.Draft {
		it.mergeSt = "draft"
	}
	f.s.seed(it)
	f.s.branches[in.Head] = true
	return it.copyPR(), nil
}

// UpdatePR sets the title and body of pull request n from the non-nil
// fields of u and bumps its UpdatedAt. It returns an error wrapping
// github.ErrNotFound when n does not exist or is not a pull request.
func (f *Fake) UpdatePR(ctx context.Context, n int, u github.PRUpdate) error {
	unlock, err := f.begin("UpdatePR", n, u)
	defer unlock()
	if err != nil {
		return err
	}
	it, err := f.s.get(n)
	if err != nil || !it.isPR {
		return fmt.Errorf("github: update PR %d: %w", n, github.ErrNotFound)
	}
	if u.Title != nil {
		it.issue.Title = *u.Title
	}
	if u.Body != nil {
		it.issue.Body = *u.Body
	}
	it.issue.UpdatedAt = f.s.now()
	return nil
}

// MarkReady takes pull request n out of draft, moving a draft merge state to
// clean. It returns an error wrapping github.ErrNotFound when n is not a PR.
func (f *Fake) MarkReady(ctx context.Context, n int) error {
	unlock, err := f.begin("MarkReady", n)
	defer unlock()
	if err != nil {
		return err
	}
	it, err := f.s.get(n)
	if err != nil || !it.isPR {
		return fmt.Errorf("github: mark ready %d: %w", n, github.ErrNotFound)
	}
	it.draft = false
	if it.mergeSt == "draft" {
		it.mergeSt = "clean"
	}
	it.issue.UpdatedAt = f.s.now()
	return nil
}

// CreateReview records a COMMENTED review, plus its inline comments, on pull request n and returns the review id; it wraps github.ErrNotFound when n is not a pull request.
func (f *Fake) CreateReview(ctx context.Context, n int, in github.ReviewInput) (int64, error) {
	unlock, err := f.begin("CreateReview", n, in)
	defer unlock()
	if err != nil {
		return 0, err
	}
	it, err := f.s.get(n)
	if err != nil || !it.isPR {
		return 0, fmt.Errorf("github: create review %d: %w", n, github.ErrNotFound)
	}
	rid := f.s.id()
	it.reviewList = append(it.reviewList, github.Review{
		ID: rid, Author: f.actor.Login, Body: in.Body, State: "COMMENTED",
		CommitSHA: in.CommitSHA, SubmittedAt: f.s.now(),
	})
	for _, c := range in.Comments {
		it.reviews = append(it.reviews, github.ReviewComment{
			ID: f.s.id(), Author: f.actor.Login, Path: c.Path, Line: c.Line, Body: c.Body,
			CommitSHA: in.CommitSHA, CreatedAt: f.s.now(),
		})
	}
	it.issue.UpdatedAt = f.s.now()
	return rid, nil
}

// UpdateBranch simulates merging the base branch into pull request n's head. It wraps
// github.ErrNotFound for a non-PR, and github.ErrConflict when expectedHeadSHA is stale or
// the merge state is dirty; on success the head SHA changes and the merge state becomes clean.
func (f *Fake) UpdateBranch(ctx context.Context, n int, expectedHeadSHA string) error {
	unlock, err := f.begin("UpdateBranch", n, expectedHeadSHA)
	defer unlock()
	if err != nil {
		return err
	}
	it, err := f.s.get(n)
	if err != nil || !it.isPR {
		return fmt.Errorf("github: update branch %d: %w", n, github.ErrNotFound)
	}
	if expectedHeadSHA != it.headSHA {
		return fmt.Errorf("github: update branch %d: head moved: %w", n, github.ErrConflict)
	}
	if it.mergeSt == "dirty" {
		return fmt.Errorf("github: update branch %d: merge conflict: %w", n, github.ErrConflict)
	}
	it.headSHA += "+base"
	it.mergeSt = "clean"
	return nil
}

// MergePR merges pull request n when in.SHA matches the head. It fails with
// github.ErrConflict when the head moved, github.ErrNotMergeable when the PR
// is closed, draft, dirty, blocked or of unknown mergeability, and
// github.ErrNotFound when n is not a PR. Merging into main closes issues named
// by Closes lines.
func (f *Fake) MergePR(ctx context.Context, n int, in github.MergeInput) (github.MergeResult, error) {
	unlock, err := f.begin("MergePR", n, in)
	defer unlock()
	if err != nil {
		return github.MergeResult{}, err
	}
	it, err := f.s.get(n)
	if err != nil || !it.isPR {
		return github.MergeResult{}, fmt.Errorf("github: merge PR %d: %w", n, github.ErrNotFound)
	}
	if in.SHA == "" {
		return github.MergeResult{}, fmt.Errorf("github: merge PR %d: head SHA is required", n)
	}
	if in.SHA != it.headSHA {
		return github.MergeResult{}, fmt.Errorf("github: merge PR %d: head moved: %w", n, github.ErrConflict)
	}
	if it.issue.State != github.StateOpen || it.draft || it.mergeSt == "dirty" || it.mergeSt == "blocked" || it.mergeUnknown {
		return github.MergeResult{}, fmt.Errorf("github: merge PR %d: %w", n, github.ErrNotMergeable)
	}
	now := f.s.now()
	it.merged = true
	it.mergedBy = f.actor.Login
	it.issue.State = github.StateClosed
	it.issue.ClosedAt = &now
	it.issue.StateReason = github.ReasonCompleted
	f.s.event(it, f.actor, github.TimelineEvent{Event: "merged"})
	f.s.event(it, f.actor, github.TimelineEvent{Event: "closed"})
	if it.baseRef == "main" {
		f.closeLinked(it.issue.Body)
	}
	return github.MergeResult{SHA: fmt.Sprintf("merge-%d", n)}, nil
}

var closesRe = regexp.MustCompile(`(?m)^Closes #(\d+)\s*$`)

// closeLinked closes every open issue named by a "Closes #<n>" line, as GitHub
// does for a PR merged into the default branch. Caller holds the lock.
func (f *Fake) closeLinked(body string) {
	for _, m := range closesRe.FindAllStringSubmatch(body, -1) {
		n, _ := strconv.Atoi(m[1])
		it, err := f.s.get(n)
		if err != nil || it.isPR || it.issue.State != github.StateOpen {
			continue
		}
		now := f.s.now()
		it.issue.State = github.StateClosed
		it.issue.ClosedAt = &now
		it.issue.StateReason = github.ReasonCompleted
		f.s.event(it, f.actor, github.TimelineEvent{Event: "closed"})
	}
}

// DeleteBranch removes branch from the fake's branch set; deleting a branch that does not exist is not an error.
func (f *Fake) DeleteBranch(ctx context.Context, branch string) error {
	unlock, err := f.begin("DeleteBranch", branch)
	defer unlock()
	if err != nil {
		return err
	}
	delete(f.s.branches, branch)
	return nil
}

func dedupe(in []string) []string {
	seen := map[string]bool{}
	var out []string
	for _, s := range in {
		if !seen[s] {
			seen[s] = true
			out = append(out, s)
		}
	}
	return out
}

// ---- search evaluator ----

type term struct {
	neg        bool
	key, value string
}

type searchTerms []term

func parseSearch(q string) (searchTerms, error) {
	var toks []string
	var cur strings.Builder
	inQuote, has := false, false
	for _, r := range q {
		switch {
		case r == '"':
			inQuote = !inQuote
			has = true
			cur.WriteRune(r)
		case (r == ' ' || r == '\t') && !inQuote:
			if has {
				toks = append(toks, cur.String())
				cur.Reset()
				has = false
			}
		default:
			has = true
			cur.WriteRune(r)
		}
	}
	if inQuote {
		return nil, fmt.Errorf("unterminated quote")
	}
	if has {
		toks = append(toks, cur.String())
	}
	var out searchTerms
	for _, tok := range toks {
		t := term{}
		if strings.HasPrefix(tok, "-") {
			t.neg = true
			tok = tok[1:]
		}
		if len(tok) >= 2 && strings.HasPrefix(tok, `"`) && strings.HasSuffix(tok, `"`) {
			// Quoted free text: matched against the title (the only field
			// the fake supports, so in:title is required alongside it).
			t.key, t.value = "text", strings.Trim(tok, `"`)
			out = append(out, t)
			continue
		}
		k, v, ok := strings.Cut(tok, ":")
		if !ok {
			return nil, fmt.Errorf("unsupported free-text term %q", tok)
		}
		v = strings.Trim(v, `"`)
		switch k {
		case "repo":
		case "is":
			if v != "open" && v != "closed" && v != "issue" && v != "pr" {
				return nil, fmt.Errorf("unsupported qualifier is:%s", v)
			}
		case "in":
			if v != "title" {
				return nil, fmt.Errorf("unsupported qualifier in:%s", v)
			}
		case "label":
		case "closed":
			if _, err := time.Parse("2006-01-02", strings.TrimPrefix(v, "<")); err != nil || !strings.HasPrefix(v, "<") {
				return nil, fmt.Errorf("unsupported qualifier closed:%s (want closed:<YYYY-MM-DD)", v)
			}
		default:
			return nil, fmt.Errorf("unsupported qualifier %q", k)
		}
		t.key, t.value = k, v
		out = append(out, t)
	}
	var hasText, hasInTitle bool
	for _, t := range out {
		hasText = hasText || t.key == "text"
		hasInTitle = hasInTitle || (t.key == "in" && !t.neg)
	}
	if hasText && !hasInTitle {
		return nil, errors.New("fake: quoted text requires in:title")
	}
	return out, nil
}

func (ts searchTerms) match(it *item) bool {
	for _, t := range ts {
		var ok bool
		switch t.key {
		case "repo", "in":
			continue
		case "text":
			ok = strings.Contains(strings.ToLower(it.issue.Title), strings.ToLower(t.value))
		case "is":
			switch t.value {
			case "open":
				ok = it.issue.State == github.StateOpen
			case "closed":
				ok = it.issue.State == github.StateClosed
			case "issue":
				ok = !it.isPR
			case "pr":
				ok = it.isPR
			}
		case "label":
			// GitHub's comma form, label:"a","b", means any of the labels.
			for _, v := range strings.Split(t.value, ",") {
				if hasLabel(it.issue.Labels, strings.Trim(v, `"`)) {
					ok = true
					break
				}
			}
		case "closed":
			day, _ := time.Parse("2006-01-02", strings.TrimPrefix(t.value, "<"))
			ok = it.issue.ClosedAt != nil && it.issue.ClosedAt.UTC().Before(day)
		}
		if ok == t.neg {
			return false
		}
	}
	return true
}
