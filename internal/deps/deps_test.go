package deps

import (
	"context"
	"errors"
	"reflect"
	"strings"
	"testing"

	"github.com/albertcbrown/ard/internal/closeout"
	"github.com/albertcbrown/ard/internal/github"
	"github.com/albertcbrown/ard/internal/github/fake"
	"github.com/albertcbrown/ard/internal/state"
)

func cand(n int, files ...string) Candidate {
	return Candidate{Number: n, Open: true, Labelled: true, Stage: StageApproved, Priority: 3, Files: files}
}

func edges(r Result) [][2]int {
	var out [][2]int
	for _, e := range r.Edges {
		out = append(out, [2]int{e.Issue, e.Blocker})
	}
	return out
}

func TestPlanKinds(t *testing.T) {
	mig := func(c Candidate) Candidate { c.Migrations = []string{"internal/state/migrations/0010_a.sql"}; return c }
	tests := []struct {
		name string
		in   Input
		want [][2]int
		kind string
	}{
		{"prerequisite from model", Input{Target: cand(10), Candidates: []Candidate{cand(5)},
			Suggested: []closeout.BlockedBy{{Issue: 5, Kind: "prerequisite", Why: "needs loop"}}}, [][2]int{{10, 5}}, "prerequisite"},
		{"naming from model", Input{Target: cand(10), Candidates: []Candidate{cand(5)},
			Suggested: []closeout.BlockedBy{{Issue: 5, Kind: "naming"}}}, [][2]int{{10, 5}}, "naming"},
		{"overlap: older goes first", Input{Target: cand(10, "a.go"), Candidates: []Candidate{cand(5, "a.go")}}, [][2]int{{10, 5}}, "overlap"},
		{"overlap: target older, other is blocked", Input{Target: cand(5, "a.go"), Candidates: []Candidate{cand(10, "a.go")}}, [][2]int{{10, 5}}, "overlap"},
		{"migration in different dirs", Input{Target: Candidate{Number: 10, Open: true, Labelled: true, Migrations: []string{"x/migrations/0001_a.sql"}},
			Candidates: []Candidate{{Number: 5, Open: true, Labelled: true, Migrations: []string{"y/migrations/0001_b.sql"}}}}, [][2]int{{10, 5}}, "migration"},
		{"migration in same dir", Input{Target: mig(cand(10)), Candidates: []Candidate{mig(cand(5))}}, [][2]int{{10, 5}}, "migration"},
		{"docs and .ard only: no overlap", Input{Target: cand(10, "docs/proposal.md", ".ard/10/plan.md"),
			Candidates: []Candidate{cand(5, "docs/proposal.md", ".ard/10/plan.md")}}, nil, ""},
		{"docs/site only: no overlap", Input{Target: cand(10, "docs/site/operations.md"),
			Candidates: []Candidate{cand(5, "docs/site/operations.md")}}, nil, ""},
		{"docs/site plus go file: one edge naming the go file", Input{Target: cand(10, "docs/site/operations.md", "a.go"),
			Candidates: []Candidate{cand(5, "docs/site/operations.md", "a.go")}}, [][2]int{{10, 5}}, "overlap"},
		{"parked overlap blocker skipped", Input{Target: cand(10, "a.go"), Candidates: []Candidate{parkedC(cand(5, "a.go"))}}, nil, ""},
		{"parked migration blocker skipped", Input{Target: mig(cand(10)), Candidates: []Candidate{parkedC(mig(cand(5)))}}, nil, ""},
		{"parked issue waits: edge kept", Input{Target: cand(5, "a.go"), Candidates: []Candidate{parkedC(cand(10, "a.go"))}}, [][2]int{{10, 5}}, "overlap"},
		{"parked overlap suggestion skipped", Input{Target: cand(10), Candidates: []Candidate{parkedC(cand(5))},
			Suggested: []closeout.BlockedBy{{Issue: 5, Kind: "overlap"}}}, nil, ""},
		{"parked prerequisite suggestion kept", Input{Target: cand(10), Candidates: []Candidate{parkedC(cand(5))},
			Suggested: []closeout.BlockedBy{{Issue: 5, Kind: "prerequisite"}}}, [][2]int{{10, 5}}, "prerequisite"},
		{"closed dropped", Input{Target: cand(10), Candidates: []Candidate{{Number: 5, Labelled: true}},
			Suggested: []closeout.BlockedBy{{Issue: 5, Kind: "prerequisite"}}}, nil, ""},
		{"unlabelled dropped", Input{Target: cand(10), Candidates: []Candidate{{Number: 5, Open: true}},
			Suggested: []closeout.BlockedBy{{Issue: 5, Kind: "prerequisite"}}}, nil, ""},
		{"self dropped", Input{Target: cand(10), Suggested: []closeout.BlockedBy{{Issue: 10, Kind: "naming"}}}, nil, ""},
		{"existing link kept once", Input{Target: cand(10, "a.go"), Candidates: []Candidate{cand(5, "a.go")},
			Current: map[int][]int{10: {5}}}, nil, ""},
		{"removed pair not re-added", Input{Target: cand(10, "a.go"), Candidates: []Candidate{cand(5, "a.go")},
			Removed: map[[2]int]bool{{10, 5}: true}}, nil, ""},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			r := Plan(tc.in)
			if got := edges(r); !reflect.DeepEqual(got, tc.want) {
				t.Fatalf("edges = %v, want %v (notes %v)", got, tc.want, r.Notes)
			}
			if tc.kind != "" && r.Edges[0].Kind != tc.kind {
				t.Errorf("kind = %s, want %s", r.Edges[0].Kind, tc.kind)
			}
		})
	}
}

