package worker

import (
	"io"
	"testing"
	"time"

	"github.com/albertcbrown/ard/internal/agent"
	"github.com/albertcbrown/ard/internal/config"
	"github.com/albertcbrown/ard/internal/github"
)

type dockerOnlyAgent struct{}

func (dockerOnlyAgent) Name() string { return "donly" }
func (dockerOnlyAgent) Command(agent.Spec) (agent.Command, error) {
	return agent.Command{}, nil
}
func (dockerOnlyAgent) Parse(io.Reader, int) (agent.Result, error) { return agent.Result{}, nil }
func (dockerOnlyAgent) DockerOnly() bool                           { return true }

func TestExecJobRequireContainer(t *testing.T) {
	reg, err := agent.NewRegistry(dockerOnlyAgent{})
	if err != nil {
		t.Fatal(err)
	}
	for _, tc := range []struct {
		name string
		reg  *agent.Registry
		role string
		want bool
	}{
		{"docker-only agent", reg, "donly", true},
		{"unknown agent", reg, "other", false},
		{"no registry", nil, "donly", false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			jb := &job{l: &Loop{d: Deps{Agents: tc.reg}}, cfg: &config.Resolved{}, role: config.Role{Name: "dev", Agent: tc.role}, is: github.Issue{Number: 1}}
			if got := jb.execJob("J1", "HEAD", time.Minute).RequireContainer; got != tc.want {
				t.Errorf("RequireContainer = %v, want %v", got, tc.want)
			}
		})
	}
}
