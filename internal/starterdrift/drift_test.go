package starterdrift

import (
	"reflect"
	"strings"
	"testing"
	"testing/fstest"

	"github.com/albertcbrown/ard/internal/config"
)

func hash(s string) string { return HashOf([]byte(s)) }

var starterFS = fstest.MapFS{
	"config.yaml":                 {Data: []byte("new\n")},
	"PRODUCT.md":                  {Data: []byte("ctx\n")},
	"scanners/cve/scan":           {Data: []byte("scan2\n")},
	"scanners/cve/prompt.txt":     {Data: []byte("p2\n")},
	"scanners/cve/merge.jq":       {Data: []byte("jq2\n")},
	"scanners/cve/Dockerfile":     {Data: []byte("d2\n")},
	"reviewers/eng/prompt.txt":    {Data: []byte("r2\n")},
	"workers/engineer/prompt.txt": {Data: []byte("w2\n")},
}

func TestClassify(t *testing.T) {
	existing := fstest.MapFS{
		".ard/config.yaml":                 {Data: []byte("new\n")},                // current
		".ard/scanners/cve/scan":           {Data: []byte("scan1\n"), Mode: 0o755}, // starter_updated
		".ard/scanners/cve/prompt.txt":     {Data: []byte("mine\n")},               // edited
		".ard/scanners/cve/merge.jq":       {Data: []byte("jq2\n")},                // current
		".ard/scanners/cve/Dockerfile":     {Data: []byte("d2\n")},                 // current
		".ard/workers/engineer/prompt.txt": {Data: []byte("mine\n")},               // no lock: edited
		".ard/PRODUCT.md":                  {Data: []byte("different\n")},          // context: ignored
	}
	lock := Lock{Version: "v1.0.0", Files: map[string]string{
		".ard/scanners/cve/scan": hash("scan1\n"),
		".ard/old/gone":          hash("x"),
		".ard/VISION.md":         hash("x"),
	}}
	got := Classify(existing, lock, starterFS, "v1.0.0", nil)
	want := map[string]State{
		".ard/config.yaml":                 StateCurrent,
		".ard/scanners/cve/scan":           StateStarterUpdated,
		".ard/scanners/cve/prompt.txt":     StateEditedAndStarterChanged,
		".ard/scanners/cve/merge.jq":       StateCurrent,
		".ard/scanners/cve/Dockerfile":     StateCurrent,
		".ard/workers/engineer/prompt.txt": StateEditedAndStarterChanged,
		".ard/reviewers/eng/prompt.txt":    StateMissing,
		".ard/old/gone":                    StateDropped,
	}
	if len(got.Files) != len(want) {
		t.Fatalf("files = %+v", got.Files)
	}
	for i, f := range got.Files {
		if want[f.Path] != f.State {
			t.Errorf("%s: %s, want %s", f.Path, f.State, want[f.Path])
		}
		if i > 0 && got.Files[i-1].Path >= f.Path {
			t.Errorf("not sorted at %s", f.Path)
		}
	}
	if got.Drifted() != 5 {
		t.Errorf("Drifted = %d", got.Drifted())
	}
}

func TestClassifyModeOnly(t *testing.T) {
	existing := fstest.MapFS{".ard/scanners/cve/scan": {Data: []byte("scan2\n"), Mode: 0o644}}
	st := fstest.MapFS{"scanners/cve/scan": {Data: []byte("scan2\n")}}
	lock := Lock{Files: map[string]string{".ard/scanners/cve/scan": hash("scan2\n")}}
	got := Classify(existing, lock, st, "dev", nil)
	if len(got.Files) != 1 || got.Files[0].State != StateStarterUpdated {
		t.Fatalf("got %+v", got.Files)
	}
	existing[".ard/scanners/cve/scan"].Mode = 0o755
	if got := Classify(existing, lock, st, "dev", nil); got.Files[0].State != StateCurrent {
		t.Fatalf("got %+v", got.Files)
	}
}

