//go:build integration

package roles

import (
	"bytes"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

// Needs the real osv-scanner, govulncheck, go, jq and network access. The
// vulnerable module is written into a temp dir and never committed: ard's own
// cve scanner would otherwise report it.
func TestIntegrationRealTools(t *testing.T) {
	for _, n := range []string{"osv-scanner", "govulncheck", "go", "jq"} {
		if _, err := exec.LookPath(n); err != nil {
			t.Skipf("%s not on PATH", n)
		}
	}
	dir := t.TempDir()
	write := func(name, s string) {
		if err := os.WriteFile(filepath.Join(dir, name), []byte(s), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	// golang.org/x/text v0.3.7 -> GO-2022-1059 / GHSA-69ch-w2m2-3vjp, reached
	// through language.ParseAcceptLanguage. Re-confirm against osv.dev if the
	// advisory is ever withdrawn.
	write("go.mod", "module example.com/vulnfixture\n\ngo 1.21\n\nrequire golang.org/x/text v0.3.7\n")
	write("main.go", `package main

import "golang.org/x/text/language"

func main() { _, _, _ = language.ParseAcceptLanguage("en") }
`)
	tidy := exec.Command("go", "mod", "tidy")
	tidy.Dir = dir
	if out, err := tidy.CombinedOutput(); err != nil {
		t.Fatalf("go mod tidy: %v\n%s", err, out)
	}
	out, _ := runScan(t, dir)
	const want = "osv:GHSA-69ch-w2m2-3vjp:go.mod:golang.org/x/text"
	hits := map[string]finding{}
	for _, f := range decode(t, out) { // stdlib advisories come and go: ignore them
		if !strings.HasSuffix(f.Fingerprint, ":stdlib") {
			hits[f.Fingerprint] = f
		}
	}
	// x/text v0.3.7 collects advisories over time: require the called one, and
	// that anything else on x/text is module-level only.
	g, ok := hits[want]
	if !ok {
		t.Fatalf("missing %s:\n%s", want, out)
	}
	if g.Severity != "high" || !strings.Contains(g.Body, "Reachable: yes") ||
		!strings.Contains(g.Body, "Reported by: govulncheck, osv-scanner") {
		t.Errorf("unexpected finding:\n%+v", g)
	}
	for fp, f := range hits {
		if !strings.HasSuffix(fp, ":go.mod:golang.org/x/text") {
			t.Errorf("finding on an unexpected module: %s", fp)
		}
		if fp != want && !strings.Contains(f.Body, "Reachable: no") {
			t.Errorf("%s should be unreachable:\n%s", fp, f.Body)
		}
	}
}

// ard's own checkout, exported from git so untracked worktrees and modules are
// not scanned. Logs the finding count; a new advisory must not fail the test.
func TestIntegrationScansRepoClean(t *testing.T) {
	for _, n := range []string{"osv-scanner", "govulncheck", "go", "jq", "git", "tar"} {
		if _, err := exec.LookPath(n); err != nil {
			t.Skipf("%s not on PATH", n)
		}
	}
	top, err := exec.Command("git", "rev-parse", "--show-toplevel").Output()
	if err != nil {
		t.Skipf("not in a git checkout: %v", err)
	}
	dir := t.TempDir()
	arch := exec.Command("sh", "-c", `git -C "$1" archive HEAD | tar -x -C "$2"`, "sh", strings.TrimSpace(string(top)), dir)
	if out, err := arch.CombinedOutput(); err != nil {
		t.Fatalf("export: %v\n%s", err, out)
	}
	scan, err := filepath.Abs("scanners/cve/scan")
	if err != nil {
		t.Fatal(err)
	}
	cmd := exec.Command(scan)
	cmd.Dir = dir
	var stderr bytes.Buffer
	cmd.Stderr = &stderr
	out, err := cmd.Output()
	if err != nil {
		t.Fatalf("scan: %v\n%s", err, stderr.String())
	}
	t.Logf("%d finding(s)\n%s", len(decode(t, out)), stderr.String())
}

// runScan runs the real scan script in dir and returns stdout and stderr.
func runScan(t *testing.T, dir string) (stdout, stderr []byte) {
	t.Helper()
	scan, err := filepath.Abs("scanners/cve/scan")
	if err != nil {
		t.Fatal(err)
	}
	cmd := exec.Command(scan)
	cmd.Dir = dir
	var se bytes.Buffer
	cmd.Stderr = &se
	out, err := cmd.Output()
	if err != nil {
		t.Fatalf("scan: %v\n%s", err, se.String())
	}
	return out, se.Bytes()
}

func writeFiles(t *testing.T, dir string, files map[string]string) {
	t.Helper()
	for name, s := range files {
		p := filepath.Join(dir, name)
		if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(p, []byte(s), 0o644); err != nil {
			t.Fatal(err)
		}
	}
}

// ecoCase is one known-vulnerable pinned package in one ecosystem's manifest.
// The files are written into a temp dir at run time, never committed, so ard's
// own cve scanner does not report them. advisory is the canonical id merge.jq
// picks (the smallest GHSA id of the group). To re-confirm an id, open
// https://osv.dev/vulnerability/<id>, check that it lists the package and
// version as affected, or run the scan on the fixture and read the
// fingerprints. The versions are old and widely reported, so the advisories
// are unlikely to be withdrawn.
type ecoCase struct {
	name     string
	files    map[string]string // path -> content, relative to the scanned root
	manifest string            // the path the finding must report
	advisory string
	pkg      string
	version  string
}

var ecoCases = []ecoCase{
	{
		// https://osv.dev/vulnerability/GHSA-35jh-r3h4-6jhm (CVE-2021-23337, lodash command injection)
		name:     "npm",
		manifest: "package-lock.json",
		advisory: "GHSA-35jh-r3h4-6jhm", pkg: "lodash", version: "4.17.15",
		files: map[string]string{"package-lock.json": `{"name":"fixture","lockfileVersion":3,"requires":true,"packages":{"":{"name":"fixture","dependencies":{"lodash":"4.17.15"}},"node_modules/lodash":{"version":"4.17.15"}}}
`},
	},
	{
		// https://osv.dev/vulnerability/GHSA-6r97-cj55-9hrq (Django 2.2.0)
		name:     "requirements",
		manifest: "requirements.txt",
		advisory: "GHSA-6r97-cj55-9hrq", pkg: "django", version: "2.2.0",
		files: map[string]string{"requirements.txt": "django==2.2.0\n"},
	},
	{
		// https://osv.dev/vulnerability/GHSA-462w-v97r-4m45 (Jinja2 2.10)
		name:     "poetry",
		manifest: "poetry.lock",
		advisory: "GHSA-462w-v97r-4m45", pkg: "jinja2", version: "2.10",
		files: map[string]string{"poetry.lock": `[[package]]
name = "jinja2"
version = "2.10"
description = "A small but fast and easy to use stand-alone template engine"
category = "main"
optional = false
python-versions = "*"

[metadata]
lock-version = "1.1"
python-versions = "*"
content-hash = "0"
`},
	},
	{
		// https://osv.dev/vulnerability/GHSA-cr5j-953j-xw5p (Nokogiri 1.10.0)
		name:     "gem",
		manifest: "Gemfile.lock",
		advisory: "GHSA-cr5j-953j-xw5p", pkg: "nokogiri", version: "1.10.0",
		files: map[string]string{"Gemfile.lock": `GEM
  remote: https://rubygems.org/
  specs:
    mini_portile2 (2.3.0)
    nokogiri (1.10.0)
      mini_portile2 (~> 2.3.0)

PLATFORMS
  ruby

DEPENDENCIES
  nokogiri (= 1.10.0)

BUNDLED WITH
   2.1.4
`},
	},
	{
		// https://osv.dev/vulnerability/GHSA-jfh8-c2jp-5v3q (CVE-2021-44228, Log4Shell)
		name:     "maven",
		manifest: "pom.xml",
		advisory: "GHSA-jfh8-c2jp-5v3q", pkg: "org.apache.logging.log4j:log4j-core", version: "2.14.1",
		files: map[string]string{"pom.xml": `<project xmlns="http://maven.apache.org/POM/4.0.0">
  <modelVersion>4.0.0</modelVersion>
  <groupId>example</groupId>
  <artifactId>fixture</artifactId>
  <version>1</version>
  <dependencies>
    <dependency>
      <groupId>org.apache.logging.log4j</groupId>
      <artifactId>log4j-core</artifactId>
      <version>2.14.1</version>
    </dependency>
  </dependencies>
</project>
`},
	},
	{
		// https://osv.dev/vulnerability/GHSA-mm7v-vpv8-xfc3 (RUSTSEC-2019-0009, smallvec double free)
		name:     "cargo",
		manifest: "Cargo.lock",
		advisory: "GHSA-mm7v-vpv8-xfc3", pkg: "smallvec", version: "0.6.9",
		files: map[string]string{"Cargo.lock": `version = 3

[[package]]
name = "smallvec"
version = "0.6.9"
source = "registry+https://github.com/rust-lang/crates.io-index"
`},
	},
}

var excludedDirs = []string{"testdata", "vendor", "node_modules"}

func needEcoTools(t *testing.T) {
	t.Helper()
	for _, n := range []string{"osv-scanner", "jq"} {
		if _, err := exec.LookPath(n); err != nil {
			t.Skipf("%s not on PATH", n)
		}
	}
}

// checkEco asserts the scan output reports the case's advisory with its
// package, installed version and manifest.
func checkEco(t *testing.T, c ecoCase, out []byte) {
	t.Helper()
	want := fmt.Sprintf("osv:%s:%s:%s", c.advisory, c.manifest, c.pkg)
	for _, f := range decode(t, out) {
		if f.Fingerprint != want {
			continue
		}
		if !strings.Contains(f.Body, "Installed: `"+c.version+"`") {
			t.Errorf("%s: want installed %s:\n%s", want, c.version, f.Body)
		}
		if len(f.Files) != 1 || f.Files[0] != c.manifest {
			t.Errorf("%s: files = %v, want [%s]", want, f.Files, c.manifest)
		}
		return
	}
	t.Fatalf("missing %s:\n%s", want, out)
}

// checkExcluded asserts that a fixture under an excluded directory produced no
// finding and that stderr has the excluded line.
func checkExcluded(t *testing.T, c ecoCase, dir string, out, stderr []byte) {
	t.Helper()
	if fs := decode(t, out); len(fs) != 0 {
		t.Errorf("%s: %d finding(s) from an excluded directory:\n%s", c.name, len(fs), out)
	}
	se := string(stderr)
	if !strings.Contains(se, "cve: excluded ") {
		t.Errorf("no excluded line:\n%s", se)
	}
	// osv-scanner itself never walks node_modules, so scan has nothing to count
	// there ("excluded 0"); testdata/ and vendor/ must be reported by path.
	if dir != "node_modules" && !strings.Contains(se, dir+"/"+c.manifest) {
		t.Errorf("stderr does not name %s/%s:\n%s", dir, c.manifest, se)
	}
}

func prefixed(c ecoCase, dir string) map[string]string {
	m := map[string]string{}
	for p, s := range c.files {
		m[dir+"/"+p] = s
	}
	return m
}

// Needs the real osv-scanner and jq, and network access. Each subtest fails if
// its finding disappears. No go.mod is written, so govulncheck is not needed.
func TestIntegrationEcosystems(t *testing.T) {
	needEcoTools(t)
	for _, c := range ecoCases {
		t.Run(c.name, func(t *testing.T) {
			dir := t.TempDir()
			writeFiles(t, dir, c.files)
			out, stderr := runScan(t, dir)
			checkEco(t, c, out)
			if want := "cve: osv " + c.manifest + " ("; !strings.Contains(string(stderr), want) {
				t.Errorf("stderr has no %q line:\n%s", want, stderr)
			}
		})
	}
}

// The same fixtures under testdata/, vendor/ and node_modules/ are dropped.
func TestIntegrationExcludedPaths(t *testing.T) {
	needEcoTools(t)
	for _, c := range ecoCases {
		for _, d := range excludedDirs {
			t.Run(c.name+"/"+d, func(t *testing.T) {
				dir := t.TempDir()
				writeFiles(t, dir, prefixed(c, d))
				out, stderr := runScan(t, dir)
				checkExcluded(t, c, d, out, stderr)
			})
		}
	}
}
