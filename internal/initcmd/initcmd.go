// Package initcmd implements `ard init`: write the starter .ard/ tree
// (internal/roles.FS) into the local checkout, or with --pr propose it as a
// PR on branch ard-init. It never writes main and never deletes a file.
// Labels are synced by `ard setup`.
package initcmd

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"os"
	"os/exec"
	"path/filepath"
	"strings"

	"github.com/albertcbrown/ard/internal/cli"
	"github.com/albertcbrown/ard/internal/committer"
	"github.com/albertcbrown/ard/internal/config"
	"github.com/albertcbrown/ard/internal/effects"
	"github.com/albertcbrown/ard/internal/github"
	"github.com/albertcbrown/ard/internal/gitx"
	"github.com/albertcbrown/ard/internal/setupcmd"
)

// prTitle is the title of the PR init opens.
const prTitle = "ard init: starter .ard/ configuration"

// deps is what run needs from the outside; tests supply the GitHub fake,
// effects.NewLive(fake, gitx.New(""), log) and a file:// remote.
type deps struct {
	Repo      github.Repo
	Reader    github.Reader
	Effects   effects.Effects
	RemoteURL string
	Token     gitx.TokenFunc
	AuthKind  github.AuthKind
	Close     func() error // optional
}

// Init is the handler behind `ard init`.
func Init(ctx context.Context, e *cli.Env, o cli.InitOpts) error {
	if !o.PR {
		return runLocal(ctx, e, o, localPermissions(e))
	}
	return run(ctx, e, o, func(ctx context.Context, root string) (deps, error) {
		repo, err := resolveRepo(ctx, e.Repo, root)
		if err != nil {
			return deps{}, err
		}
		auth, err := resolveAuth(ctx, e)
		if err != nil {
			return deps{}, err
		}
		fx, rd, err := effects.Open(ctx, effects.Options{
			DryRun: e.DryRun,
			GitHub: github.Config{Repo: repo, Auth: auth, Log: e.Log},
			Log:    e.Log,
		})
		if err != nil {
			return deps{}, fmt.Errorf("ard init: %w", err)
		}
		d := deps{Repo: repo, Reader: rd, Effects: fx, Token: auth.Token, AuthKind: auth.Kind(), RemoteURL: fmt.Sprintf("https://github.com/%s.git", repo)}
		if c, ok := fx.(interface{ Close() error }); ok {
			d.Close = c.Close
		}
		return d, nil
	})
}

// localPermissions runs the permission check for local mode. Local mode
// needs no GitHub App, so anything that stops the check is only reported.
func localPermissions(e *cli.Env) permFunc {
	return func(ctx context.Context, root string) (setupcmd.Row, error) {
		repo, err := resolveRepo(ctx, e.Repo, root)
		if err != nil {
			return setupcmd.Row{}, err
		}
		auth, err := github.AuthFromEnv(os.Getenv, os.ReadFile)
		if err != nil {
			return setupcmd.Row{}, err
		}
		fx, rd, err := effects.Open(ctx, effects.Options{
			DryRun: true,
			GitHub: github.Config{Repo: repo, Auth: auth, Log: e.Log},
			Log:    e.Log,
		})
		if err != nil {
			return setupcmd.Row{}, err
		}
		if c, ok := fx.(interface{ Close() error }); ok {
			defer func() { _ = c.Close() }() // read-only; close error is not actionable
		}
		return setupcmd.CheckPermissions(ctx, rd, repo), nil
	}
}

// Seams for tests, as in servecmd.
var (
	lookPath = exec.LookPath
	runGh    = github.ExecRun
)

// resolveAuth reads credentials from the environment and, when none are set,
// falls back to the gh CLI's token. The token stays in memory.
func resolveAuth(ctx context.Context, e *cli.Env) (github.Auth, error) {
	auth, err := github.AuthFromEnv(os.Getenv, os.ReadFile)
	if errors.Is(err, github.ErrNoCredentials) {
		ta, gerr := github.GhFallback(ctx, lookPath, runGh, e.Stderr)
		if gerr != nil {
			return nil, fmt.Errorf("ard init: %w", gerr)
		}
		return ta, nil
	}
	if err != nil {
		return nil, fmt.Errorf("ard init: %w", err)
	}
	return auth, nil
}

