package starterdrift

import (
	"context"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"

	"github.com/albertcbrown/ard/internal/config"
	"github.com/albertcbrown/ard/internal/gitx"
	"github.com/albertcbrown/ard/internal/roles"
)

// readLock reads the lock from fsys; a missing or unreadable file gives an
// empty Lock.
func readLock(fsys fs.FS) Lock {
	data, err := fs.ReadFile(fsys, LockPath)
	if err != nil {
		return Lock{Files: map[string]string{}}
	}
	l, _ := ParseLock(data)
	return l
}

// CheckFS classifies the .ard/ tree in fsys (rooted at the repo) against the
// embedded starter.
func CheckFS(fsys fs.FS, version string, res *config.Resolved) Result {
	return Classify(fsys, readLock(fsys), roles.FS, version, EnabledFrom(res))
}

// CheckSnapshot classifies the snapshot directory a resolved config was read
// from (res.Repo). It reads nothing else.
func CheckSnapshot(res *config.Resolved, version string) Result {
	return CheckFS(os.DirFS(res.Repo), version, res)
}

// CheckRef classifies .ard/ as it is at ref in the repo at root, exporting it
// to a temporary directory. res supplies the enabled roles.
func CheckRef(ctx context.Context, root, ref, version string, res *config.Resolved) (Result, error) {
	g := gitx.New("")
	sha, err := g.RevParse(ctx, root, ref)
	if err != nil {
		return Result{}, fmt.Errorf("resolve %s: %w", ref, err)
	}
	tmp, err := os.MkdirTemp("", "ard-starter-drift-")
	if err != nil {
		return Result{}, err
	}
	defer func() { _ = os.RemoveAll(tmp) }()
	snap := filepath.Join(tmp, "x")
	paths := append(config.SourcePaths(), LockPath)
	if err := g.ExportPaths(ctx, root, sha, snap, paths...); err != nil {
		return Result{}, fmt.Errorf("export %s: %w", ref, err)
	}
	return CheckFS(os.DirFS(snap), version, res), nil
}