func parkedC(c Candidate) Candidate { c.Parked = true; return c }

func TestPlanSkippedNote(t *testing.T) {
	r := Plan(Input{Target: cand(10, "a.go"), Candidates: []Candidate{parkedC(cand(5, "a.go"))}})
	if !reflect.DeepEqual(r.Skipped, []string{"not linked to #5: on hold"}) || r.Target != 10 {
		t.Fatalf("skipped = %v target %d", r.Skipped, r.Target)
	}
}

func TestPlanRelease(t *testing.T) {
	row := func(blocker int, kind string) state.Dep {
		return state.Dep{Issue: 10, Blocker: blocker, Kind: kind, Why: "w", State: state.DepAdded}
	}
	parkedSet := map[int]bool{5: true}
	tests := []struct {
		name    string
		rows    []state.Dep
		parked  map[int]bool
		in      Input
		reverse bool
		want    int // moves
		reason  string
	}{
		{"overlap reverses", []state.Dep{row(5, "overlap")}, parkedSet, Input{Current: map[int][]int{10: {5}}}, true, 1, ""},
		{"migration reverses", []state.Dep{row(5, "migration")}, parkedSet, Input{Current: map[int][]int{10: {5}}}, true, 1, ""},
		{"prerequisite untouched", []state.Dep{row(5, "prerequisite")}, parkedSet, Input{Current: map[int][]int{10: {5}}}, false, 0, ""},
		{"naming untouched", []state.Dep{row(5, "naming")}, parkedSet, Input{Current: map[int][]int{10: {5}}}, false, 0, ""},
		{"human link (no row) untouched", nil, parkedSet, Input{Current: map[int][]int{10: {5}}}, false, 0, ""},
		{"removed row untouched", []state.Dep{{Issue: 10, Blocker: 5, Kind: "overlap", State: state.DepRemoved}}, parkedSet, Input{Current: map[int][]int{10: {5}}}, false, 0, ""},
		{"not parked untouched", []state.Dep{row(5, "overlap")}, map[int]bool{}, Input{Current: map[int][]int{10: {5}}}, false, 0, ""},
		{"link gone from GitHub untouched", []state.Dep{row(5, "overlap")}, parkedSet, Input{Current: map[int][]int{10: {}}}, false, 0, ""},
		{"parked at the cap drops", []state.Dep{row(5, "overlap")}, parkedSet, Input{Current: map[int][]int{10: {5}, 5: {1, 2, 3, 4, 6}}}, false, 1, "blockers already"},
		{"reverse removed by a person drops", []state.Dep{row(5, "overlap")}, parkedSet, Input{Current: map[int][]int{10: {5}}, Removed: map[[2]int]bool{{5, 10}: true}}, false, 1, "removed"},
		{"reverse exists drops", []state.Dep{row(5, "overlap")}, parkedSet, Input{Current: map[int][]int{10: {5}, 5: {10}}}, false, 1, "exists"},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			got := PlanRelease(10, tc.parked, tc.rows, tc.in)
			if len(got) != tc.want {
				t.Fatalf("moves = %+v", got)
			}
			if tc.want == 0 {
				return
			}
			if got[0].Reverse != tc.reverse || !strings.Contains(got[0].Reason, tc.reason) {
				t.Fatalf("move = %+v", got[0])
			}
		})
	}
}

