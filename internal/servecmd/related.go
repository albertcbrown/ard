package servecmd

import (
	"context"
	"fmt"
	"time"

	"github.com/albertcbrown/ard/internal/github"
	"github.com/albertcbrown/ard/internal/mirror"
	"github.com/albertcbrown/ard/internal/snapshot"
	"github.com/albertcbrown/ard/internal/ui"
)

// relatedSource implements ui.RelatedSource. It reads GitHub only when a
// detail page opens and the cached answer is older than the cache's TTL, never
// from the snapshot tick.
type relatedSource struct {
	reader github.Reader // blocked-by goes through the caching reader so the cache stays warm
	cache  *snapshot.RelatedCache
	issues *mirror.Mirror
	now    func() time.Time
}

func newRelatedSource(r github.Reader, issues *mirror.Mirror) *relatedSource {
	return &relatedSource{reader: r, cache: snapshot.NewRelatedCache(), issues: issues, now: time.Now}
}

func relatedName(ref github.IssueRef) string {
	if ref.Repo != "" {
		return fmt.Sprintf("%s#%d", ref.Repo, ref.Number)
	}
	return fmt.Sprintf("#%d", ref.Number)
}

func relatedOf(ref github.IssueRef) snapshot.RelatedIssue {
	return snapshot.RelatedIssue{Name: relatedName(ref), Number: ref.Number, Repo: ref.Repo, State: string(ref.State), Reason: string(ref.StateReason), Title: ref.Title}
}

func relatedList(refs []github.IssueRef) []snapshot.RelatedIssue {
	out := make([]snapshot.RelatedIssue, 0, len(refs))
	for _, r := range refs {
		out = append(out, relatedOf(r))
	}
	return out
}

// Related returns the issues linked to issue n.
func (s *relatedSource) Related(ctx context.Context, n int) (ui.Related, error) {
	if s == nil {
		return ui.Related{}, nil // not wired (tests)
	}
	now := s.now()
	if r, ok := s.cache.Get(n, now); ok {
		return toUIRelated(r), nil
	}
	var r snapshot.Related
	fail := func(what string, err error) {
		if r.Err == "" {
			r.Err = fmt.Sprintf("%s: %v", what, err)
		}
	}
	if refs, err := s.reader.BlockedBy(ctx, n); err != nil {
		fail("blocked by", err)
		// Fall back to the blockers the cache knows.
		for _, is := range s.knownIssues() {
			if is.Number == n {
				for _, b := range is.Blockers {
					ri := snapshot.RelatedIssue{Name: b.Name, State: b.State, Reason: b.Reason}
					if _, err := fmt.Sscanf(b.Name, "#%d", &ri.Number); err != nil {
						ri.Number = 0
					}
					r.BlockedBy = append(r.BlockedBy, ri)
				}
			}
		}
	} else {
		r.BlockedBy = relatedList(refs)
	}
	if p, err := s.reader.ParentIssue(ctx, n); err != nil {
		fail("parent", err)
	} else if p != nil {
		ri := relatedOf(*p)
		r.Parent = &ri
	}
	if refs, err := s.reader.SubIssues(ctx, n); err != nil {
		fail("sub-issues", err)
	} else {
		r.SubIssues = relatedList(refs)
	}
	if refs, err := s.reader.Blocking(ctx, n); err != nil {
		fail("blocking", err)
		r.Blocking = s.derivedBlocking(n)
	} else {
		r.Blocking = relatedList(refs)
	}
	for _, is := range s.knownIssues() {
		if is.Number == n {
			r.PR = is.PR
		}
	}
	snapshot.SortRelated(r.BlockedBy)
	snapshot.SortRelated(r.Blocking)
	snapshot.SortRelated(r.SubIssues)
	if r.Err == "" {
		s.cache.Put(n, r, now)
	}
	r.At = now
	return toUIRelated(r), nil
}

func (s *relatedSource) knownIssues() []snapshot.CachedIssue {
	if s.issues == nil {
		return nil
	}
	return snapshot.IssuesFromMirror(append(s.issues.Open(), s.issues.Closed()...))
}

// derivedBlocking lists the known issues whose recorded blockers include n.
func (s *relatedSource) derivedBlocking(n int) []snapshot.RelatedIssue {
	name := fmt.Sprintf("#%d", n)
	var out []snapshot.RelatedIssue
	for _, is := range s.knownIssues() {
		for _, b := range is.Blockers {
			if b.Name == name {
				state := "open"
				if is.ClosedAt != (time.Time{}) {
					state = "closed"
				}
				out = append(out, snapshot.RelatedIssue{Name: fmt.Sprintf("#%d", is.Number), Number: is.Number, State: state, Reason: is.StateReason, Title: is.Title})
			}
		}
	}
	snapshot.SortRelated(out)
	return out
}

func toUIRelated(r snapshot.Related) ui.Related {
	out := ui.Related{Err: r.Err}
	add := func(kind string, is snapshot.RelatedIssue) {
		out.Rows = append(out.Rows, ui.RelatedRow{Kind: kind, Name: is.Name, Number: is.Number, Repo: is.Repo, State: is.State, Reason: is.Reason, Title: is.Title})
	}
	for _, is := range r.BlockedBy {
		add(ui.RelBlockedBy, is)
	}
	for _, is := range r.Blocking {
		add(ui.RelBlocking, is)
	}
	if r.Parent != nil {
		add(ui.RelParent, *r.Parent)
	}
	for _, is := range r.SubIssues {
		add(ui.RelSub, is)
	}
	if r.PR > 0 {
		out.Rows = append(out.Rows, ui.RelatedRow{Kind: ui.RelPR, Name: fmt.Sprintf("PR#%d", r.PR), Number: r.PR, PR: true})
	}
	return out
}
