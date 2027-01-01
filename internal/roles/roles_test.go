package roles

import (
	"bytes"
	"encoding/json"
	"io/fs"
	"os"
	"path"
	"regexp"
	"slices"
	"sort"
	"strings"
	"testing"
	"testing/fstest"
	"time"

	"github.com/albertcbrown/ard/internal/config"
)

func TestFSContents(t *testing.T) {
	var got []string
	err := fs.WalkDir(FS, ".", func(p string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if !d.IsDir() {
			got = append(got, p)
		}
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
	sort.Strings(got)
	want := []string{"PRODUCT.md", "TECH_STACK.md", "VISION.md", "agents/main/prompt.txt", "agents/main/rules.md", "config.yaml", "reviewers/eng-review/prompt.txt", "reviewers/license-review/allowlist.txt", "reviewers/license-review/prompt.txt", "reviewers/product-manager-review/prompt.txt", "reviewers/security-review/Dockerfile", "reviewers/security-review/aid", "reviewers/security-review/normalize.jq", "reviewers/security-review/prompt.txt", "reviewers/security-review/rules/security.yml", "scanners/architecture/prompt.txt", "scanners/cve/Dockerfile", "scanners/cve/merge.jq", "scanners/cve/scan", "scanners/docs/Dockerfile", "scanners/docs/docscan.go", "scanners/docs/scan", "scanners/error-codes/Dockerfile", "scanners/error-codes/errcodes.jq", "scanners/error-codes/scan", "scanners/lint/Dockerfile", "scanners/lint/normalize.jq", "scanners/lint/scan", "scanners/lts/Dockerfile", "scanners/lts/cargo.jq", "scanners/lts/cargodeps.jq", "scanners/lts/composer-packagist.jq", "scanners/lts/composer.jq", "scanners/lts/eol.jq", "scanners/lts/gemlock.jq", "scanners/lts/gomod.jq", "scanners/lts/gradle.jq", "scanners/lts/gradlescript.jq", "scanners/lts/maven.jq", "scanners/lts/mavenlatest.jq", "scanners/lts/npm.jq", "scanners/lts/npmlock.jq", "scanners/lts/nuget.jq", "scanners/lts/nugetlatest.jq", "scanners/lts/outdated.jq", "scanners/lts/products.json", "scanners/lts/pylock.jq", "scanners/lts/pymanifest.jq", "scanners/lts/pypi.jq", "scanners/lts/refs.jq", "scanners/lts/rubygems.jq", "scanners/lts/scan", "scanners/missing-tests/Dockerfile", "scanners/missing-tests/missingtests.go", "scanners/missing-tests/scan", "scanners/trufflehog-history/Dockerfile", "scanners/trufflehog-history/exclude-paths", "scanners/trufflehog-history/findings.jq", "scanners/trufflehog-history/history", "scanners/trufflehog-history/scan", "scanners/trufflehog/Dockerfile", "scanners/trufflehog/exclude-paths", "scanners/trufflehog/findings.jq", "scanners/trufflehog/scan", "triage/architect/prompt.txt", "triage/designer/prompt.txt", "triage/documentation-planner/prompt.txt", "triage/engineer/prompt.txt", "triage/lead/prompt.txt", "triage/product-manager/prompt.txt", "workers/engineer/prompt.txt"}
	if strings.Join(got, ",") != strings.Join(want, ",") {
		t.Fatalf("embedded files = %v, want %v", got, want)
	}
	for _, p := range got {
		if strings.HasSuffix(p, "_test.go") || strings.Contains(p, "testdata") {
			t.Errorf("%s must not be embedded: ard init would copy it into target repos", p)
		}
	}
}

// embed.FS reports 0444 for everything, so the exec bit must be checked on disk
// to catch a mode lost in git.
func TestScanIsExecutableOnDisk(t *testing.T) {
	for _, p := range []string{"scanners/cve/scan", "scanners/docs/scan", "scanners/error-codes/scan", "scanners/lint/scan", "scanners/missing-tests/scan", "scanners/trufflehog/scan", "scanners/trufflehog-history/scan", "scanners/lts/scan", "reviewers/security-review/aid"} {
		fi, err := os.Stat(p)
		if err != nil {
			t.Fatal(err)
		}
		if fi.Mode()&0o111 == 0 {
			t.Fatalf("%s mode %v has no exec bit", p, fi.Mode())
		}
	}
}

func TestExecutableNames(t *testing.T) {
	if len(ExecutableNames) != 2 || ExecutableNames[0] != "scan" || ExecutableNames[1] != "aid" {
		t.Fatalf("ExecutableNames = %v", ExecutableNames)
	}
}

// This is what #27's writer must do: embed.FS drops modes (everything is 0444),
// so files named in ExecutableNames are written 0755.
func TestEmbeddedCveRoleLoadsAsScanner(t *testing.T) {
	// Without the chmod, config rejects the role: the exec bit really is needed.
	if _, err := config.LoadFS(starterFS(t, false), "/repo"); err == nil || !strings.Contains(err.Error(), "executable") {
		t.Fatalf("want an 'executable' error without chmod, got %v", err)
	}

	res, err := config.LoadFS(starterFS(t, true), "/repo")
	if err != nil {
		t.Fatalf("LoadFS: %v", err)
	}
	var found *config.Role
	for i := range res.Roles {
		if res.Roles[i].Kind == config.KindScanner && res.Roles[i].Name == "cve" {
			found = &res.Roles[i]
		}
	}
	if found == nil {
		t.Fatalf("no scanner role cve in %+v", res.Roles)
	}
	if found.ScanPath != ".ard/scanners/cve/scan" || found.PromptPath != "" || !found.Autoclose {
		t.Errorf("unexpected role: %+v", found)
	}
	if found.Every != 6*time.Hour || found.MaxOpen != 10 || found.GroupSize != 1 {
		t.Errorf("cve overrides: every=%v max_open=%d group_size=%d, want 6h, 10, 1", found.Every, found.MaxOpen, found.GroupSize)
	}
	if found.Dockerfile != ".ard/scanners/cve/Dockerfile" {
		t.Errorf("Dockerfile = %q", found.Dockerfile)
	}
	if !slices.Equal(found.Extra, []string{"merge.jq"}) {
		t.Errorf("Extra = %v, want [merge.jq]", found.Extra)
	}
}

func TestEmbeddedErrorCodesRoleLoadsAsScanner(t *testing.T) {
	res, err := config.LoadFS(starterFS(t, true), "/repo")
	if err != nil {
		t.Fatalf("LoadFS: %v", err)
	}
	for _, r := range res.Roles {
		if r.Kind != config.KindScanner || r.Name != "error-codes" {
			continue
		}
		if r.ScanPath != ".ard/scanners/error-codes/scan" || !r.Autoclose || r.Every != 24*time.Hour || r.GroupSize != 20 || r.MaxOpen != 5 {
			t.Errorf("unexpected role: %+v", r)
		}
		if r.Dockerfile != ".ard/scanners/error-codes/Dockerfile" {
			t.Errorf("Dockerfile = %q", r.Dockerfile)
		}
		if !slices.Equal(r.Extra, []string{"errcodes.jq"}) {
			t.Errorf("Extra = %v, want [errcodes.jq]", r.Extra)
		}
		return
	}
	t.Fatal("no scanner role error-codes")
}

func TestEmbeddedLintRoleLoadsAsScanner(t *testing.T) {
	res, err := config.LoadFS(starterFS(t, true), "/repo")
	if err != nil {
		t.Fatalf("LoadFS: %v", err)
	}
	r, ok := res.Role(config.KindScanner, "lint")
	if !ok {
		t.Fatalf("no scanner role lint in %+v", res.Roles)
	}
	if r.ScanPath != ".ard/scanners/lint/scan" || !r.Autoclose || r.Every != 24*time.Hour || r.MaxOpen != 20 || r.GroupSize != 20 {
		t.Errorf("unexpected role: %+v", r)
	}
	if r.Dockerfile != ".ard/scanners/lint/Dockerfile" {
		t.Errorf("Dockerfile = %q", r.Dockerfile)
	}
	if !slices.Equal(r.Extra, []string{"normalize.jq"}) {
		t.Errorf("Extra = %v, want [normalize.jq]", r.Extra)
	}
	// Linter config is protected: a PR must not weaken it unreviewed.
	if !res.Protected(".golangci.yml") || !res.Protected("sub/dir/.golangci.toml") {
		t.Error(".golangci.* is not a protected path")
	}
}

func TestEmbeddedDocsRoleLoadsAsScanner(t *testing.T) {
	res, err := config.LoadFS(starterFS(t, true), "/repo")
	if err != nil {
		t.Fatalf("LoadFS: %v", err)
	}
	r, ok := res.Role(config.KindScanner, "docs")
	if !ok {
		t.Fatalf("no scanner role docs in %+v", res.Roles)
	}
	if r.ScanPath != ".ard/scanners/docs/scan" || r.PromptPath != "" || !r.Autoclose {
		t.Errorf("unexpected role: %+v", r)
	}
	if r.Every != 72*time.Hour || r.MaxOpen != 3 || r.GroupSize != 10 {
		t.Errorf("docs overrides: every=%v max_open=%d group_size=%d, want 72h, 3, 10", r.Every, r.MaxOpen, r.GroupSize)
	}
	if r.Dockerfile != ".ard/scanners/docs/Dockerfile" {
		t.Errorf("Dockerfile = %q", r.Dockerfile)
	}
	if !slices.Equal(r.Extra, []string{"docscan.go"}) {
		t.Errorf("Extra = %v, want [docscan.go]", r.Extra)
	}
	if r.ReadsUntrusted() {
		t.Error("docs scanner must not read untrusted input")
	}
}

// starterFS lays the embedded starter out as a repo's .ard/ directory.
func starterFS(t *testing.T, chmod bool) fstest.MapFS {
	t.Helper()
	m := fstest.MapFS{}
	err := fs.WalkDir(FS, ".", func(p string, d fs.DirEntry, err error) error {
		if err != nil || d.IsDir() {
			return err
		}
		b, err := FS.ReadFile(p)
		if err != nil {
			return err
		}
		mode := fs.FileMode(0o644)
		if chmod && slices.Contains(ExecutableNames, path.Base(p)) {
			mode = 0o755
		}
		m[".ard/"+p] = &fstest.MapFile{Data: b, Mode: mode}
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
	return m
}

func TestEmbeddedTrufflehogRoleLoadsAsScanner(t *testing.T) {
	res, err := config.LoadFS(starterFS(t, true), "/repo")
	if err != nil {
		t.Fatalf("LoadFS: %v", err)
	}
	for _, r := range res.Roles {
		if r.Kind != config.KindScanner || r.Name != "trufflehog" {
			continue
		}
		if r.ScanPath != ".ard/scanners/trufflehog/scan" || !r.Autoclose || r.Every != 24*time.Hour || r.GroupSize != 1 || r.MaxOpen != 5 || r.Timeout != 30*time.Minute {
			t.Errorf("unexpected role: %+v", r)
		}
		if r.Route != config.RouteNeedsHuman {
			t.Errorf("Route = %v, want needs-human", r.Route)
		}
		if r.Dockerfile != ".ard/scanners/trufflehog/Dockerfile" {
			t.Errorf("Dockerfile = %q", r.Dockerfile)
		}
		if !slices.Equal(r.Extra, []string{"exclude-paths", "findings.jq"}) {
			t.Errorf("Extra = %v, want [exclude-paths findings.jq]", r.Extra)
		}
		return
	}
	t.Fatal("no scanner role trufflehog")
}

func TestEmbeddedMissingTestsRoleLoadsAsScanner(t *testing.T) {
	res, err := config.LoadFS(starterFS(t, true), "/repo")
	if err != nil {
		t.Fatalf("LoadFS: %v", err)
	}
	for _, r := range res.Roles {
		if r.Kind != config.KindScanner || r.Name != "missing-tests" {
			continue
		}
		if r.ScanPath != ".ard/scanners/missing-tests/scan" || !r.Autoclose || r.Every != 24*time.Hour || r.GroupSize != 10 || r.MaxOpen != 20 {
			t.Errorf("unexpected role: %+v", r)
		}
		if r.Dockerfile != ".ard/scanners/missing-tests/Dockerfile" {
			t.Errorf("Dockerfile = %q", r.Dockerfile)
		}
		return
	}
	t.Fatal("no scanner role missing-tests")
}

func TestEmbeddedTrufflehogHistoryRoleLoadsAsScanner(t *testing.T) {
	res, err := config.LoadFS(starterFS(t, true), "/repo")
	if err != nil {
		t.Fatalf("LoadFS: %v", err)
	}
	for _, r := range res.Roles {
		if r.Kind != config.KindScanner || r.Name != "trufflehog-history" {
			continue
		}
		if r.ScanPath != ".ard/scanners/trufflehog-history/scan" || r.Autoclose || r.Every != 168*time.Hour || r.GroupSize != 1 || r.MaxOpen != 5 || r.Timeout != 60*time.Minute {
			t.Errorf("unexpected role: %+v", r)
		}
		if r.Route != config.RouteNeedsHuman || r.Dockerfile != ".ard/scanners/trufflehog-history/Dockerfile" {
			t.Errorf("Route %v, Dockerfile %q", r.Route, r.Dockerfile)
		}
		if !r.ReadsHistory() {
			t.Errorf("ReadsHistory = false; Extra = %v", r.Extra)
		}
		return
	}
	t.Fatal("no scanner role trufflehog-history")
}

func TestHeadTrufflehogDoesNotReadHistory(t *testing.T) {
	res, err := config.LoadFS(starterFS(t, true), "/repo")
	if err != nil {
		t.Fatal(err)
	}
	for _, r := range res.Roles {
		if r.Name != "trufflehog-history" && r.ReadsHistory() {
			t.Errorf("role %s reads history", r.Name)
		}
	}
}

func TestEmbeddedLtsRoleLoadsAsScanner(t *testing.T) {
	res, err := config.LoadFS(starterFS(t, true), "/repo")
	if err != nil {
		t.Fatalf("LoadFS: %v", err)
	}
	for _, r := range res.Roles {
		if r.Kind != config.KindScanner || r.Name != "lts" {
			continue
		}
		if r.ScanPath != ".ard/scanners/lts/scan" || !r.Autoclose || r.Every != 7*24*time.Hour || r.MaxOpen != 5 || r.GroupSize != 1 {
			t.Errorf("unexpected role: %+v", r)
		}
		if r.Dockerfile != ".ard/scanners/lts/Dockerfile" {
			t.Errorf("Dockerfile = %q", r.Dockerfile)
		}
		if !slices.Equal(r.Extra, []string{"cargo.jq", "cargodeps.jq", "composer-packagist.jq", "composer.jq", "eol.jq", "gemlock.jq", "gomod.jq", "gradle.jq", "gradlescript.jq", "maven.jq", "mavenlatest.jq", "npm.jq", "npmlock.jq", "nuget.jq", "nugetlatest.jq", "outdated.jq", "products.json", "pylock.jq", "pymanifest.jq", "pypi.jq", "refs.jq", "rubygems.jq"}) {
			t.Errorf("Extra = %v", r.Extra)
		}
		return
	}
	t.Fatal("no scanner role lts")
}

func TestLtsProductsJSON(t *testing.T) {
	b, err := FS.ReadFile("scanners/lts/products.json")
	if err != nil {
		t.Fatal(err)
	}
	var top map[string]map[string]string
	if err := json.Unmarshal(b, &top); err != nil {
		t.Fatal(err)
	}
	if len(top) != 2 || top["images"] == nil || top["npm"] == nil {
		t.Fatalf("want exactly the keys images and npm, got %v", top)
	}
	slug := regexp.MustCompile(`^[a-z0-9][a-z0-9.-]{0,63}$`)
	for table, m := range top {
		for name, s := range m {
			if !slug.MatchString(s) {
				t.Errorf("%s[%q]: bad slug %q", table, name, s)
			}
		}
	}
	// encoding/json keeps the last of a duplicated key: count the raw keys.
	for table, m := range top {
		var raw map[string]json.RawMessage
		_ = json.Unmarshal(b, &raw)
		dec := json.NewDecoder(bytes.NewReader(raw[table]))
		n := 0
		tok := func() {
			if _, err := dec.Token(); err != nil {
				t.Fatal(err)
			}
		}
		tok()
		for dec.More() {
			tok()
			tok()
			n++
		}
		if n != len(m) {
			t.Errorf("%s: duplicate keys (%d entries, %d unique)", table, n, len(m))
		}
	}
}

// maxPromptLines is the ceiling for a starter prompt. Format rules that
// close-out already enforces belong in its error messages, not in every
// prompt. The two prompts below carry tool and dependency sections that no
// check enforces, so they get a higher, explicit ceiling; lower it as they
// shrink.
// The four report headings (#1410) added about 20 lines to each prompt.
const maxPromptLines = 220

var promptLineExceptions = map[string]int{
	"triage/engineer/prompt.txt":           240, // carries the Tests format block
	"reviewers/license-review/prompt.txt":  250,
	"reviewers/security-review/prompt.txt": 280,
}

// TestStarterPromptLength keeps the embedded starter prompts from growing
// back.
func TestStarterPromptLength(t *testing.T) {
	n := 0
	err := fs.WalkDir(FS, ".", func(p string, d fs.DirEntry, err error) error {
		if err != nil || d.IsDir() || path.Base(p) != "prompt.txt" {
			return err
		}
		b, err := FS.ReadFile(p)
		if err != nil {
			return err
		}
		n++
		limit := maxPromptLines
		if l, ok := promptLineExceptions[p]; ok {
			limit = l
		}
		if lines := strings.Count(string(b), "\n"); lines > limit {
			t.Errorf("%s has %d lines, want at most %d", p, lines, limit)
		}
		return nil
	})
	if err != nil || n == 0 {
		t.Fatalf("walk: %v (%d prompts)", err, n)
	}
}

func TestStarterHasAgentsMain(t *testing.T) {
	p, err := fs.ReadFile(FS, "agents/main/prompt.txt")
	if err != nil || len(strings.TrimSpace(string(p))) == 0 {
		t.Fatalf("agents/main/prompt.txt: %v", err)
	}
	if _, err := fs.ReadFile(FS, "agents/main/rules.md"); err != nil {
		t.Fatal(err)
	}
	cfg, err := fs.ReadFile(FS, "config.yaml")
	if err != nil || !strings.Contains(string(cfg), "- .ard/agents/\n") {
		t.Fatalf("starter config.yaml must list .ard/agents/ in protected_paths (err %v)", err)
	}
	res, err := config.LoadFS(starterFS(t, true), "/repo")
	if err != nil {
		t.Fatalf("starter does not load: %v", err)
	}
	if res.Persona == nil || res.Persona.RulesPath == "" {
		t.Fatalf("Persona = %+v", res.Persona)
	}
}