func TestOrder(t *testing.T) {
	mk := func(n, stage, p int) Candidate { return Candidate{Number: n, Stage: stage, Priority: p} }
	tests := []struct {
		name string
		a, b Candidate
		want bool
	}{
		{"review beats work", mk(9, StageInReview, 4), mk(1, StageInWork, 1), true},
		{"work beats approved", mk(9, StageInWork, 4), mk(1, StageApproved, 1), true},
		{"approved beats other", mk(9, StageApproved, 4), mk(1, StageOther, 1), true},
		{"lower p first", mk(9, StageApproved, 1), mk(1, StageApproved, 2), true},
		{"p set beats no p", mk(9, StageApproved, 3), mk(1, StageApproved, 0), true},
		{"older first", mk(1, StageApproved, 2), mk(9, StageApproved, 2), true},
		{"newer is later", mk(9, StageApproved, 2), mk(1, StageApproved, 2), false},
	}
	for _, tc := range tests {
		if got := Order(tc.a, tc.b); got != tc.want {
			t.Errorf("%s: Order = %v", tc.name, got)
		}
	}
}

func TestCap(t *testing.T) {
	in := Input{Target: cand(100)}
	for n := 1; n <= 7; n++ {
		in.Candidates = append(in.Candidates, cand(n))
		in.Suggested = append(in.Suggested, closeout.BlockedBy{Issue: n, Kind: "prerequisite"})
	}
	if got := len(Plan(in).Edges); got != closeout.MaxBlockedBy {
		t.Fatalf("edges = %d", got)
	}
}

func TestFilesOf(t *testing.T) {
	plan := "Edit `internal/a.go` and `internal/b.go`, add `internal/state/migrations/0010_x.sql` and `make test`; `nope/new.go`."
	exists := func(p string) bool { return p == "internal/a.go" || p == "internal/b.go" }
	f, m := FilesOf(plan, exists)
	if !reflect.DeepEqual(f, []string{"internal/a.go", "internal/b.go"}) || !reflect.DeepEqual(m, []string{"internal/state/migrations/0010_x.sql"}) {
		t.Fatalf("files %v migrations %v", f, m)
	}
}

// ---- Apply, against the fake GitHub and a real store ----

// fx writes through to the fake, or only counts when dry.
type fx struct {
	f        *fake.Fake
	dry      bool
	adds     int
	dels     int
	delErr   error
	comments int
}

func (x *fx) DryRun() bool { return x.dry }
func (x *fx) AddBlockedBy(ctx context.Context, n, b int) error {
	x.adds++
	if x.dry {
		return nil
	}
	return x.f.AddBlockedBy(ctx, n, b)
}
func (x *fx) DeleteBlockedBy(ctx context.Context, n, b int) error {
	x.dels++
	if x.delErr != nil {
		return x.delErr
	}
	if x.dry {
		return nil
	}
	return x.f.DeleteBlockedBy(ctx, n, b)
}
func (x *fx) CreateComment(ctx context.Context, n int, body string) (github.Comment, error) {
	x.comments++
	return x.f.CreateComment(ctx, n, body)
}

