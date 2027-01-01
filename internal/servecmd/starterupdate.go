package servecmd

import (
	"context"
	"errors"
	"fmt"
	"sync"

	"github.com/albertcbrown/ard/internal/github"
	"github.com/albertcbrown/ard/internal/initcmd"
	"github.com/albertcbrown/ard/internal/ui"
)

// starterSource is the command center's starter_update action. It runs the
// same code as `ard init --pr` (initcmd.Plan and initcmd.Propose), through
// the effect layer, so --dry-run records the commit, push and PR in the
// ledger. It never writes the local tree.
type starterSource struct {
	w *wiring

	mu      sync.Mutex
	running bool
}

var _ ui.StarterSource = (*starterSource)(nil)

func (s *starterSource) deps(replace ...string) initcmd.UpgradeDeps {
	w := s.w
	kind := github.AuthApp
	if w.Auth != nil {
		kind = w.Auth.Kind()
	}
	return initcmd.UpgradeDeps{
		Root: w.Root, Repo: w.Repo, Reader: w.Reader, Effects: w.Effects,
		RemoteURL: w.RemoteURL, Token: w.Token, AuthKind: kind, Version: w.Version, Log: w.Log, Replace: replace,
		AgentImage: w.AgentImage != "",
	}
}

// StarterPreview lists what the update would change. It writes nothing.
func (s *starterSource) StarterPreview(ctx context.Context) (ui.StarterPreview, error) {
	pv, err := initcmd.Plan(ctx, s.deps())
	if err != nil {
		return ui.StarterPreview{}, err
	}
	return toUIPreview(pv), nil
}

func toUIPreview(pv initcmd.Preview) ui.StarterPreview {
	out := ui.StarterPreview{Update: pv.Update, Create: pv.Create, Dropped: pv.Dropped, NeedsAgentImage: pv.NeedsAgentImage}
	for _, l := range pv.Left {
		out.Left = append(out.Left, ui.StarterFile{Path: l.Path, Diff: l.Diff, Locked: l.Locked})
	}
	if pv.Existing != nil {
		out.Existing = pv.Existing.Message
	}
	return out
}

// StarterConfirm proposes the update and returns the toast line. A second
// call while one runs is refused.
func (s *starterSource) StarterConfirm(ctx context.Context, replace []string) (string, error) {
	s.mu.Lock()
	if s.running {
		s.mu.Unlock()
		return "", errors.New("an update is already being proposed")
	}
	s.running = true
	s.mu.Unlock()
	defer func() { s.mu.Lock(); s.running = false; s.mu.Unlock() }()

	w := s.w
	pr, pv, err := initcmd.Propose(ctx, s.deps(replace...))
	switch {
	case errors.Is(err, initcmd.ErrBranchExists):
		if pv.Existing != nil {
			return pv.Existing.Message, nil // nothing was pushed
		}
		return "branch ard-init exists; merge or delete it", nil
	case errors.Is(err, initcmd.ErrNothingToPropose):
		return "nothing to propose: only edited files differ", nil
	case err != nil:
		return "", err
	}
	w.Log.Info("starter.update_proposed", "pr", pr.Number, "url", pr.URL, "files", pv.Files(), "edited_left", len(pv.Left), "replaced", len(pv.Replace), "dry_run", w.DryRun)
	if w.DryRun {
		s.comment(ctx, pv, pr)
		return "dry-run: would open the ard-init PR (see the ledger)", nil
	}
	w.drift.markProposed(pr.Number)
	s.comment(ctx, pv, pr)
	return fmt.Sprintf("opened PR #%d: %s", pr.Number, pr.URL), nil
}

// comment posts one status-issue comment per drift set: counts and the PR link.
func (s *starterSource) comment(ctx context.Context, pv initcmd.Preview, pr github.PullRequest) {
	w := s.w
	n := int(w.statusIssue.Load())
	if n <= 0 || !w.drift.claimComment() {
		return
	}
	body := fmt.Sprintf("Starter role files are behind the built-in starters: %d to update or add, %d edited and left alone, %d no longer in the starter. Update proposed in %s", pv.Files(), len(pv.Left), len(pv.Dropped), pr.URL)
	if _, err := w.Effects.CreateComment(ctx, n, body); err != nil {
		w.Log.Warn("starter.comment_failed", "error", err)
	}
}
