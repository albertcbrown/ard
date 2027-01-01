package servecmd

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"log/slog"
	"path/filepath"
	"strings"
	"testing"

	"github.com/albertcbrown/ard/internal/closeout"
	"github.com/albertcbrown/ard/internal/config"
	"github.com/albertcbrown/ard/internal/github"
	"github.com/albertcbrown/ard/internal/redact"
)

func TestWarnHost(t *testing.T) {
	role := func(k config.Kind, name, dockerfile, scan string) config.Role {
		return config.Role{Kind: k, Name: name, Dockerfile: dockerfile, ScanPath: scan}
	}
	lead := role(config.KindTriage, "lead", "", "")
	tests := []struct {
		name  string
		calls [][]config.Role
		want  []string // roles warned about, in order
	}{
		{"triage without Dockerfile warns once across calls",
			[][]config.Role{{lead}, {lead}}, []string{"lead"}},
		{"role added later warns",
			[][]config.Role{{lead}, {lead, role(config.KindWorker, "dev", "", "")}}, []string{"lead", "dev"}},
		{"Dockerfile role never warns",
			[][]config.Role{{role(config.KindTriage, "lead", ".ard/triage/lead/Dockerfile", "")}}, nil},
		{"deterministic scanner never warns",
			[][]config.Role{{role(config.KindScanner, "cve", "", ".ard/scanners/cve/scan")}}, nil},
		{"LLM scanner warns",
			[][]config.Role{{role(config.KindScanner, "lint", "", "")}}, []string{"lint"}},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			var logs, errs bytes.Buffer
			c := &cfgLoader{log: slog.New(slog.NewTextHandler(&logs, nil)), stderr: &errs}
			for _, roles := range tc.calls {
				c.warnHost(&config.Resolved{Executor: "local", Roles: roles})
			}
			if n := strings.Count(logs.String(), "executor.host_untrusted"); n != len(tc.want) {
				t.Fatalf("%d log lines, want %d:\n%s", n, len(tc.want), logs.String())
			}
			if n := strings.Count(errs.String(), "WARNING:"); n != len(tc.want) {
				t.Fatalf("%d stderr lines, want %d:\n%s", n, len(tc.want), errs.String())
			}
			for _, r := range tc.want {
				if !strings.Contains(logs.String(), "role="+r) {
					t.Errorf("no warning for %s:\n%s", r, logs.String())
				}
			}
		})
	}
}

func TestWarnIntakeOncePerValue(t *testing.T) {
	var logs bytes.Buffer
	c := &cfgLoader{log: slog.New(slog.NewTextHandler(&logs, nil))}
	cfg := func(m config.IntakeMode, l string) *config.Resolved {
		return &config.Resolved{Intake: config.Intake{Mode: m, Label: l}}
	}
	for _, r := range []*config.Resolved{
		cfg(config.IntakeLabel, "ard:needs-human"), cfg(config.IntakeLabel, "ard:needs-human"),
		cfg(config.IntakeLabel, "ard:hold"), cfg(config.IntakeLabel, "ard:intake"),
		cfg(config.IntakeLabel, ""), cfg(config.IntakeAll, "ard:pause"),
	} {
		c.warnIntake(r)
	}
	if n := strings.Count(logs.String(), "config.intake_invalid"); n != 2 {
		t.Errorf("%d warnings, want 2 (one per distinct invalid value):\n%s", n, logs.String())
	}
	if !strings.Contains(logs.String(), "level=ERROR") {
		t.Errorf("not at error level:\n%s", logs.String())
	}
}

type captureCommenter struct{ bodies []string }

func (c *captureCommenter) CreateComment(_ context.Context, _ int, body string) (github.Comment, error) {
	c.bodies = append(c.bodies, body)
	return github.Comment{}, nil
}

func TestReportReplacesHostPaths(t *testing.T) {
	home := t.TempDir()
	host := closeout.HostPaths{Home: home, ArdRoot: filepath.Join(home, ".ard")}
	secret := filepath.Join(host.ArdRoot, "config", "o", "r", "abc123")
	err := fmt.Errorf("config: snapshot: %w", &fs.PathError{Op: "rename", Path: secret, Err: errors.New("no such file")})
	paths, perr := newPathRedactor(host)
	if perr != nil {
		t.Fatal(perr)
	}
	for name, p := range map[string]*redact.Secrets{"rules": paths, "no rules": nil} {
		cm := &captureCommenter{}
		c := &cfgLoader{fx: cm, log: slog.New(slog.NewTextHandler(io.Discard, nil)), issue: func() int { return 5 }, paths: p}
		c.report(context.Background(), err)
		if len(cm.bodies) != 1 {
			t.Fatalf("%s: %d comments", name, len(cm.bodies))
		}
		if strings.Contains(cm.bodies[0], home) {
			t.Errorf("%s: comment holds the host path: %s", name, cm.bodies[0])
		}
		if p != nil && !strings.Contains(cm.bodies[0], "~/.ard/config/o/r/abc123") {
			t.Errorf("%s: placeholder missing: %s", name, cm.bodies[0])
		}
	}
}

