package servecmd

import (
	"bytes"
	"context"
	"log/slog"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/albertcbrown/ard/internal/closeout"
	"github.com/albertcbrown/ard/internal/config"
	"github.com/albertcbrown/ard/internal/github"
	"github.com/albertcbrown/ard/internal/mirror"
	"github.com/albertcbrown/ard/internal/snapshot"
	"github.com/albertcbrown/ard/internal/state"
)

func TestOperatorFeedReason(t *testing.T) {
	for _, tc := range []struct {
		cc   bool
		mode string
		want string
	}{
		{false, "local", "no command center"},
		{false, "k8s", "no command center"},
		{true, "k8s", "needs executor local"},
		{true, "local", ""},
	} {
		if got := operatorFeedReason(tc.cc, tc.mode); got != tc.want {
			t.Errorf("%v %s: %q, want %q", tc.cc, tc.mode, got, tc.want)
		}
	}
}

func TestStartOperatorFeed(t *testing.T) {
	ctx := context.Background()
	st, err := state.Open(ctx, t.TempDir(), state.Options{})
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = st.Close() })
	var logs bytes.Buffer
	w := &wiring{Log: slog.New(slog.NewTextHandler(&logs, nil)), Store: st, StateDir: t.TempDir(), Home: t.TempDir(), mirror: mirror.New(nil)}
	w.cfg.Store(&config.Resolved{Operator: config.Operator{Wake: []string{"failure"}}})
	file := filepath.Join(operatorDataDir(w.StateDir), "events.jsonl")

	// Not started without the command center or with a non-local executor.
	w.startOperatorFeed(ctx, false, "local", snapshot.NewRing(5), nil)()
	w.startOperatorFeed(ctx, true, "k8s", snapshot.NewRing(5), nil)()
	for _, reason := range []string{`reason="no command center"`, `reason="needs executor local"`} {
		if !strings.Contains(logs.String(), "operator.not_started") || !strings.Contains(logs.String(), reason) {
			t.Errorf("missing %s in logs:\n%s", reason, logs.String())
		}
	}
	if _, err := os.Stat(file); err == nil {
		t.Fatal("feed wrote a file without starting")
	}

	// Started: a stored event added after start reaches the file.
	sink := newOperatorFeed()
	stop := w.startOperatorFeed(ctx, true, "local", snapshot.NewRing(5), sink)
	wait := func(cond func() bool) {
		t.Helper()
		for i := 0; i < 100; i++ {
			if cond() {
				return
			}
			time.Sleep(50 * time.Millisecond)
		}
		t.Fatal("timed out")
	}
	wait(func() bool { _, err := os.Stat(file); return err == nil })
	if err := st.AppendEvent(ctx, state.Event{Kind: state.EventFailure, Issue: 4}); err != nil {
		t.Fatal(err)
	}
	wait(func() bool { b, _ := os.ReadFile(file); return strings.Contains(string(b), `"kind":"failure"`) })
	select {
	case r := <-sink.Feed():
		if r.Issue != 4 || r.Text != "failed" {
			t.Fatalf("sink record = %+v", r)
		}
	case <-time.After(time.Second):
		t.Fatal("no record for the pane")
	}
	stop()
	if strings.Contains(logs.String(), "operator.feed_error") {
		t.Fatalf("feed error logged:\n%s", logs.String())
	}
}

func TestOperatorCleaner(t *testing.T) {
	tok := "tk" + strings.Repeat("Qz7", 8)
	clean, err := newOperatorCleaner(&github.TokenAuth{Value: tok}, closeout.HostPaths{Home: "/home/someone"})
	if err != nil {
		t.Fatal(err)
	}
	got, rules, err := clean(context.Background(), "failed: "+tok+" at /home/someone/x mail a@example.org")
	if err != nil || len(rules) != 0 {
		t.Fatalf("clean: %q %v %v", got, rules, err)
	}
	for _, bad := range []string{tok, "/home/someone", "a@example.org"} {
		if strings.Contains(got, bad) {
			t.Errorf("%q survived in %q", bad, got)
		}
	}
}