type env struct {
	f  *fake.Fake
	st *state.Store
	x  *fx
}

func newEnv(t *testing.T, dry bool) *env {
	t.Helper()
	f := fake.New()
	for i := 0; i < 4; i++ {
		f.SeedIssue(github.Issue{Title: "i", State: github.StateOpen})
	}
	st, err := state.Open(context.Background(), t.TempDir(), state.Options{})
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		if err := st.Close(); err != nil {
			t.Errorf("close state store: %v", err)
		}
	})
	return &env{f, st, &fx{f: f, dry: dry}}
}

func (e *env) blockers(ctx context.Context, n int) ([]int, error) {
	refs, err := e.f.BlockedBy(ctx, n)
	var out []int
	for _, r := range refs {
		out = append(out, r.Number)
	}
	return out, err
}

func edge(issue, blocker int) Result {
	return Result{Edges: []Edge{{Issue: issue, Blocker: blocker, Kind: "overlap", Why: "same file"}}}
}

func TestApplySetsLinkRecordsAndCommentsOnce(t *testing.T) {
	ctx := context.Background()
	e := newEnv(t, false)
	Apply(ctx, e.x, e.st, e.blockers, edge(2, 1))
	Apply(ctx, e.x, e.st, e.blockers, edge(2, 1)) // same set again
	if b, _ := e.blockers(ctx, 2); !reflect.DeepEqual(b, []int{1}) {
		t.Fatalf("blockers = %v", b)
	}
	if e.x.comments != 1 {
		t.Fatalf("comments = %d, want 1", e.x.comments)
	}
	Apply(ctx, e.x, e.st, e.blockers, edge(2, 3)) // changed set: one more comment
	if e.x.comments != 2 {
		t.Fatalf("comments = %d, want 2", e.x.comments)
	}
}

func TestApplyDryRun(t *testing.T) {
	ctx := context.Background()
	e := newEnv(t, true)
	Apply(ctx, e.x, e.st, e.blockers, edge(2, 1))
	if e.x.adds != 1 || e.x.comments != 0 {
		t.Fatalf("adds %d comments %d", e.x.adds, e.x.comments)
	}
	if b, _ := e.blockers(ctx, 2); len(b) != 0 {
		t.Fatalf("a link reached GitHub: %v", b)
	}
	if rows, _ := e.st.DepsOf(ctx, 2); len(rows) != 0 {
		t.Fatalf("state changed: %+v", rows)
	}
}

func TestApplyAvoidsCycles(t *testing.T) {
	ctx := context.Background()
	e := newEnv(t, false)
	e.f.SetBlockedBy(1, github.IssueRef{Number: 2}) // 1 blocked by 2
	Apply(ctx, e.x, e.st, e.blockers, edge(2, 1))   // would close 2<-1<-2
	if e.x.adds != 0 {
		t.Fatal("added a link that closes a cycle")
	}
	// A longer chain: 1<-2<-3 exists, so 3<-1 would close it... 3 blocked by 1.
	e.f.SetBlockedBy(1, github.IssueRef{Number: 2})
	e.f.SetBlockedBy(2, github.IssueRef{Number: 3})
	Apply(ctx, e.x, e.st, e.blockers, edge(3, 1))
	if e.x.adds != 0 {
		t.Fatal("added a link that closes a longer cycle")
	}
	// Two edges in one batch that together close a cycle: the second is skipped.
	e2 := newEnv(t, false)
	Apply(ctx, e2.x, e2.st, e2.blockers, Result{Edges: []Edge{
		{Issue: 1, Blocker: 2, Kind: "overlap"}, {Issue: 2, Blocker: 1, Kind: "overlap"}}})
	if e2.x.adds != 1 {
		t.Fatalf("adds = %d, want 1", e2.x.adds)
	}
}

