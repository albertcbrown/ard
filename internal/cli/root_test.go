package cli

import (
	"strings"
	"testing"
)

func TestNewRoot(t *testing.T) {
	root := NewRoot(&App{Version: "1.2.3"})
	if root.Use != "ard" {
		t.Errorf("Use = %q", root.Use)
	}
	if !root.SilenceErrors || !root.SilenceUsage {
		t.Error("errors and usage should be silenced")
	}
	if !root.CompletionOptions.DisableDefaultCmd {
		t.Error("default completion command should be disabled")
	}
	if root.Version != "1.2.3" {
		t.Errorf("Version = %q", root.Version)
	}

	for _, name := range []string{"repo", "config", "dry-run", "log-level"} {
		if root.PersistentFlags().Lookup(name) == nil {
			t.Errorf("missing persistent flag --%s", name)
		}
	}
	if f := root.PersistentFlags().Lookup("log-level"); f != nil && f.DefValue != "info" {
		t.Errorf("log-level default = %q", f.DefValue)
	}

	got := map[string]bool{}
	for _, c := range root.Commands() {
		got[c.Name()] = true
	}
	for _, name := range []string{"serve", "config", "labels", "rebuild-state",
		"init", "setup", "version", "job-pre", "job-exec", "job-post"} {
		if !got[name] {
			t.Errorf("missing subcommand %q", name)
		}
	}
	if got["completion"] {
		t.Error("completion command should not be registered")
	}
}

func TestNewRootVersionTemplate(t *testing.T) {
	root := NewRoot(&App{Version: "1.2.3"})
	var out strings.Builder
	root.SetOut(&out)
	root.SetArgs([]string{"--version"})
	if err := root.Execute(); err != nil {
		t.Fatal(err)
	}
	if out.String() != "ard 1.2.3\n" {
		t.Errorf("output = %q", out.String())
	}
}

func TestNewRootBindsGlobals(t *testing.T) {
	app := &App{Version: "1.2.3"}
	root := NewRoot(app)
	var out strings.Builder
	root.SetOut(&out)
	root.SetErr(&out)
	root.SetArgs([]string{"--repo", "o/r", "--dry-run", "--log-level", "debug", "version"})
	if err := root.Execute(); err != nil {
		t.Fatal(err)
	}
	g := app.Globals
	if g.Repo != "o/r" || !g.DryRun || g.LogLevel != "debug" {
		t.Errorf("globals = %+v", g)
	}
	if app.env == nil {
		t.Error("PersistentPreRunE did not build env")
	}
}

func TestNewRootSetupErrors(t *testing.T) {
	for _, tc := range []struct {
		args []string
		want string
	}{
		{[]string{"--repo", "foo", "version"}, `--repo must be "owner/repo"`},
		{[]string{"--log-level", "chatty", "version"}, ""},
	} {
		root := NewRoot(&App{Version: "1.2.3"})
		var out strings.Builder
		root.SetOut(&out)
		root.SetErr(&out)
		root.SetArgs(tc.args)
		err := root.Execute()
		if err == nil {
			t.Errorf("%v: expected error", tc.args)
		} else if !strings.Contains(err.Error(), tc.want) {
			t.Errorf("%v: error = %v, want %q", tc.args, err, tc.want)
		}
	}
}
