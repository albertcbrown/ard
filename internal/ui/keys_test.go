package ui

import (
	"os"
	"path/filepath"
	"runtime"
	"testing"
	"time"
)

func TestPRURL(t *testing.T) {
	for _, c := range []struct {
		repo string
		n    int
		want string
	}{
		{"a/b", 5, "https://github.com/a/b/pull/5"},
		{"o/r", 120, "https://github.com/o/r/pull/120"},
	} {
		if got := PRURL(c.repo, c.n); got != c.want {
			t.Errorf("PRURL(%q, %d) = %q, want %q", c.repo, c.n, got, c.want)
		}
	}
}

func TestIssueURL(t *testing.T) {
	if got, want := IssueURL("a/b", 7), "https://github.com/a/b/issues/7"; got != want {
		t.Errorf("IssueURL = %q, want %q", got, want)
	}
}

func TestModelView(t *testing.T) {
	m := model(160, 50, fixed())
	v := m.View()
	if !v.AltScreen {
		t.Error("View must use the alternate screen")
	}
	if v.Content == "" {
		t.Fatal("View content is empty")
	}
	if want := Render(m); v.Content != want {
		t.Error("View content differs from Render(m)")
	}
}

func TestOpenBrowser(t *testing.T) {
	name := "xdg-open"
	if runtime.GOOS == "darwin" {
		name = "open"
	}
	dir := t.TempDir()
	out := filepath.Join(dir, "arg")
	script := "#!/bin/sh\nprintf '%s' \"$1\" > '" + out + ".tmp' && mv '" + out + ".tmp' '" + out + "'\n"
	if err := os.WriteFile(filepath.Join(dir, name), []byte(script), 0o755); err != nil {
		t.Fatal(err)
	}
	t.Setenv("PATH", dir+":/bin:/usr/bin")
	const url = "https://example.com/x"
	if err := OpenBrowser(url); err != nil {
		t.Fatalf("OpenBrowser: %v", err)
	}
	deadline := time.Now().Add(30 * time.Second)
	for {
		b, err := os.ReadFile(out)
		if err == nil {
			if string(b) != url {
				t.Fatalf("opener got %q, want %q", b, url)
			}
			break
		}
		if time.Now().After(deadline) {
			t.Fatal("stub opener never received the URL")
		}
		time.Sleep(10 * time.Millisecond)
	}
}

func TestOpenBrowserMissingOpener(t *testing.T) {
	t.Setenv("PATH", t.TempDir())
	if err := OpenBrowser("https://example.com/x"); err == nil {
		t.Error("want an error when no opener is on PATH")
	}
}
