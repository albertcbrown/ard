package setupcmd

import (
	"bytes"
	"context"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/albertcbrown/ard/internal/cli"
	"github.com/albertcbrown/ard/internal/github"
	"github.com/albertcbrown/ard/internal/github/fake"
	"github.com/albertcbrown/ard/internal/gitx/gittest"
)

func TestCommandBadConfigBeforeNetwork(t *testing.T) {
	root := t.TempDir()
	if err := os.MkdirAll(filepath.Join(root, ".ard"), 0o755); err != nil {
		t.Fatal(err)
	}
	cfg := filepath.Join(root, ".ard", "config.yaml")
	if err := os.WriteFile(cfg, []byte("executor: remote\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	e := &cli.Env{Globals: cli.Globals{ConfigPath: cfg, Repo: "o/r"}, Log: quiet, Stdout: &bytes.Buffer{}, Stderr: &bytes.Buffer{}}
	if err := Command(context.Background(), e, cli.SetupOpts{Check: true}); err == nil || !strings.HasPrefix(err.Error(), "setup:") {
		t.Errorf("err = %v", err)
	}
}

func TestCheckExitsTwoOnDrift(t *testing.T) {
	f := fake.New()
	var out bytes.Buffer
	e := &cli.Env{Log: quiet, Stdout: &out, Stderr: &bytes.Buffer{}}
	err := execute(context.Background(), e, deps(f), cli.SetupOpts{Check: true})
	var ee *cli.ExitError
	if !errors.As(err, &ee) || ee.Code != 2 {
		t.Fatalf("err = %v, want ExitError code 2", err)
	}
	if got, _ := f.ListLabels(context.Background()); len(got) != 0 {
		t.Errorf("check wrote labels: %v", got)
	}
	// Applying fixes the drift; a second check is clean.
	if err := execute(context.Background(), e, deps(f), cli.SetupOpts{}); err != nil {
		t.Fatalf("apply: %v", err)
	}
	if err := execute(context.Background(), e, deps(f), cli.SetupOpts{Check: true}); err != nil {
		t.Errorf("check after apply: %v", err)
	}
}

func TestExecuteManualStepsError(t *testing.T) {
	d := deps(fake.New())
	d.Permissions = func(context.Context) Row { return Row{Status: StatusManual, Detail: "fix it"} }
	e := &cli.Env{Log: quiet, Stdout: &bytes.Buffer{}, Stderr: &bytes.Buffer{}}
	err := execute(context.Background(), e, d, cli.SetupOpts{})
	if err == nil || !strings.Contains(err.Error(), "manual steps needed") {
		t.Errorf("err = %v", err)
	}
}

func TestLocalVsMain(t *testing.T) {
	ctx := context.Background()
	_, clone := gittest.NewRemote(t)
	t.Run("same", func(t *testing.T) {
		if w, err := LocalVsMain(ctx, clone); err != nil || w != "" {
			t.Errorf("w=%q err=%v", w, err)
		}
	})
	t.Run("differing", func(t *testing.T) {
		if err := os.MkdirAll(filepath.Join(clone, ".ard"), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(filepath.Join(clone, ".ard", "config.yaml"), []byte("x: 1\n"), 0o644); err != nil {
			t.Fatal(err)
		}
		if w, err := LocalVsMain(ctx, clone); err != nil || !strings.Contains(w, "differs from origin/main") {
			t.Errorf("w=%q err=%v", w, err)
		}
	})
	t.Run("no origin/main", func(t *testing.T) {
		dir := t.TempDir()
		gittest.Run(t, dir, "init", "--initial-branch=main")
		if w, err := LocalVsMain(ctx, dir); err != nil || !strings.Contains(w, "origin/main not found") {
			t.Errorf("w=%q err=%v", w, err)
		}
	})
}

func TestCheckPermissions(t *testing.T) {
	f := fake.New()
	repo := github.Repo{Owner: "o", Name: "r"}
	if r := CheckPermissions(context.Background(), f, repo); r.Status != StatusOK {
		t.Errorf("row = %+v", r)
	}
	f.FailNext("ListLabels", errors.New("denied"))
	r := CheckPermissions(context.Background(), f, repo)
	if r.Status != StatusManual || !strings.Contains(r.Detail, "o/r") {
		t.Errorf("row = %+v", r)
	}
}

type otherAuth struct{ github.Auth }

func fakeGh(t *testing.T, script string) {
	t.Helper()
	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, "gh"), []byte("#!/bin/sh\n"+script), 0o755); err != nil {
		t.Fatal(err)
	}
	t.Setenv("PATH", dir)
}

func TestOperatorToken(t *testing.T) {
	t.Run("pat", func(t *testing.T) {
		t.Setenv("PATH", "")
		e := &cli.Env{Stderr: &bytes.Buffer{}}
		got, err := operatorToken(&github.TokenAuth{Value: "pat"}, e)(context.Background())
		if err != nil || got != "pat" {
			t.Errorf("got %q, %v", got, err)
		}
	})
	t.Run("no gh", func(t *testing.T) {
		t.Setenv("PATH", t.TempDir())
		e := &cli.Env{Stderr: &bytes.Buffer{}}
		if _, err := operatorToken(otherAuth{}, e)(context.Background()); !errors.Is(err, github.ErrNoGh) {
			t.Errorf("err = %v", err)
		}
	})
	t.Run("gh token", func(t *testing.T) {
		fakeGh(t, "case \"$2\" in status) exit 0;; token) echo tok;; esac\n")
		var stderr bytes.Buffer
		got, err := operatorToken(otherAuth{}, &cli.Env{Stderr: &stderr})(context.Background())
		if err != nil || got != "tok" {
			t.Errorf("got %q, %v", got, err)
		}
		if stderr.Len() == 0 || strings.Contains(stderr.String(), "tok\n") {
			t.Errorf("stderr = %q", stderr.String())
		}
	})
	t.Run("not logged in", func(t *testing.T) {
		fakeGh(t, "exit 1\n")
		_, err := operatorToken(otherAuth{}, &cli.Env{Stderr: &bytes.Buffer{}})(context.Background())
		if !errors.Is(err, github.ErrGhNotLoggedIn) {
			t.Errorf("err = %v", err)
		}
	})
	t.Run("empty token", func(t *testing.T) {
		fakeGh(t, "exit 0\n")
		if _, err := operatorToken(otherAuth{}, &cli.Env{Stderr: &bytes.Buffer{}})(context.Background()); err == nil {
			t.Error("want error")
		}
	})
}

func TestAsk(t *testing.T) {
	for _, c := range []struct {
		in   string
		want bool
	}{
		{"y", true}, {"YES\n", true}, {" yes \n", true},
		{"n", false}, {"\n", false}, {"maybe\n", false},
	} {
		var out bytes.Buffer
		got, err := ask(strings.NewReader(c.in), &out, "Go?")
		if err != nil || got != c.want {
			t.Errorf("ask(%q) = %v, %v", c.in, got, err)
		}
		if !strings.HasSuffix(out.String(), "[y/N] ") {
			t.Errorf("prompt = %q", out.String())
		}
	}
	if got, err := ask(strings.NewReader(""), &bytes.Buffer{}, "Go?"); got || err == nil {
		t.Errorf("empty = %v, %v", got, err)
	}
}

func TestConfirm(t *testing.T) {
	t.Run("pipe", func(t *testing.T) {
		r, w, err := os.Pipe()
		if err != nil {
			t.Fatal(err)
		}
		defer func() { _ = r.Close() }()
		defer func() { _ = w.Close() }()
		var out bytes.Buffer
		got, err := confirm(r, &out)("Go?")
		if got || err != nil || out.Len() != 0 {
			t.Errorf("got %v, %v, %q", got, err, out.String())
		}
	})
	t.Run("closed", func(t *testing.T) {
		f, err := os.Open(os.Args[0])
		if err != nil {
			t.Fatal(err)
		}
		_ = f.Close()
		if got, err := confirm(f, &bytes.Buffer{})("Go?"); got || err != nil {
			t.Errorf("got %v, %v", got, err)
		}
	})
	t.Run("char device", func(t *testing.T) {
		f, err := os.Open(os.DevNull)
		if err != nil {
			t.Skip("no /dev/null")
		}
		defer func() { _ = f.Close() }()
		var out bytes.Buffer
		got, err := confirm(f, &out)("Go?")
		if got || err == nil || !strings.Contains(out.String(), "Go? [y/N] ") {
			t.Errorf("got %v, %v, %q", got, err, out.String())
		}
	})
}

func TestStarterRowFromRef(t *testing.T) {
	ctx := context.Background()
	t.Run("origin/main missing is an info row", func(t *testing.T) {
		dir := t.TempDir()
		gittest.Run(t, dir, "init", "--initial-branch=main")
		gittest.Run(t, dir, "commit", "--allow-empty", "-m", "x")
		row := starterRow(ctx, dir, "dev", nil)
		if row.Status != StatusInfo || !strings.HasPrefix(row.Detail, "could not check:") {
			t.Fatalf("got %+v", row)
		}
	})
	t.Run("drift is info", func(t *testing.T) {
		_, clone := gittest.NewRemote(t)
		p := filepath.Join(clone, ".ard", "scanners", "cve", "scan")
		if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(p, []byte("custom\n"), 0o755); err != nil {
			t.Fatal(err)
		}
		gittest.Run(t, clone, "add", "-A")
		gittest.Run(t, clone, "commit", "-m", "x")
		gittest.Run(t, clone, "push", "origin", "main")
		row := starterRow(ctx, clone, "dev", nil)
		if row.Status != StatusInfo || !strings.Contains(row.Detail, "drift:") {
			t.Fatalf("got %+v", row)
		}
	})
}