func TestRemovedLinkIsRemembered(t *testing.T) {
	ctx := context.Background()
	e := newEnv(t, false)
	Apply(ctx, e.x, e.st, e.blockers, edge(2, 1))
	e.f.RemoveBlockedBy(2, 1) // a person removes it in the sidebar
	live, _ := e.blockers(ctx, 2)
	if err := Sync(ctx, e.st, 2, live); err != nil {
		t.Fatal(err)
	}
	rows, _ := e.st.DepsOf(ctx, 2)
	if len(rows) != 1 || rows[0].State != state.DepRemoved {
		t.Fatalf("rows = %+v", rows)
	}
	// Plan sees the removal and does not propose it again.
	in := Input{Target: cand(2, "a.go"), Candidates: []Candidate{cand(1, "a.go")}, Removed: map[[2]int]bool{{2, 1}: true}}
	if got := Plan(in).Edges; len(got) != 0 {
		t.Fatalf("re-added: %+v", got)
	}
	// And even a forced record cannot flip it back.
	if err := e.st.RecordDepAdded(ctx, state.Dep{Issue: 2, Blocker: 1, Kind: "overlap"}); err != nil {
		t.Fatal(err)
	}
	if rows, _ := e.st.DepsOf(ctx, 2); rows[0].State != state.DepRemoved {
		t.Fatal("removed state was overwritten")
	}
}

func TestCommentBody(t *testing.T) {
	got := CommentBody([]state.Dep{{Blocker: 745, Kind: "prerequisite", Why: "needs the issues loop", State: state.DepAdded},
		{Blocker: 9, Kind: "overlap", State: state.DepRemoved}})
	want := Marker + "\nard marked this blocked by #745 (prerequisite: needs the issues loop). Remove it in the sidebar if that's wrong.\n"
	if got != want {
		t.Fatalf("got %q", got)
	}
}

func TestStageOf(t *testing.T) {
	tests := []struct {
		ls   []string
		want int
	}{
		{[]string{"ard:approved"}, StageApproved},
		{[]string{"ard:approved", "ard:worker:engineer:running"}, StageInWork},
		{[]string{"ard:worker:engineer", "ard:review:eng-review"}, StageInReview},
		{[]string{"ard:p1", "bug"}, StageOther},
	}
	for _, tc := range tests {
		if got := stageOf(tc.ls); got != tc.want {
			t.Errorf("%v = %d, want %d", tc.ls, got, tc.want)
		}
	}
}

func TestIgnored(t *testing.T) {
	for p, want := range map[string]bool{
		".ard/1/plan.md": true, ".ard-input/1/issue.md": true, "docs/proposal.md": true,
		"docs/layout.md": true, "README.md": true, "CLAUDE.md": true, "AGENTS.md": true,
		"go.mod": true, "go.sum": true,
		"internal/deps/deps.go": false, "docs/site/install.md": true, "docs/site/a/b.md": true, "docs/sitemap.md": false, "internal/docs/site/x.go": false, "ard/x.go": false,
		"sub/README.md": false, "": false,
	} {
		if got := Ignored(p); got != want {
			t.Errorf("Ignored(%q) = %v, want %v", p, got, want)
		}
	}
}

