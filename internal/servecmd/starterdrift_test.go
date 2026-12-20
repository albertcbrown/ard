package servecmd

import (
	"bytes"
	"context"
	"log/slog"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/albertcbrown/ard/internal/config"
)

// driftSnapshot writes a one-file .ard/ tree whose scan differs from the starter.
func driftSnapshot(t *testing.T) string {
	t.Helper()
	dir := t.TempDir()
	p := filepath.Join(dir, ".ard/scanners/cve/scan")
	if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(p, []byte("#!/bin/sh\n"), 0o755); err != nil {
		t.Fatal(err)
	}
	return dir
}

func TestDriftWatchLogsOnSHAChange(t *testing.T) {
	dir := driftSnapshot(t)
	var buf bytes.Buffer
	w := &driftWatch{log: slog.New(slog.NewTextHandler(&buf, &slog.HandlerOptions{Level: slog.LevelInfo})), version: "dev"}
	res := func(sha string) *config.Resolved {
		return &config.Resolved{SHA: sha, Repo: dir, Roles: []config.Role{{Kind: config.KindScanner, Name: "cve"}}}
	}
	w.Observe(res("a"))
	if n := strings.Count(buf.String(), "starter.drift"); n != 1 {
		t.Fatalf("after first: %d events\n%s", n, buf.String())
	}
	out := buf.String()
	if !strings.Contains(out, "edited_and_starter_changed=1") || !strings.Contains(out, "warnings=1") {
		t.Errorf("counts missing: %s", out)
	}
	if strings.Contains(out, "starter.drift_file") {
		t.Errorf("file list logged at info: %s", out)
	}
	w.Observe(res("a"))
	if n := strings.Count(buf.String(), "starter.drift"); n != 1 {
		t.Fatalf("repeat logged: %d", n)
	}
	w.Observe(res("b"))
	if n := strings.Count(buf.String(), "starter.drift"); n != 2 {
		t.Fatalf("after change: %d", n)
	}
	if w.Latest().Drifted() == 0 {
		t.Error("Latest is empty")
	}
	w.Observe(&config.Resolved{Repo: dir}) // working tree: skipped
	if n := strings.Count(buf.String(), "starter.drift"); n != 2 {
		t.Fatalf("empty SHA logged: %d", n)
	}
}

func TestDriftWatchFileListAtDebug(t *testing.T) {
	var buf bytes.Buffer
	w := &driftWatch{log: slog.New(slog.NewTextHandler(&buf, &slog.HandlerOptions{Level: slog.LevelDebug})), version: "dev"}
	w.Observe(&config.Resolved{SHA: "a", Repo: driftSnapshot(t)})
	if !strings.Contains(buf.String(), "starter.drift_file") || !strings.Contains(buf.String(), ".ard/scanners/cve/scan") {
		t.Fatalf("no file list at debug: %s", buf.String())
	}
}

type fixedSrc struct{ res *config.Resolved }

func (f fixedSrc) Load(context.Context) (*config.Resolved, error) { return f.res, nil }

func TestCfgLoaderObservesDrift(t *testing.T) {
	w := &driftWatch{version: "dev"}
	c := &cfgLoader{src: fixedSrc{&config.Resolved{SHA: "a", Repo: driftSnapshot(t)}}, log: slog.New(slog.NewTextHandler(&bytes.Buffer{}, nil)), drift: w}
	if _, err := c.Load(context.Background()); err != nil {
		t.Fatal(err)
	}
	if w.Latest().Drifted() == 0 || w.lastSHA != "a" {
		t.Fatalf("Load did not observe: %+v", w.Latest())
	}
}
