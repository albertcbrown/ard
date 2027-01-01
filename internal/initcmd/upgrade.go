package initcmd

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"os"

	"github.com/albertcbrown/ard/internal/committer"
	"github.com/albertcbrown/ard/internal/effects"
	"github.com/albertcbrown/ard/internal/github"
	"github.com/albertcbrown/ard/internal/gitx"
)

// ErrBranchExists is returned by Propose when ard-init is already on the
// remote. Nothing is pushed; Preview.Existing says what to do.
var ErrBranchExists = errors.New("branch ard-init already exists on the remote")

// ErrNothingToPropose is returned by Propose when main already has every
// starter file, or only edited files differ.
var ErrNothingToPropose = errors.New("nothing to propose: main already has the starter files, or only edited ones differ")

// UpgradeDeps is what Plan and Propose need: the same inputs as `ard init
// --pr`, supplied by `ard serve`. Every write goes through Effects.
type UpgradeDeps struct {
	Root      string // checkout used as the object store
	Repo      github.Repo
	Reader    github.Reader
	Effects   effects.Effects
	RemoteURL string
	Token     gitx.TokenFunc
	AuthKind  github.AuthKind
	Version   string
	Log       *slog.Logger
	// Replace lists edited starter files to write as the starter.
	Replace []string
	// AgentImage is true when ARD_AGENT_IMAGE is set for this process.
	AgentImage bool
}

// LeftFile is an edited file the upgrade leaves alone.
type LeftFile struct {
	Path string
	Diff string // main against the starter
	// Locked is true for config.yaml and the context docs, which are never replaced.
	Locked bool
}

// ExistingBranch describes an ard-init branch already on the remote.
type ExistingBranch struct {
	PR      int    // open PR number; 0 when none
	URL     string // open PR link
	Message string // one line for the operator
}

// Preview is what an upgrade would do, computed without writing anything.
type Preview struct {
	Update, Create, Dropped []string
	Left                    []LeftFile
	Replace                 []string // edited files the PR replaces with the starter
	Existing                *ExistingBranch
	// NeedsAgentImage lists "<dir>/<name>" of proposed roles that ard serve
	// skips while no agent image is set.
	NeedsAgentImage []string
}

// Files is the number of files the PR adds or updates.
func (p Preview) Files() int { return len(p.Update) + len(p.Create) }

func (u UpgradeDeps) deps() deps {
	return deps{Repo: u.Repo, Reader: u.Reader, Effects: u.Effects, RemoteURL: u.RemoteURL, Token: u.Token, AuthKind: u.AuthKind}
}

func previewOf(pl Result) Preview {
	var p Preview
	for _, o := range pl.Ops {
		switch o.Act {
		case actUpdate:
			p.Update = append(p.Update, o.File.Path)
		case actCreate:
			p.Create = append(p.Create, o.File.Path)
		case actEdited:
			p.Left = append(p.Left, LeftFile{Path: o.File.Path, Diff: o.Diff, Locked: !ReplaceAllowed(o.File.Path)})
		case actReplace:
			p.Replace = append(p.Replace, o.File.Path)
		}
	}
	p.Dropped = pl.Dropped
	return p
}

// existingBranch looks up the open PR of ard-init.
func existingBranch(ctx context.Context, d deps) *ExistingBranch {
	if prs, err := d.Reader.ListPRs(ctx, github.ListPRsOpts{Head: committer.InitBranch, State: github.StateOpen}); err == nil && len(prs) > 0 {
		return &ExistingBranch{PR: prs[0].Number, URL: prs[0].URL,
			Message: fmt.Sprintf("branch ard-init exists: open PR #%d %s", prs[0].Number, prs[0].URL)}
	}
	return &ExistingBranch{Message: "branch ard-init exists with no open PR; merge or delete it"}
}

// prepareUpgrade runs the shared steps and returns the prepared plan, a
// temporary directory the caller removes, and the Preview.
func prepareUpgrade(ctx context.Context, u UpgradeDeps) (prepared, Preview, func(), error) {
	d := u.deps()
	id, err := d.Reader.Identity(ctx)
	if err != nil {
		return prepared{}, Preview{}, nil, fmt.Errorf("ard init: identify github user: %w", err)
	}
	tmp, err := os.MkdirTemp("", "ard-init-")
	if err != nil {
		return prepared{}, Preview{}, nil, fmt.Errorf("ard init: %w", err)
	}
	cleanup := func() { _ = os.RemoveAll(tmp) }
	log := u.Log
	if log == nil {
		log = slog.New(slog.DiscardHandler)
	}
	pp, err := prepare(ctx, d, prepIn{Root: u.Root, Tmp: tmp, Version: u.Version, Log: log, Bot: id, Replace: u.Replace})
	if errors.Is(err, committer.ErrInitExists) {
		cleanup()
		return prepared{}, Preview{Existing: existingBranch(ctx, d)}, nil, ErrBranchExists
	}
	if err != nil {
		cleanup()
		return prepared{}, Preview{}, nil, err
	}
	pv := previewOf(pp.pl)
	for _, r := range agentImageRoles(pp.pl, pp.res, u.AgentImage) {
		pv.NeedsAgentImage = append(pv.NeedsAgentImage, roleRef(r))
	}
	return pp, pv, cleanup, nil
}

// Plan reports what an upgrade would do. It writes nothing. When ard-init is
// already on the remote it returns a Preview with Existing set and no error.
func Plan(ctx context.Context, u UpgradeDeps) (Preview, error) {
	_, pv, cleanup, err := prepareUpgrade(ctx, u)
	if errors.Is(err, ErrBranchExists) {
		return pv, nil
	}
	if err != nil {
		return Preview{}, err
	}
	cleanup()
	return pv, nil
}

// Propose is `ard init --pr` without the printing: it pushes ard-init through
// committer.Init and opens the PR, all through u.Effects (so --dry-run only
// records them). Edited files are written only when named in u.Replace. When ard-init exists it
// pushes nothing and returns ErrBranchExists with Preview.Existing set.
func Propose(ctx context.Context, u UpgradeDeps) (github.PullRequest, Preview, error) {
	pp, pv, cleanup, err := prepareUpgrade(ctx, u)
	if err != nil {
		return github.PullRequest{}, pv, err
	}
	defer cleanup()
	d := u.deps()
	if len(pp.toWrite) == 0 {
		return github.PullRequest{}, pv, ErrNothingToPropose
	}
	pres, err := pp.in.Propose(ctx, pp.base, pp.toWrite)
	switch {
	case errors.Is(err, committer.ErrInitExists):
		pv.Existing = existingBranch(ctx, d)
		return github.PullRequest{}, pv, ErrBranchExists
	case err != nil:
		return github.PullRequest{}, pv, fmt.Errorf("ard init: %w", err)
	case pres.NoOp:
		return github.PullRequest{}, pv, ErrNothingToPropose
	}
	pr, err := u.Effects.CreatePR(ctx, github.NewPR{
		Title: prTitle, Body: initBody(pp.pl, pp.prep, pp.res, u.AuthKind), Head: committer.InitBranch, Base: "main",
	})
	if err != nil {
		return github.PullRequest{}, pv, fmt.Errorf("ard init: branch %s pushed but opening the PR failed: %w; open it by hand, or delete the branch and rerun", committer.InitBranch, err)
	}
	return pr, pv, nil
}