func TestWouldCycle(t *testing.T) {
	boom := errors.New("boom")
	chain := map[int][]int{}
	for n := 100; n < 200; n++ {
		chain[n] = []int{n + 1}
	}
	tests := []struct {
		name           string
		blockers       map[int][]int
		pending        []Edge
		issue, blocker int
		want           bool
		wantErr        error
	}{
		{name: "direct", blockers: map[int][]int{2: {1}}, issue: 1, blocker: 2, want: true},
		{name: "transitive", blockers: map[int][]int{3: {2}, 2: {1}}, issue: 1, blocker: 3, want: true},
		{name: "none", blockers: map[int][]int{2: {3}}, issue: 1, blocker: 2},
		{name: "self", issue: 1, blocker: 1, want: true},
		{name: "pending closes", pending: []Edge{{Issue: 2, Blocker: 1}}, issue: 1, blocker: 2, want: true},
		{name: "pending unrelated", pending: []Edge{{Issue: 5, Blocker: 6}}, issue: 1, blocker: 2},
		{name: "diamond", blockers: map[int][]int{2: {3, 4}, 3: {5}, 4: {5}}, issue: 1, blocker: 2},
		{name: "existing cycle", blockers: map[int][]int{2: {3}, 3: {2}}, issue: 1, blocker: 2},
		{name: "error", blockers: map[int][]int{2: {3}}, issue: 1, blocker: 9, wantErr: boom},
		{name: "maxWalk", blockers: chain, issue: 100 + maxWalk + 10, blocker: 100},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			fn := func(_ context.Context, n int) ([]int, error) {
				if tt.wantErr != nil && n == 9 {
					return nil, boom
				}
				return tt.blockers[n], nil
			}
			got, err := WouldCycle(context.Background(), fn, tt.pending, tt.issue, tt.blocker)
			if !errors.Is(err, tt.wantErr) || got != tt.want {
				t.Errorf("got (%v, %v), want (%v, %v)", got, err, tt.want, tt.wantErr)
			}
		})
	}
}

// ---- Release ----

func releaseEnv(t *testing.T, dry bool) *env {
	e := newEnv(t, dry)
	ctx := context.Background()
	// 2 is blocked by 1 (ard, overlap); 3 is blocked by 1 (ard, prerequisite) and 4 (a person).
	for _, d := range []state.Dep{
		{Issue: 2, Blocker: 1, Kind: "overlap", Why: "same file"},
		{Issue: 3, Blocker: 1, Kind: "prerequisite", Why: "needs it"},
	} {
		if err := e.st.RecordDepAdded(ctx, d); err != nil {
			t.Fatal(err)
		}
	}
	e.f.SetBlockedBy(2, github.IssueRef{Number: 1})
	e.f.SetBlockedBy(3, github.IssueRef{Number: 1}, github.IssueRef{Number: 4})
	return e
}

func movesFor(e *env, issue int, parked ...int) []Move {
	ctx := context.Background()
	p := map[int]bool{}
	cur := map[int][]int{}
	for n := 1; n <= 4; n++ {
		cur[n], _ = e.blockers(ctx, n)
	}
	for _, n := range parked {
		p[n] = true
	}
	rows, _ := e.st.DepsOf(ctx, issue)
	return PlanRelease(issue, p, rows, Input{Current: cur, Removed: map[[2]int]bool{}})
}

func TestReleaseReverses(t *testing.T) {
	ctx := context.Background()
	e := releaseEnv(t, false)
	Release(ctx, e.x, e.st, e.blockers, movesFor(e, 2, 1))
	if b, _ := e.blockers(ctx, 2); len(b) != 0 {
		t.Fatalf("2 still blocked by %v", b)
	}
	if b, _ := e.blockers(ctx, 1); !reflect.DeepEqual(b, []int{2}) {
		t.Fatalf("1 blockers = %v", b)
	}
	rows, _ := e.st.DepsOf(ctx, 2)
	if len(rows) != 1 || rows[0].State != state.DepRemoved {
		t.Fatalf("rows of 2 = %+v", rows)
	}
	rows, _ = e.st.DepsOf(ctx, 1)
	if len(rows) != 1 || rows[0].Blocker != 2 || rows[0].State != state.DepAdded || rows[0].Kind != "overlap" {
		t.Fatalf("rows of 1 = %+v", rows)
	}
	if e.x.comments != 2 {
		t.Fatalf("comments = %d, want one per touched issue", e.x.comments)
	}
	// A second pass finds nothing to do and posts nothing.
	Release(ctx, e.x, e.st, e.blockers, movesFor(e, 2, 1))
	if e.x.comments != 2 || e.x.dels != 1 {
		t.Fatalf("rerun: comments %d dels %d", e.x.comments, e.x.dels)
	}
}

