package starterdrift

import (
	"bytes"
	"fmt"
	"io/fs"
	"path"
	"regexp"
	"slices"
	"sort"
	"strconv"
	"strings"

	"github.com/albertcbrown/ard/internal/config"
	"github.com/albertcbrown/ard/internal/roles"
)

// State says how one file under .ard/ relates to the built-in starter.
type State string

// The five states.
const (
	StateCurrent                 State = "current"
	StateStarterUpdated          State = "starter_updated"
	StateEditedAndStarterChanged State = "edited_and_starter_changed"
	StateMissing                 State = "missing"
	StateDropped                 State = "dropped"
)

// Severity ranks a drifted file.
type Severity string

// The two severities.
const (
	Warning Severity = "warning"
	Notice  Severity = "notice"
)

// FileDrift is one file's state. Severity is empty for a current file.
type FileDrift struct {
	Path     string
	State    State
	Severity Severity
}

// Result is the outcome of one check.
type Result struct {
	Files []FileDrift
	// BinaryOlder: the binary is older than the lock's version, so no
	// per-file drift is reported.
	BinaryOlder bool
	LockVersion string
}

// Counts returns the number of files per state, current files included.
func (r Result) Counts() map[State]int {
	m := map[State]int{}
	for _, f := range r.Files {
		m[f.State]++
	}
	return m
}

// Drifted counts the files that are not current.
func (r Result) Drifted() int {
	n := 0
	for _, f := range r.Files {
		if f.State != StateCurrent {
			n++
		}
	}
	return n
}

// Warnings counts the files with severity warning.
func (r Result) Warnings() int {
	n := 0
	for _, f := range r.Files {
		if f.Severity == Warning {
			n++
		}
	}
	return n
}

// Summary is the one-line report shared by ard setup and ard config check.
func (r Result) Summary() string {
	if r.BinaryOlder {
		return fmt.Sprintf("binary older than %s (%s); no drift check", LockPath, r.LockVersion)
	}
	n := r.Drifted()
	if n == 0 {
		return "ok"
	}
	return fmt.Sprintf("drift: %d files (%d warnings); run ard init --pr", n, r.Warnings())
}

// contextPaths are the optional context docs: ard init creates them only
// when absent and never updates them, so they never drift.
var contextPaths = []string{".ard/PRODUCT.md", ".ard/VISION.md", ".ard/TECH_STACK.md"}

// File is one starter file, path under the repo root.
type File struct {
	Path string
	Data []byte
	Exec bool
}

// StarterFiles lists the files of a starter tree (paths relative to .ard/)
// as files under .ard/, sorted by path.
func StarterFiles(starter fs.FS) ([]File, error) {
	var files []File
	err := fs.WalkDir(starter, ".", func(p string, d fs.DirEntry, err error) error {
		if err != nil || d.IsDir() {
			return err
		}
		data, err := fs.ReadFile(starter, p)
		if err != nil {
			return err
		}
		files = append(files, File{Path: ".ard/" + p, Data: data, Exec: slices.Contains(roles.ExecutableNames, path.Base(p))})
		return nil
	})
	if err != nil {
		return nil, fmt.Errorf("read starter files: %w", err)
	}
	slices.SortFunc(files, func(a, b File) int { return strings.Compare(a.Path, b.Path) })
	return files, nil
}

