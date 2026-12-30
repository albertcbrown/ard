package servecmd

import (
	"context"
	"errors"
	"fmt"
	"io"
	"log/slog"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/albertcbrown/ard/internal/cli"
	"github.com/albertcbrown/ard/internal/effects"
	"github.com/albertcbrown/ard/internal/github"
	"github.com/albertcbrown/ard/internal/github/fake"
	"github.com/albertcbrown/ard/internal/keymap"
	"github.com/albertcbrown/ard/internal/snapshot"
	"github.com/albertcbrown/ard/internal/ui"
)

// forceUI makes serve think it has a terminal and swaps the UI runner for fn.
func forceUI(t *testing.T, fn func(ctx context.Context, take func(context.Context) snapshot.Snapshot)) {
	t.Helper()
	oldW, oldR := uiWantedFn, runUI
	uiWantedFn = func(string, io.Reader, io.Writer, func(string) string) (bool, error) { return true, nil }
	runUI = func(ctx context.Context, _ func(context.Context) error, take func(context.Context) snapshot.Snapshot, _ ui.Controls, _ func(int) (string, error), _ func(int, string, bool) (string, error), _ func(string, string) (string, error), _ ui.JobSource, _ *keymap.KeyMap, _ operatorOpts, _, _, _ string, _ io.Reader, _ io.Writer) error {
		fn(ctx, take)
		return nil
	}
	t.Cleanup(func() { uiWantedFn, runUI = oldW, oldR })
}

func TestServeUIForced_NoTerminalWrites(t *testing.T) {
	t.Setenv("HOME", t.TempDir())
	f := fake.New(fake.WithIdentity(github.Identity{Login: "ard[bot]", Kind: github.AuthApp}))
	var fx, nilFx effects.Effects
	b := func(ctx context.Context, e *cli.Env, r github.Repo, s string) (deps, error) {
		d, err := fakeBuilder(f, true)(ctx, e, r, s)
		fx = d.Effects
		nd, _ := effects.NewDryRun(effects.DryRunOptions{}) // nil logger: slog.Default
		nilFx = nd
		return d, err
	}
	var events []snapshot.Event
	var stderrDuring *os.File
	forceUI(t, func(ctx context.Context, take func(context.Context) snapshot.Snapshot) {
		if _, err := fx.CreateIssue(ctx, github.NewIssue{Title: "tee"}); err != nil {
			t.Error(err)
		}
		if _, err := nilFx.CreateIssue(ctx, github.NewIssue{Title: "nil"}); err != nil {
			t.Error(err)
		}
		fmt.Fprintln(os.Stderr, "stray-stderr-line")
		events = take(ctx).Events
		stderrDuring = os.Stderr
	})
	realStderr, oldDefault := os.Stderr, slog.Default()
	out, errb := &syncBuf{}, &syncBuf{}
	e := env(t, "o/r", repoDir(t), true)
	e.Log = slog.New(slog.NewTextHandler(errb, nil))
	e.Stdout, e.Stderr = out, errb
	if err := serve(context.Background(), e, b); err != nil {
		t.Fatal(err)
	}
	if stderrDuring == realStderr {
		t.Error("os.Stderr was not redirected during the UI")
	}
	if os.Stderr != realStderr || slog.Default() != oldDefault {
		t.Error("os.Stderr or slog default not restored")
	}
	if out.String() != "" {
		t.Errorf("stdout: %q", out.String())
	}
	if got := errb.String(); !strings.HasPrefix(got, "logs: ") || strings.Count(got, "\n") != 1 {
		t.Errorf("stderr should hold only the logs: line, got %q", got)
	}
	logb, err := os.ReadFile(filepath.Join(os.Getenv("HOME"), ".ard", "logs", "o", "r", "serve.log"))
	if err != nil {
		t.Fatal(err)
	}
	if n := strings.Count(string(logb), "msg=effect"); n < 2 {
		t.Errorf("serve.log has %d effect lines, want 2 (tee'd and nil-logger):\n%s", n, logb)
	}
	if !strings.Contains(string(logb), "stray-stderr-line") {
		t.Error("serve.log missed the os.Stderr write")
	}
	n := 0
	for _, ev := range events {
		if ev.Msg == "effect" {
			n++
		}
	}
	if n == 0 {
		t.Errorf("Snapshot.Events has no effect: %v", events)
	}
}

func TestServeUIStartupError(t *testing.T) {
	t.Setenv("HOME", t.TempDir())
	forceUI(t, func(context.Context, func(context.Context) snapshot.Snapshot) {})
	realStderr := os.Stderr
	b := func(context.Context, *cli.Env, github.Repo, string) (deps, error) { return deps{}, errors.New("boom") }
	e := env(t, "o/r", repoDir(t), true)
	err := serve(context.Background(), e, b)
	if err == nil || !strings.Contains(err.Error(), "boom") {
		t.Fatalf("err = %v", err)
	}
	if os.Stderr != realStderr {
		t.Error("os.Stderr not restored after a startup error")
	}
}

func TestServeNoUI_EffectsOnStderr(t *testing.T) {
	t.Setenv("HOME", t.TempDir())
	f := fake.New(fake.WithIdentity(github.Identity{Login: "ard[bot]", Kind: github.AuthApp}))
	errb := &syncBuf{}
	e := env(t, "o/r", repoDir(t), true)
	e.Log = slog.New(slog.NewTextHandler(errb, nil))
	e.Stderr = errb
	var fx effects.Effects
	b := func(ctx context.Context, e *cli.Env, r github.Repo, s string) (deps, error) {
		d, err := fakeBuilder(f, true)(ctx, e, r, s)
		fx = d.Effects
		return d, err
	}
	err := runUntil(t, e, b, func() bool { return errb.has("controller.start") })
	if err != nil {
		t.Fatal(err)
	}
	if _, err := fx.CreateIssue(context.Background(), github.NewIssue{Title: "x"}); err != nil {
		t.Fatal(err)
	}
	if !errb.has("msg=effect") {
		t.Errorf("--no-ui effect line missing from stderr: %s", errb.String())
	}
}

func TestRedirectStderr(t *testing.T) {
	old := os.Stderr
	var buf syncBuf
	restore, err := redirectStderr(&buf)
	if err != nil {
		t.Fatal(err)
	}
	fmt.Fprint(os.Stderr, "hello")
	restore()
	restore() // second call is safe
	if os.Stderr != old {
		t.Error("os.Stderr not restored")
	}
	if buf.String() != "hello" {
		t.Errorf("captured %q", buf.String())
	}
}