func TestReleaseLeavesPrerequisiteAndHumanLinks(t *testing.T) {
	ctx := context.Background()
	e := releaseEnv(t, false)
	if m := movesFor(e, 3, 1, 4); len(m) != 0 {
		t.Fatalf("moves = %+v", m)
	}
	Release(ctx, e.x, e.st, e.blockers, movesFor(e, 3, 1, 4))
	if b, _ := e.blockers(ctx, 3); len(b) != 2 || e.x.dels != 0 {
		t.Fatalf("blockers = %v dels %d", b, e.x.dels)
	}
}

func TestReleaseDropsOnCycle(t *testing.T) {
	ctx := context.Background()
	e := releaseEnv(t, false)
	// 2 also waits on 4, which waits on 1: making 1 wait on 2 would close a cycle through 4.
	e.f.SetBlockedBy(2, github.IssueRef{Number: 1}, github.IssueRef{Number: 4})
	e.f.SetBlockedBy(4, github.IssueRef{Number: 1})
	Release(ctx, e.x, e.st, e.blockers, movesFor(e, 2, 1))
	if b, _ := e.blockers(ctx, 2); !reflect.DeepEqual(b, []int{4}) {
		t.Fatalf("2 blockers = %v", b)
	}
	if b, _ := e.blockers(ctx, 1); len(b) != 0 {
		t.Fatalf("a reverse that closes a cycle was added: %v", b)
	}
	if e.x.comments != 1 {
		t.Fatalf("comments = %d", e.x.comments)
	}
}

func TestReleaseDryRunAndErrors(t *testing.T) {
	ctx := context.Background()
	e := releaseEnv(t, true)
	Release(ctx, e.x, e.st, e.blockers, movesFor(e, 2, 1))
	if b, _ := e.blockers(ctx, 2); !reflect.DeepEqual(b, []int{1}) || e.x.comments != 0 {
		t.Fatalf("dry-run changed GitHub: %v comments %d", b, e.x.comments)
	}
	if rows, _ := e.st.DepsOf(ctx, 2); rows[0].State != state.DepAdded {
		t.Fatalf("dry-run changed state: %+v", rows)
	}
	if rows, _ := e.st.DepsOf(ctx, 1); len(rows) != 0 {
		t.Fatalf("dry-run recorded: %+v", rows)
	}
	e = releaseEnv(t, false)
	e.x.delErr = errors.New("boom")
	Release(ctx, e.x, e.st, e.blockers, movesFor(e, 2, 1))
	if rows, _ := e.st.DepsOf(ctx, 2); rows[0].State != state.DepAdded || e.x.comments != 0 {
		t.Fatalf("a failed delete was recorded: %+v", rows)
	}
}

func TestRunnerRelease(t *testing.T) {
	ctx := context.Background()
	e := releaseEnv(t, false)
	if err := e.f.AddLabels(ctx, 1, "ard:hold"); err != nil {
		t.Fatal(err)
	}
	r := &Runner{
		Issues: func(ctx context.Context) ([]github.Issue, error) {
			return e.f.ListIssues(ctx, github.ListIssuesOpts{State: github.StateOpen})
		},
		BlockedBy: e.f.BlockedBy,
		Store:     e.st,
		Effects:   e.x,
	}
	r.Release(ctx, 2)
	if b, _ := e.blockers(ctx, 2); len(b) != 0 {
		t.Fatalf("2 still blocked by %v", b)
	}
	if b, _ := e.blockers(ctx, 1); !reflect.DeepEqual(b, []int{2}) {
		t.Fatalf("1 blockers = %v", b)
	}
	r.Release(ctx, 3) // prerequisite on the parked issue and a human link: untouched
	if b, _ := e.blockers(ctx, 3); len(b) != 2 {
		t.Fatalf("3 blockers = %v", b)
	}
}