// resolveRepo takes --repo, or falls back to the origin remote of root. Its
// errors never include the remote URL, which may embed a token.
func resolveRepo(ctx context.Context, flag, root string) (github.Repo, error) {
	if flag != "" {
		r, err := github.ParseRepo(flag)
		if err != nil {
			return github.Repo{}, fmt.Errorf("ard init: %w", err)
		}
		return r, nil
	}
	url, err := gitx.New("").RemoteURL(ctx, root, "origin")
	if err != nil {
		return github.Repo{}, errors.New("ard init: --repo owner/repo is required (no origin remote to fall back on)")
	}
	r, err := github.RepoFromRemote(url)
	if err != nil {
		return github.Repo{}, errors.New("ard init: --repo owner/repo is required (origin remote is not a github.com owner/repo URL)")
	}
	return r, nil
}

// run does every check before any write; see the order in the comments.
func run(ctx context.Context, e *cli.Env, o cli.InitOpts, open func(ctx context.Context, root string) (deps, error)) error {
	// 1. The checkout is only the object store and the origin fallback.
	root, err := config.RepoRoot(e.ConfigPath)
	if err != nil {
		return fmt.Errorf("ard init: %w", err)
	}
	if root, err = filepath.Abs(root); err != nil {
		return fmt.Errorf("ard init: %w", err)
	}
	if _, err := os.Stat(filepath.Join(root, ".git")); err != nil {
		return fmt.Errorf("ard init: %s is not the root of a git repository (run it there, or pass --config <repo>/.ard/config.yaml)", root)
	}
	// 2-3. Repo and credentials.
	d, err := open(ctx, root)
	if err != nil {
		return err
	}
	if d.Close != nil {
		defer func() { _ = d.Close() }() // read-only; close error is not actionable
	}
	// 3b. The shared permission check: in --pr mode a failure stops the run.
	if row := setupcmd.CheckPermissions(ctx, d.Reader, d.Repo); row.Status != setupcmd.StatusOK {
		return fmt.Errorf("ard init: permissions: %s", row.Detail)
	}
	// 4. Who commits.
	id, err := d.Reader.Identity(ctx)
	if err != nil {
		return fmt.Errorf("ard init: identify github user: %w", err)
	}

	tmp, err := os.MkdirTemp("", "ard-init-")
	if err != nil {
		return fmt.Errorf("ard init: %w", err)
	}
	defer func() { _ = os.RemoveAll(tmp) }()

	// 5-6. Fetch main (refusing while ard-init exists), plan against it and
	// validate the result.
	pp, err := prepare(ctx, d, prepIn{Root: root, Tmp: tmp, Version: o.Version, Log: e.Log, Bot: id,
		Replace: o.Replace,
		Warn:    func(w string) { _, _ = fmt.Fprintln(e.Stderr, "warning: "+w) },
		Note:    func(s string) { _, _ = fmt.Fprintln(e.Stdout, s) }})
	if errors.Is(err, committer.ErrInitExists) {
		return initExistsErr(ctx, d)
	}
	if err != nil {
		return err
	}
	in, base, pl, ops, toWrite, res, prep := pp.in, pp.base, pp.pl, pp.pl.Ops, pp.toWrite, pp.res, pp.prep

	// 7. Propose.
	var pr github.PullRequest
	if len(toWrite) > 0 {
		pres, err := in.Propose(ctx, base, toWrite)
		switch {
		case errors.Is(err, committer.ErrInitExists):
			return initExistsErr(ctx, d)
		case err != nil:
			return fmt.Errorf("ard init: %w", err)
		case pres.NoOp:
			toWrite = nil
		}
	}
	if len(toWrite) == 0 {
		printDetected(e, prep)
		printLeftAlone(e, pl)
		_, _ = fmt.Fprintln(e.Stdout, "nothing to propose: main already has the starter files, or only edited ones differ")
		e.Log.InfoContext(ctx, "init.done", "repo", d.Repo.String(), "base", base, "files", 0, "pr", 0, "dry_run", e.DryRun)
		return nil
	}
	printDetected(e, prep)
	printOps(e, ops)
	printLeftAlone(e, pl)
	for _, r := range agentImageRoles(pl, pp.res, os.Getenv("ARD_AGENT_IMAGE") != "") {
		_, _ = fmt.Fprintf(e.Stdout, "note: %s needs ARD_AGENT_IMAGE; ard serve skips it until that is set\n", roleRef(r))
	}

	// 8. Open the PR.
	pr, err = d.Effects.CreatePR(ctx, github.NewPR{
		Title: prTitle, Body: initBody(pl, prep, res, d.AuthKind), Head: committer.InitBranch, Base: "main",
	})
	if err != nil {
		return fmt.Errorf("ard init: branch %s pushed but opening the PR failed: %w; open it by hand, or delete the branch and rerun", committer.InitBranch, err)
	}

	// 9. Report.
	if e.DryRun {
		_, _ = fmt.Fprintf(e.Stdout, "dry-run: would open a PR from %s\n", committer.InitBranch)
	} else {
		_, _ = fmt.Fprintf(e.Stdout, "opened PR #%d: %s\n", pr.Number, pr.URL)
	}
	_, _ = fmt.Fprintln(e.Stdout, "next: merge the PR, then run `ard setup`")
	e.Log.InfoContext(ctx, "init.done", "repo", d.Repo.String(), "base", base, "files", len(toWrite), "pr", pr.Number, "dry_run", e.DryRun)
	return nil
}

