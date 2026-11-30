package workspace

import (
	"fmt"
	"os"
	"path/filepath"
)

// outDirName is the job's output dir inside its home (Job.Output).
const outDirName = "out"

// MakeOutDir creates the empty output dir inside home, 0700 past the umask.
func MakeOutDir(home string) (string, error) {
	p := filepath.Join(home, outDirName)
	if err := os.Mkdir(p, 0o700); err != nil {
		return "", fmt.Errorf("create output dir: %w", err)
	}
	if err := os.Chmod(p, 0o700); err != nil {
		return "", fmt.Errorf("create output dir: %w", err)
	}
	return p, nil
}