func TestVersionGuard(t *testing.T) {
	existing := fstest.MapFS{}
	for _, tt := range []struct {
		name, bin, lock string
		older           bool
	}{
		{"older", "v0.1.100", "v0.1.147-2-gabc", true},
		{"equal", "v0.1.147", "v0.1.147-2-gabc", false},
		{"newer", "v0.2.0", "v0.1.147", false},
		{"dev binary", "dev", "v0.1.147", false},
		{"unparseable lock", "v0.1.0", "weird", false},
		{"empty lock", "v0.1.0", "", false},
		{"suffixed binary", "v0.1.100-3-gdef", "v0.1.101", true},
	} {
		t.Run(tt.name, func(t *testing.T) {
			got := Classify(existing, Lock{Version: tt.lock}, starterFS, tt.bin, nil)
			if got.BinaryOlder != tt.older {
				t.Fatalf("BinaryOlder = %v", got.BinaryOlder)
			}
			if tt.older && len(got.Files) != 0 {
				t.Fatalf("files = %v", got.Files)
			}
			if !tt.older && len(got.Files) == 0 {
				t.Fatal("no files classified")
			}
		})
	}
}

func TestSeverity(t *testing.T) {
	enabled := func(r string) bool { return r != "scanners/off" }
	st := fstest.MapFS{
		"config.yaml":                 {Data: []byte("b")},
		"scanners/cve/scan":           {Data: []byte("b")},
		"scanners/cve/aid":            {Data: []byte("b")},
		"scanners/cve/Dockerfile":     {Data: []byte("b")},
		"scanners/cve/merge.jq":       {Data: []byte("b")},
		"scanners/cve/prompt.txt":     {Data: []byte("b")},
		"scanners/off/scan":           {Data: []byte("b")},
		"scanners/gone/scan":          {Data: []byte("b")},
		"workers/engineer/prompt.txt": {Data: []byte("b")},
	}
	existing := fstest.MapFS{}
	lock := Lock{Files: map[string]string{}}
	for p := range st {
		existing[".ard/"+p] = &fstest.MapFile{Data: []byte("a"), Mode: 0o755}
		lock.Files[".ard/"+p] = hash("a")
	}
	delete(existing, ".ard/scanners/gone/scan")
	lock.Files[".ard/dropped/scan"] = hash("a")
	want := map[string]Severity{
		".ard/config.yaml":                 Notice,
		".ard/scanners/cve/scan":           Warning,
		".ard/scanners/cve/aid":            Warning,
		".ard/scanners/cve/Dockerfile":     Warning,
		".ard/scanners/cve/merge.jq":       Warning,
		".ard/scanners/cve/prompt.txt":     Notice,
		".ard/scanners/off/scan":           Notice,
		".ard/scanners/gone/scan":          Notice, // missing
		".ard/workers/engineer/prompt.txt": Notice,
		".ard/dropped/scan":                Notice,
	}
	got := Classify(existing, lock, st, "dev", enabled)
	for _, f := range got.Files {
		if want[f.Path] != f.Severity {
			t.Errorf("%s (%s): %s, want %s", f.Path, f.State, f.Severity, want[f.Path])
		}
	}
	if got.Warnings() != 4 {
		t.Errorf("Warnings = %d", got.Warnings())
	}
}

func TestEnabledFrom(t *testing.T) {
	res := &config.Resolved{Roles: []config.Role{{Kind: config.KindScanner, Name: "cve"}, {Kind: config.KindWorker, Name: "engineer"}}}
	en := EnabledFrom(res)
	if !en("scanners/cve") || !en("workers/engineer") || en("scanners/other") || en("reviewers/cve") {
		t.Fatal("EnabledFrom wrong")
	}
}

func TestEnabledFromPersona(t *testing.T) {
	if EnabledFrom(&config.Resolved{})("agents/main") || EnabledFrom(nil)("agents/main") {
		t.Fatal("agents/main enabled without a persona")
	}
	if !EnabledFrom(&config.Resolved{Persona: &config.Persona{}})("agents/main") {
		t.Fatal("agents/main not enabled with a persona")
	}
}

func TestClassifyPersona(t *testing.T) {
	starter := fstest.MapFS{
		"agents/main/prompt.txt": {Data: []byte("p2\n")},
		"agents/main/rules.md":   {Data: []byte("r\n")},
	}
	existing := fstest.MapFS{".ard/agents/main/prompt.txt": {Data: []byte("mine\n")}}
	lock := Lock{Version: "v1.0.0", Files: map[string]string{".ard/agents/main/prompt.txt": hash("p1\n")}}
	en := EnabledFrom(&config.Resolved{Persona: &config.Persona{}})
	got := Classify(existing, lock, starter, "v1.0.0", en)
	by := map[string]FileDrift{}
	for _, f := range got.Files {
		by[f.Path] = f
	}
	if f := by[".ard/agents/main/rules.md"]; f.State != StateMissing || f.Severity != Notice {
		t.Errorf("rules.md = %+v, want missing notice", f)
	}
	if f := by[".ard/agents/main/prompt.txt"]; f.State != StateEditedAndStarterChanged || f.Severity != Notice {
		t.Errorf("prompt.txt = %+v, want edited notice", f)
	}
}