// printLeftAlone prints the files init did not touch: edited ones with their
// diff against the starter, and ones the starter dropped.
func printLeftAlone(e *cli.Env, pl Result) {
	for _, o := range pl.Ops {
		if o.Act == actEdited {
			_, _ = fmt.Fprintf(e.Stdout, "edited %s: left alone; the starter differs:\n%s", o.File.Path, o.Diff)
		}
	}
	for _, p := range pl.Dropped {
		_, _ = fmt.Fprintf(e.Stdout, "%s: no longer in the starter, left in place\n", p)
	}
}

// printOps writes one line per file the PR adds or updates.
func printOps(e *cli.Env, ops []op) {
	for _, o := range ops {
		if o.Act == actUnchanged || o.Act == actEdited {
			continue
		}
		verb := string(o.Act)
		if e.DryRun {
			verb = "would " + verb
		} else {
			verb += " "
		}
		mode := ""
		if o.File.Exec {
			mode = " (0755)"
		}
		_, _ = fmt.Fprintf(e.Stdout, "%s %s%s\n", verb, o.File.Path, mode)
	}
}

// initExistsErr is the refusal when ard-init is already on the remote. It
// names the open PR when there is one.
func initExistsErr(ctx context.Context, d deps) error {
	msg := "ard init: branch ard-init already exists on the remote"
	if prs, err := d.Reader.ListPRs(ctx, github.ListPRsOpts{Head: committer.InitBranch, State: github.StateOpen}); err == nil && len(prs) > 0 {
		msg += fmt.Sprintf(" (open PR #%d)", prs[0].Number)
	}
	return errors.New(strings.TrimSpace(msg) + "; merge or close it and delete the branch, then rerun")
}

// prepIn is what prepare needs beyond deps.
type prepIn struct {
	Root, Tmp, Version string
	Log                *slog.Logger
	Bot                github.Identity
	Warn               func(string) // lock parse warnings; may be nil
	Note               func(string) // progress lines; may be nil
	Replace            []string     // edited starter files to replace with the starter
}

// prepared is a plan against main's current tip, nothing written.
type prepared struct {
	in      *committer.Init
	base    string
	pl      Result
	toWrite []committer.InitFile
	res     *config.Resolved
	prep    Prepared
}

