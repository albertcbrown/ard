// Package kimi adapts the Kimi Code CLI (`kimi -p`).
//
// The CLI has no permission mode, tool list, budget or read-only directory
// flag, so Spec.Tools, Spec.MaxBudgetUSD, Spec.ReadDirs and a scanner's output
// directory cannot be enforced by flags. Print mode runs with all tools
// allowed; the container is the only boundary, which is why the adapter is
// Docker-only (DockerOnly). It reports no cost, token or turn figures.
package kimi

import (
	"fmt"
	"strconv"

	"github.com/albertcbrown/ard/internal/agent"
)

// TestedVersion is the CLI release (npm @moonshot-ai/kimi-code) the flags and
// the stream-json shape were read from.
const TestedVersion = "2.9.1"

// Env var names read from the pinned 2.9.1 package.
const (
	// CredentialVar is the API key variable of the CLI's kimi endpoint.
	CredentialVar = "KIMI_API_KEY"
	// ConfigDirVar relocates the CLI's home (config, sessions, logs).
	ConfigDirVar = "KIMI_CODE_HOME"
	// MaxTurnsVar caps the steps of one turn.
	MaxTurnsVar = "KIMI_LOOP_MAX_STEPS_PER_TURN"
)

// Options configures New.
type Options struct{ Binary string } // default "kimi"

// Adapter implements agent.Adapter for the Kimi Code CLI.
type Adapter struct{ binary string }

// New returns an adapter.
func New(o Options) *Adapter {
	if o.Binary == "" {
		o.Binary = "kimi"
	}
	return &Adapter{binary: o.Binary}
}

// Name is the value of the config's agent key.
func (*Adapter) Name() string { return "kimi" }

// DockerOnly reports that kimi may only run in a container.
func (*Adapter) DockerOnly() bool { return true }

// CredentialEnv returns the env var name the CLI reads for a. Only an API key
// is supported.
func (*Adapter) CredentialEnv(a agent.Auth) (string, error) {
	if a != agent.AuthAPIKey {
		return "", fmt.Errorf("spec Auth: %q is not supported by kimi: %w", a, agent.ErrInvalidSpec)
	}
	return CredentialVar, nil
}

// Command builds the argv and environment. It touches no filesystem. The
// role prompt is read by the agent from Spec.PromptFile (see userMessage): the
// CLI has no system-prompt flag.
func (a *Adapter) Command(s agent.Spec) (agent.Command, error) {
	if err := s.Validate(); err != nil {
		return agent.Command{}, err
	}
	cred, err := a.CredentialEnv(s.Auth)
	if err != nil {
		return agent.Command{}, err
	}
	argv := []string{a.binary, "-p", userMessage(s), "--output-format", "stream-json"}
	if s.Model != "" {
		argv = append(argv, "--model", s.Model)
	}
	env := map[string]string{ConfigDirVar: s.ConfigDir}
	if s.MaxTurns > 0 {
		env[MaxTurnsVar] = strconv.Itoa(s.MaxTurns)
	}
	return agent.Command{Argv: argv, Env: env, PassEnv: []string{cred}}, nil
}