func TestSummary(t *testing.T) {
	if got := (Result{Files: []FileDrift{{State: StateCurrent}}}).Summary(); got != "ok" {
		t.Errorf("got %q", got)
	}
	r := Result{Files: []FileDrift{
		{State: StateStarterUpdated, Severity: Warning},
		{State: StateMissing, Severity: Notice},
		{State: StateDropped, Severity: Notice},
		{State: StateCurrent},
	}}
	if got, want := r.Summary(), "drift: 3 files (1 warnings); run ard init --pr"; got != want {
		t.Errorf("got %q want %q", got, want)
	}
	if got := (Result{BinaryOlder: true, LockVersion: "v1.2.3"}).Summary(); got != "binary older than .ard/ard-init.lock (v1.2.3); no drift check" {
		t.Errorf("got %q", got)
	}
}

func TestCheckFSMissingLock(t *testing.T) {
	existing := fstest.MapFS{".ard/scanners/cve/scan": {Data: []byte("x"), Mode: 0o755}}
	res := CheckFS(existing, "dev", nil)
	for _, f := range res.Files {
		if f.Path == ".ard/scanners/cve/scan" && f.State != StateEditedAndStarterChanged {
			t.Fatalf("got %+v", f)
		}
	}
}

// A repo prompt that predates the size, risk and areas fields still matches
// the hash ard init recorded, so it reports as starter_updated.
func TestClassifyTriageEngineerPromptWithoutAssessment(t *testing.T) {
	old := "frontmatter keys: role, status, attempt\n"
	starter := fstest.MapFS{"triage/engineer/prompt.txt": {Data: []byte(old + "size, risk, areas\n")}}
	existing := fstest.MapFS{".ard/triage/engineer/prompt.txt": {Data: []byte(old)}}
	lock := Lock{Version: "v1.0.0", Files: map[string]string{".ard/triage/engineer/prompt.txt": hash(old)}}
	got := Classify(existing, lock, starter, "v1.0.0", nil)
	if len(got.Files) != 1 || got.Files[0].State != StateStarterUpdated {
		t.Fatalf("files = %+v", got.Files)
	}
}

func TestParseLock(t *testing.T) {
	h := hash("x")
	tests := []struct {
		name     string
		in       string
		version  string
		files    map[string]string
		warnSubs []string
	}{
		{name: "empty", in: "", files: map[string]string{}},
		{name: "valid", in: "version: v0.1.1\nfiles:\n  .ard/scanners/cve/scan: " + h + "\n",
			version: "v0.1.1", files: map[string]string{".ard/scanners/cve/scan": h}},
		{name: "invalid yaml", in: "{{{ not yaml", files: map[string]string{}, warnSubs: []string{"not valid YAML"}},
		{name: "version not string", in: "version: [1]\n", files: map[string]string{}, warnSubs: []string{"version is not a string"}},
		{name: "files not mapping", in: "files: [a]\n", files: map[string]string{}, warnSubs: []string{"files is not a mapping"}},
		{name: "bad entries dropped",
			in: "version: v1\nfiles:\n  .ard/a: [1]\n  .ard/b: ABC\n  .gitignore: " + h +
				"\n  ../x: " + h + "\n  .ard/../y: " + h + "\n  .ard/config.yaml: " + h + "\n",
			version: "v1", files: map[string]string{".ard/config.yaml": h},
			warnSubs: []string{`"../x"`, `".ard/../y"`, `".ard/a"`, `".ard/b"`, `".gitignore"`}},
		{name: "missing files key", in: "version: v1\n", version: "v1", files: map[string]string{}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			l, warns := ParseLock([]byte(tt.in))
			if l.Version != tt.version {
				t.Errorf("version %q, want %q", l.Version, tt.version)
			}
			if l.Files == nil || !reflect.DeepEqual(l.Files, tt.files) {
				t.Errorf("files %v, want %v", l.Files, tt.files)
			}
			if len(warns) != len(tt.warnSubs) {
				t.Fatalf("warnings %q, want %d", warns, len(tt.warnSubs))
			}
			for i, sub := range tt.warnSubs {
				if !strings.Contains(warns[i], sub) {
					t.Errorf("warning %d %q lacks %q", i, warns[i], sub)
				}
			}
		})
	}
}