func TestWarnHostAgentImage(t *testing.T) {
	var logs, errs bytes.Buffer
	c := &cfgLoader{log: slog.New(slog.NewTextHandler(&logs, nil)), stderr: &errs, agentImage: true}
	c.warnHost(&config.Resolved{Executor: "local", Roles: []config.Role{{Kind: config.KindTriage, Name: "lead"}}})
	if logs.Len() != 0 || errs.Len() != 0 {
		t.Errorf("warned with an agent image: %q %q", logs.String(), errs.String())
	}
}

func TestResolveModelCredentialsPerAdapter(t *testing.T) {
	var logs bytes.Buffer
	log := slog.New(slog.NewTextHandler(&logs, nil))
	val := strings.Repeat("k", 24)
	env := map[string]string{"ANTHROPIC_API_KEY": val}
	set, err := resolveModelCredentials(log, func(k string) string { return env[k] })
	if err != nil {
		t.Fatal(err)
	}
	if set.For("claude").IsZero() || !set.For("kimi").IsZero() {
		t.Fatalf("set = %v", set)
	}
	if strings.Contains(logs.String(), "kimi") || strings.Contains(logs.String(), val) {
		t.Errorf("claude-only config logged kimi or a value: %s", logs.String())
	}
	env["KIMI_API_KEY"] = val + "kimi"
	set, err = resolveModelCredentials(log, func(k string) string { return env[k] })
	if err != nil || set.For("kimi").Name != "KIMI_API_KEY" {
		t.Fatalf("set = %v, err = %v", set, err)
	}
	if strings.Contains(logs.String(), val+"kimi") {
		t.Error("value logged")
	}
}

type fakeSrc struct{ res *config.Resolved }

func (f fakeSrc) Load(context.Context) (*config.Resolved, error) { return f.res, nil }

func TestLoadRejectsKimiWithoutContainer(t *testing.T) {
	role := config.Role{Kind: config.KindTriage, Name: "lead", Agent: "kimi"}
	for _, tc := range []struct {
		name    string
		exec    string
		image   bool
		wantErr bool
	}{
		{"local no image", "local", false, true},
		{"local with image", "local", true, false},
		{"k8s", "k8s", true, true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			c := &cfgLoader{
				src:        fakeSrc{&config.Resolved{Executor: tc.exec, Roles: []config.Role{role}}},
				fx:         &captureCommenter{},
				issue:      func() int { return 5 },
				log:        slog.New(slog.NewTextHandler(io.Discard, nil)),
				agentImage: tc.image,
				dockerOnly: newAgentRegistry().DockerOnlyNames(),
			}
			_, err := c.Load(context.Background())
			if (err != nil) != tc.wantErr {
				t.Fatalf("Load err = %v, wantErr %v", err, tc.wantErr)
			}
		})
	}
}

func TestCfgLoaderSkipsAgentImageRole(t *testing.T) {
	needs := config.Role{Kind: config.KindReviewer, Name: "security-review", Dir: ".ard/reviewers/security-review", Dockerfile: ".ard/reviewers/security-review/Dockerfile", NeedsAgentImage: true}
	plain := config.Role{Kind: config.KindReviewer, Name: "eng-review"}
	in := &config.Resolved{Executor: "local", Roles: []config.Role{needs, plain}}
	for _, image := range []bool{false, true} {
		var logs bytes.Buffer
		c := &cfgLoader{
			src:        fakeSrc{in},
			fx:         &captureCommenter{},
			issue:      func() int { return 5 },
			log:        slog.New(slog.NewTextHandler(&logs, nil)),
			agentImage: image,
		}
		var out *config.Resolved
		for range 2 {
			var err error
			if out, err = c.Load(context.Background()); err != nil {
				t.Fatal(err)
			}
		}
		if len(in.Roles) != 2 || len(in.Skipped) != 0 {
			t.Fatalf("the loaded config was mutated: %+v", in)
		}
		n := strings.Count(logs.String(), "role.skipped")
		if image {
			if n != 0 || len(out.Roles) != 2 || len(out.Skipped) != 0 {
				t.Errorf("image set: skipped %d, roles %d, logs %q", len(out.Skipped), len(out.Roles), logs.String())
			}
			continue
		}
		if len(out.Roles) != 1 || out.Roles[0].Name != "eng-review" || len(out.Skipped) != 1 || out.Skipped[0].Name != "security-review" {
			t.Errorf("roles %+v skipped %+v", out.Roles, out.Skipped)
		}
		if n != 1 || !strings.Contains(logs.String(), "reason=agent_image_required") {
			t.Errorf("want one role.skipped log, got:\n%s", logs.String())
		}
	}
}
