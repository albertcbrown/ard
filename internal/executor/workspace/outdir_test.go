package workspace

import (
	"os"
	"testing"
)

func TestMakeOutDir(t *testing.T) {
	home := t.TempDir()
	p, err := MakeOutDir(home)
	if err != nil {
		t.Fatal(err)
	}
	fi, err := os.Stat(p)
	if err != nil || !fi.IsDir() || fi.Mode().Perm() != 0o700 {
		t.Fatalf("out dir: %v %v", fi, err)
	}
	if _, err := MakeOutDir(home); err == nil {
		t.Fatal("second MakeOutDir should fail")
	}
}
