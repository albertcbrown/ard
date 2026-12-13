package initcmd

import (
	"io/fs"
	"strings"

	"github.com/albertcbrown/ard/internal/committer"
	"github.com/albertcbrown/ard/internal/config"
)

// GitignorePath is the repo-root .gitignore, the one file outside .ard/ that
// ard init may propose.
const GitignorePath = ".gitignore"

// gitignoreFile returns the .gitignore ard init proposes: existing's copy (or
// an empty file) with config.LocalConfigPath appended, so the personal key
// map is never committed. It returns false when a line already names it.
// It is not a starter file: the lock never records it.
func gitignoreFile(existing fs.FS) (committer.InitFile, bool) {
	data, _ := fs.ReadFile(existing, GitignorePath)
	have := string(data)
	for _, line := range strings.Split(have, "\n") {
		if strings.TrimSpace(line) == config.LocalConfigPath {
			return committer.InitFile{}, false
		}
	}
	if have != "" && !strings.HasSuffix(have, "\n") {
		have += "\n"
	}
	have += "# Personal ard key map, never checked in\n" + config.LocalConfigPath + "\n"
	return committer.InitFile{Path: GitignorePath, Data: []byte(have)}, true
}
