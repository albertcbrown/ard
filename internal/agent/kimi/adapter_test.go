package kimi

import (
	"errors"
	"slices"
	"strings"
	"testing"

	"github.com/albertcbrown/ard/internal/agent"
)

func workerSpec() agent.Spec {
	return agent.Spec{
		Stage: agent.StageWorker, Role: "engineer", Issue: 56,
		PromptFile: "/roles/engineer/prompt.txt", ConfigDir: "/cfg",
		Untrusted: []string{".ard-input/56/issue.md"}, MaxBudgetUSD: 5, Auth: agent.AuthAPIKey,
	}
}

func TestCommandArgv(t *testing.T) {
	c, err := New(Options{}).Command(workerSpec())
	if err != nil {
		t.Fatal(err)
	}
	if c.Argv[0] != "kimi" || c.Argv[1] != "-p" || c.Argv[3] != "--output-format" || c.Argv[4] != "stream-json" || len(c.Argv) != 5 {
		t.Fatalf("argv = %q", c.Argv)
	}
	s := workerSpec()
	s.Model = "kimi-for-coding"
	c, _ = New(Options{Binary: "/bin/k"}).Command(s)
	if c.Argv[0] != "/bin/k" || !slices.Equal(c.Argv[5:], []string{"--model", "kimi-for-coding"}) {
		t.Fatalf("argv = %q", c.Argv)
	}
	if c.Env[ConfigDirVar] != "/cfg" {
		t.Fatalf("env = %v", c.Env)
	}
}

func TestCommandMaxTurnsEnv(t *testing.T) {
	s := workerSpec()
	s.MaxTurns = 7
	c, _ := New(Options{}).Command(s)
	if c.Env["KIMI_LOOP_MAX_STEPS_PER_TURN"] != "7" {
		t.Fatalf("env = %v", c.Env)
	}
	c, _ = New(Options{}).Command(workerSpec())
	if _, ok := c.Env["KIMI_LOOP_MAX_STEPS_PER_TURN"]; ok {
		t.Fatalf("env = %v", c.Env)
	}
}

func TestCommandInvalidSpec(t *testing.T) {
	for name, mod := range map[string]func(*agent.Spec){
		"role":   func(s *agent.Spec) { s.Role = "Bad Role" },
		"prompt": func(s *agent.Spec) { s.PromptFile = "rel/prompt.txt" },
		"auth":   func(s *agent.Spec) { s.Auth = "x" },
		"oauth":  func(s *agent.Spec) { s.Auth = agent.AuthOAuthToken },
	} {
		s := workerSpec()
		mod(&s)
		if _, err := New(Options{}).Command(s); !errors.Is(err, agent.ErrInvalidSpec) {
			t.Errorf("%s: err = %v", name, err)
		}
	}
}

func TestCredentialEnv(t *testing.T) {
	a := New(Options{})
	if n, err := a.CredentialEnv(agent.AuthAPIKey); err != nil || n != "KIMI_API_KEY" {
		t.Fatalf("got %q, %v", n, err)
	}
	if _, err := a.CredentialEnv(agent.AuthOAuthToken); !errors.Is(err, agent.ErrInvalidSpec) {
		t.Fatalf("err = %v", err)
	}
}

func TestPassEnvOnlyOwnCredential(t *testing.T) {
	c, _ := New(Options{}).Command(workerSpec())
	if !slices.Equal(c.PassEnv, []string{"KIMI_API_KEY"}) {
		t.Fatalf("PassEnv = %v", c.PassEnv)
	}
}

func TestDockerOnly(t *testing.T) {
	a := New(Options{})
	if !agent.DockerOnly(a) {
		t.Fatal("kimi must be docker-only")
	}
	r, err := agent.NewRegistry(a)
	if err != nil || !r.DockerOnlyNames()("kimi") || r.DockerOnlyNames()("nope") {
		t.Fatalf("registry predicate wrong: %v", err)
	}
}

func TestScannerStageUsesOutputFile(t *testing.T) {
	s := agent.Spec{Stage: agent.StageScanner, Role: "cve", PromptFile: "/r/p.txt", ConfigDir: "/cfg",
		OutputFile: "/out/findings.jsonl", MaxBudgetUSD: 1, Auth: agent.AuthAPIKey}
	c, err := New(Options{}).Command(s)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(c.Argv[2], "/out/findings.jsonl") {
		t.Fatalf("message = %q", c.Argv[2])
	}
}
