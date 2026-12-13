package closeout

import (
	"errors"
	"os"
	"path/filepath"
	"testing"
)

const helloSum = "2cf24dba5fb0a30e26e83b2ac5b9e29e1b161e5c1fa7425e73043362938b9824"

func TestVerifyFetched(t *testing.T) {
	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, "a.txt"), []byte("hello"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.Mkdir(filepath.Join(dir, "d"), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink("a.txt", filepath.Join(dir, "link")); err != nil {
		t.Fatal(err)
	}
	cases := []struct {
		name string
		in   Fetched
		want string
		err  error
	}{
		{"computed", Fetched{Path: "a.txt"}, helloSum, nil},
		{"matching", Fetched{Path: "a.txt", SHA256: helloSum}, helloSum, nil},
		{"mismatch", Fetched{Path: "a.txt", SHA256: helloSum[:63] + "0"}, "", ErrFetchedMismatch},
		{"missing", Fetched{Path: "nope"}, "", ErrFetchedMissing},
		{"dir", Fetched{Path: "d"}, "", ErrFetchedMissing},
		{"symlink", Fetched{Path: "link"}, "", ErrFetchedMissing},
		{"escape", Fetched{Path: "../a.txt"}, "", ErrFetchedMissing},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			in := []Fetched{c.in}
			out, err := VerifyFetched(dir, in)
			if !errors.Is(err, c.err) {
				t.Fatalf("err = %v, want %v", err, c.err)
			}
			if in[0] != c.in {
				t.Fatal("input mutated")
			}
			if c.err == nil && out[0].SHA256 != c.want {
				t.Fatalf("sha = %s", out[0].SHA256)
			}
		})
	}
}