// prepare is steps 5 and 6 of run, shared with Plan and Propose: fetch main,
// plan against it and validate the resulting configuration. It returns
// committer.ErrInitExists unwrapped when ard-init is already on the remote.
func prepare(ctx context.Context, d deps, p prepIn) (prepared, error) {
	in, err := committer.NewInit(ctx, committer.Config{
		RepoDir: p.Root, WorkDir: filepath.Join(p.Tmp, "work"), RemoteURL: d.RemoteURL,
		Bot: p.Bot, Token: d.Token, Log: p.Log,
	}, d.Effects, nil)
	if err != nil {
		return prepared{}, fmt.Errorf("ard init: %w", err)
	}
	base, err := in.Base(ctx)
	switch {
	case errors.Is(err, committer.ErrInitExists):
		return prepared{}, committer.ErrInitExists
	case errors.Is(err, committer.ErrBranchGone):
		return prepared{}, fmt.Errorf("ard init: %s has no main branch; push an initial commit first", d.Repo)
	case err != nil:
		return prepared{}, fmt.Errorf("ard init: fetch main: %w", err)
	}
	files, err := starter()
	if err != nil {
		return prepared{}, fmt.Errorf("ard init: %w", err)
	}
	snap := filepath.Join(p.Tmp, "main")
	if err := gitx.New("").ExportPaths(ctx, p.Root, base, snap, append(append(append(config.SourcePaths(), ContextPaths()...), markerFiles()...), LockPath, GitignorePath)...); err != nil {
		return prepared{}, fmt.Errorf("ard init: read main's .ard/: %w", err)
	}
	existing := os.DirFS(snap)
	var lock Lock
	if data, err := os.ReadFile(filepath.Join(snap, filepath.FromSlash(LockPath))); err == nil {
		var warns []string
		lock, warns = ParseLock(data)
		for _, w := range warns {
			if p.Warn != nil {
				p.Warn(w)
			}
		}
	}
	prep := prepareFiles(files, existing, existing)
	replace, err := replaceSet(p.Replace, prep.Files)
	if err != nil {
		return prepared{}, err
	}
	pl, err := plan(existing, prep.Files, lock, replace)
	if err != nil {
		return prepared{}, fmt.Errorf("ard init: %w", err)
	}
	if p.Note != nil {
		for _, o := range pl.Ops {
			if replace[o.File.Path] && o.Act != actReplace {
				p.Note(fmt.Sprintf("%s is not edited on main: --replace ignored", o.File.Path))
			}
		}
	}
	pl.Dropped = withoutSkipped(pl.Dropped, prep.Skipped)
	toWrite := changed(pl.Ops)
	if nl := withLock(lock, pl.Ops, p.Version); len(toWrite) > 0 || !sameFiles(nl, lock) {
		if len(toWrite) == 0 && p.Note != nil {
			p.Note(fmt.Sprintf("recording %d unchanged starter files in %s", len(nl.Files)-len(lock.Files), LockPath))
		}
		data, err := nl.Marshal()
		if err != nil {
			return prepared{}, fmt.Errorf("ard init: %w", err)
		}
		toWrite = append(toWrite, committer.InitFile{Path: LockPath, Data: data})
	}
	if gi, ok := gitignoreFile(existing); ok {
		toWrite = append(toWrite, gi)
		pl.Gitignore = true
	}
	merged, err := overlay(existing, toWrite)
	if err != nil {
		return prepared{}, fmt.Errorf("ard init: %w", err)
	}
	res, err := config.LoadFS(merged, p.Root)
	if err != nil {
		return prepared{}, fmt.Errorf("ard init: the resulting configuration is invalid, nothing was written:\n%w", err)
	}
	return prepared{in: in, base: base, pl: pl, toWrite: toWrite, res: res, prep: prep}, nil
}

// replaceSet validates the paths to replace: each must be a starter file that
// ReplaceAllowed. The guard lives here so no caller can bypass it.
func replaceSet(paths []string, files []committer.InitFile) (map[string]bool, error) {
	if len(paths) == 0 {
		return nil, nil
	}
	in := map[string]bool{}
	for _, f := range files {
		in[f.Path] = true
	}
	set := map[string]bool{}
	for _, p := range paths {
		p = filepath.ToSlash(filepath.Clean(p))
		switch {
		case !ReplaceAllowed(p):
			return nil, fmt.Errorf("ard init: %s is always yours and is never replaced with the starter", p)
		case !in[p]:
			return nil, fmt.Errorf("ard init: %s is not a starter file", p)
		}
		set[p] = true
	}
	return set, nil
}