// Classify compares the repo's files (existing, rooted at the repo, paths
// like .ard/scanners/cve/scan) with the starter and the lock. The rules are
// ard init's, in the same order. enabled says whether the role "<dir>/<name>"
// (for example "scanners/cve") is loaded by the config; nil means all are.
// It reads only the file systems it is given.
func Classify(existing fs.FS, lock Lock, starter fs.FS, version string, enabled func(role string) bool) Result {
	if versionOlder(version, lock.Version) {
		return Result{BinaryOlder: true, LockVersion: lock.Version}
	}
	res := Result{LockVersion: lock.Version}
	files, err := StarterFiles(starter)
	if err != nil {
		return res
	}
	inStarter := map[string]bool{}
	add := func(p string, st State) {
		f := FileDrift{Path: p, State: st}
		switch st {
		case StateStarterUpdated, StateEditedAndStarterChanged:
			f.Severity = Notice
			if executable(p) && (enabled == nil || enabled(roleOf(p))) {
				f.Severity = Warning
			}
		case StateMissing, StateDropped:
			f.Severity = Notice
		}
		res.Files = append(res.Files, f)
	}
	for _, f := range files {
		inStarter[f.Path] = true
		if slices.Contains(contextPaths, f.Path) {
			continue
		}
		fi, err := fs.Stat(existing, f.Path)
		if err != nil || fi.IsDir() {
			add(f.Path, StateMissing)
			continue
		}
		have, err := fs.ReadFile(existing, f.Path)
		if err != nil {
			add(f.Path, StateMissing)
			continue
		}
		haveExec := fi.Mode()&0o111 != 0
		switch want, ok := lock.Files[f.Path]; {
		case bytes.Equal(have, f.Data) && haveExec == f.Exec:
			add(f.Path, StateCurrent)
		case ok && want == HashOf(have):
			add(f.Path, StateStarterUpdated)
		default:
			add(f.Path, StateEditedAndStarterChanged)
		}
	}
	for p := range lock.Files {
		if !inStarter[p] && !slices.Contains(contextPaths, p) {
			add(p, StateDropped)
		}
	}
	sort.Slice(res.Files, func(i, j int) bool { return res.Files[i].Path < res.Files[j].Path })
	return res
}

// roleOf returns "<dir>/<name>" for a path under .ard/<dir>/<name>/, else "".
func roleOf(p string) string {
	parts := strings.Split(p, "/")
	if len(parts) < 4 || parts[0] != ".ard" {
		return ""
	}
	return parts[1] + "/" + parts[2]
}

// executable reports whether the file is run or built by a role, or read by
// one that is: scan, aid and Dockerfile, and any file of a scanner or reviewer
// directory other than the prompt and Markdown (scan and aid read helpers such
// as merge.jq or docscan.go). config.yaml, prompts and context docs are not.
func executable(p string) bool {
	switch path.Base(p) {
	case "scan", "aid", "Dockerfile":
		return true
	}
	r := roleOf(p)
	if !strings.HasPrefix(r, "scanners/") && !strings.HasPrefix(r, "reviewers/") {
		return false
	}
	b := path.Base(p)
	return b != "prompt.txt" && b != "config.yaml" && !strings.HasSuffix(b, ".md")
}

// EnabledFrom builds Classify's enabled func from a resolved config: a role
// counts when the config loaded it.
func EnabledFrom(res *config.Resolved) func(string) bool {
	dirs := map[config.Kind]string{
		config.KindScanner: "scanners", config.KindTriage: "triage",
		config.KindWorker: "workers", config.KindReviewer: "reviewers",
	}
	set := map[string]bool{}
	if res != nil {
		for _, r := range res.Roles {
			set[dirs[r.Kind]+"/"+r.Name] = true
		}
	}
	if res != nil && res.Persona != nil {
		set["agents/main"] = true // the operator persona is not a role
	}
	return func(role string) bool { return set[role] }
}

var verRe = regexp.MustCompile(`^v(\d+)\.(\d+)\.(\d+)`)

func parseVer(s string) ([3]int, bool) {
	m := verRe.FindStringSubmatch(s)
	if m == nil {
		return [3]int{}, false
	}
	var v [3]int
	for i := range v {
		n, err := strconv.Atoi(m[i+1])
		if err != nil {
			return v, false
		}
		v[i] = n
	}
	return v, true
}

// versionOlder reports whether binary is strictly older than lock, comparing
// vMAJOR.MINOR.PATCH and ignoring any suffix. When either does not parse
// (dev builds, an empty lock version) it is false.
func versionOlder(binary, lock string) bool {
	b, ok1 := parseVer(binary)
	l, ok2 := parseVer(lock)
	if !ok1 || !ok2 {
		return false
	}
	for i := range b {
		if b[i] != l[i] {
			return b[i] < l[i]
		}
	}
	return false
}
