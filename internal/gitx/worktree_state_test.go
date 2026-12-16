package gitx

import (
	"context"
	"os"
	"path/filepath"
	"reflect"
	"sort"
	"strings"
	"testing"

	"github.com/albertcbrown/ard/internal/gitx/gittest"
)

func writeFile(t *testing.T, dir, name, content string) {
	t.Helper()
	p := filepath.Join(dir, name)
	if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(p, []byte(content), 0o644); err != nil {
		t.Fatal(err)
	}
}

func commitStaged(t *testing.T, g *Git, dir string) {
	t.Helper()
	if _, err := g.Commit(context.Background(), CommitOp{Dir: dir, Message: "c", Author: author}); err != nil {
		t.Fatal(err)
	}
}

func exists(dir, name string) bool {
	_, err := os.Lstat(filepath.Join(dir, name))
	return err == nil
}

func TestDirtyPaths(t *testing.T) {
	ctx := context.Background()
	g := New("")
	_, clone := gittest.NewRemote(t)
	stage(t, clone, "tracked.txt", "one")
	stage(t, clone, "old.txt", "old")
	commitStaged(t, g, clone)

	got, err := g.DirtyPaths(ctx, clone, ".")
	if err != nil || got != nil {
		t.Fatalf("clean tree = %v, %v; want nil, nil", got, err)
	}

	writeFile(t, clone, "tracked.txt", "two")
	stage(t, clone, "new.txt", "n")
	writeFile(t, clone, "sub/deep.txt", "d")
	writeFile(t, clone, "other/x.txt", "x")
	gittest.Run(t, clone, "mv", "old.txt", "renamed.txt")

	got, err = g.DirtyPaths(ctx, clone, ".")
	if err != nil {
		t.Fatal(err)
	}
	sort.Strings(got)
	want := []string{"new.txt", "other/x.txt", "renamed.txt", "sub/deep.txt", "tracked.txt"}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("paths = %v, want %v", got, want)
	}

	got, err = g.DirtyPaths(ctx, clone, "sub")
	if err != nil {
		t.Fatal(err)
	}
	if want := []string{"sub/deep.txt"}; !reflect.DeepEqual(got, want) {
		t.Fatalf("pathspec paths = %v, want %v", got, want)
	}

	if _, err := g.DirtyPaths(ctx, t.TempDir(), "."); err == nil || !strings.Contains(err.Error(), "gitx: status") {
		t.Fatalf("non-repo err = %v", err)
	}
}

func TestCleanAll(t *testing.T) {
	ctx := context.Background()
	g := New("")
	_, clone := gittest.NewRemote(t)
	stage(t, clone, ".gitignore", "*.log\n")
	stage(t, clone, "keep.txt", "k")
	commitStaged(t, g, clone)

	writeFile(t, clone, "junk.txt", "j")
	writeFile(t, clone, "ignored.log", "i")
	nested := filepath.Join(clone, "nested")
	if err := os.MkdirAll(nested, 0o755); err != nil {
		t.Fatal(err)
	}
	gittest.Run(t, nested, "init", "-q")
	writeFile(t, nested, "f.txt", "f")

	if err := g.CleanAll(ctx, clone); err != nil {
		t.Fatal(err)
	}
	for _, n := range []string{"junk.txt", "ignored.log", "nested"} {
		if exists(clone, n) {
			t.Errorf("%s survived CleanAll", n)
		}
	}
	for _, n := range []string{"keep.txt", ".gitignore"} {
		if !exists(clone, n) {
			t.Errorf("tracked %s was removed", n)
		}
	}

	if err := g.CleanAll(ctx, t.TempDir()); err == nil {
		t.Fatal("non-repo dir: want error")
	}
}

func TestAddForce(t *testing.T) {
	ctx := context.Background()
	g := New("")
	_, clone := gittest.NewRemote(t)
	stage(t, clone, ".gitignore", "*.log\n")
	commitStaged(t, g, clone)

	writeFile(t, clone, "x.log", "x")
	writeFile(t, clone, "a*b", "star")
	writeFile(t, clone, "axb", "ax")

	if err := g.AddForce(ctx, clone, "x.log", "a*b"); err != nil {
		t.Fatal(err)
	}
	staged := strings.Fields(gittest.Run(t, clone, "diff", "--cached", "--name-only"))
	sort.Strings(staged)
	if want := []string{"a*b", "x.log"}; !reflect.DeepEqual(staged, want) {
		t.Fatalf("staged = %v, want %v", staged, want)
	}

	if err := g.AddForce(ctx, t.TempDir(), "x"); err == nil {
		t.Fatal("non-repo dir: want error")
	}
}
