package closeout

import (
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"io"
	"os"
)

var (
	// ErrFetchedMismatch means an entry's sha256 differs from the landed file.
	ErrFetchedMismatch = errors.New("closeout: fetched sha256 does not match the landed file")
	// ErrFetchedMissing means an entry's path is not a regular file in the worktree.
	ErrFetchedMissing = errors.New("closeout: fetched path is not a regular file in the worktree")
)

// maxFetchedBytes caps how much of one landed file is hashed.
const maxFetchedBytes = 512 << 20

// VerifyFetched computes the sha256 of each entry's landed file and fills in an
// empty value; a value that differs is an error. It returns a copy.
func VerifyFetched(worktree string, fs []Fetched) ([]Fetched, error) {
	out := append([]Fetched(nil), fs...)
	if len(out) == 0 {
		return out, nil
	}
	root, err := os.OpenRoot(worktree)
	if err != nil {
		return nil, fmt.Errorf("%w: %v", ErrFetchedMissing, err)
	}
	defer func() { _ = root.Close() }()
	for i := range out {
		n := i + 1
		sum, err := hashLanded(root, out[i].Path)
		if err != nil {
			return nil, fmt.Errorf("fetched %d: path %q: %w", n, clip(out[i].Path, 80), err)
		}
		switch {
		case out[i].SHA256 == "":
			out[i].SHA256 = sum
		case out[i].SHA256 != sum:
			return nil, fmt.Errorf("fetched %d: path %q: %w (agent %.12s, file %.12s)", n, clip(out[i].Path, 80), ErrFetchedMismatch, out[i].SHA256, sum)
		}
	}
	return out, nil
}

func hashLanded(root *os.Root, rel string) (string, error) {
	fi, err := root.Lstat(rel)
	if err != nil || !fi.Mode().IsRegular() {
		return "", ErrFetchedMissing
	}
	if fi.Size() > maxFetchedBytes {
		return "", fmt.Errorf("%w: over %d bytes", ErrFetchedMissing, maxFetchedBytes)
	}
	f, err := root.Open(rel)
	if err != nil {
		return "", ErrFetchedMissing
	}
	defer func() { _ = f.Close() }()
	h := sha256.New()
	if _, err := io.Copy(h, io.LimitReader(f, maxFetchedBytes)); err != nil {
		return "", ErrFetchedMissing
	}
	return hex.EncodeToString(h.Sum(nil)), nil
}
