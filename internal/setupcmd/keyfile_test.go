package setupcmd

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestDefaultKeyPath(t *testing.T) {
	dir := t.TempDir()
	t.Setenv("HOME", dir)
	got, err := DefaultKeyPath("slug")
	if err != nil {
		t.Fatal(err)
	}
	if want := filepath.Join(dir, ".ard", "keys", "slug.pem"); got != want {
		t.Errorf("path = %q, want %q", got, want)
	}

	t.Setenv("HOME", "")
	if h, err := os.UserHomeDir(); err == nil && h != "" {
		t.Skip("UserHomeDir succeeds with an empty HOME here")
	}
	if _, err := DefaultKeyPath("slug"); err == nil || !strings.Contains(err.Error(), "--key-file") {
		t.Errorf("err = %v", err)
	}
}
